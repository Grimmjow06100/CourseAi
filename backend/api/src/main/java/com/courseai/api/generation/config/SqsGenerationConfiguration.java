package com.courseai.api.generation.config;

import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.messaging.SqsGenerationTransport;
import com.courseai.api.generation.service.GenerationExecution;

import java.net.URI;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.KeyStore;
import java.security.cert.CertificateFactory;
import java.time.Duration;
import java.util.Set;

import javax.net.ssl.TrustManager;
import javax.net.ssl.TrustManagerFactory;
import io.micrometer.core.instrument.MeterRegistry;
import io.opentelemetry.api.OpenTelemetry;
import org.springframework.beans.factory.ObjectProvider;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Condition;
import org.springframework.context.annotation.ConditionContext;
import org.springframework.context.annotation.Conditional;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.type.AnnotatedTypeMetadata;
import org.springframework.scheduling.annotation.EnableScheduling;
import org.springframework.scheduling.concurrent.ThreadPoolTaskScheduler;
import org.springframework.util.StringUtils;

import software.amazon.awssdk.auth.credentials.AwsBasicCredentials;
import software.amazon.awssdk.auth.credentials.ProfileCredentialsProvider;
import software.amazon.awssdk.auth.credentials.StaticCredentialsProvider;
import software.amazon.awssdk.http.urlconnection.UrlConnectionHttpClient;
import software.amazon.awssdk.profiles.ProfileFile;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.sqs.SqsClient;
import tools.jackson.databind.json.JsonMapper;

@Configuration(proxyBeanMethods = false)
@EnableScheduling
@Conditional(SqsGenerationConfiguration.QueuesConfigured.class)
public class SqsGenerationConfiguration {

    public static class QueuesConfigured implements Condition {
        @Override
        public boolean matches(ConditionContext context, AnnotatedTypeMetadata metadata) {
            return StringUtils.hasText(context.getEnvironment().getProperty("app.generation.messaging.command-queue-url"));
        }
    }

    @Bean
    public SqsClient generationSqs(GenerationProperties properties,
            @Value("${SQS_REGION:${AWS_REGION:us-east-1}}") String region,
            @Value("${SQS_ENDPOINT:}") String endpoint,
            @Value("${SQS_CA_FILE:}") String certificate,
            @Value("${SQS_CREDENTIALS_FILE:}") String credentials) throws Exception {
        var queues = properties.messaging();
        var client = SqsClient.builder().region(Region.of(region))
                .overrideConfiguration(cfg -> cfg.apiCallTimeout(Duration.ofSeconds(30)));
        var http = UrlConnectionHttpClient.builder().connectionTimeout(Duration.ofSeconds(3))
                .socketTimeout(Duration.ofSeconds(25));
        if (endpoint.isBlank()) {
            if (!certificate.isBlank() || !credentials.isBlank()) {
                throw new IllegalArgumentException("emulator CA and credentials require SQS_ENDPOINT");
            }
            validateAwsQueue(queues.commandQueueUrl(), region);
            validateAwsQueue(queues.resultQueueUrl(), region);
        } else {
            var origin = URI.create(endpoint);
            if (!"https".equals(origin.getScheme()) || !Set.of("localhost", "127.0.0.1", "[::1]").contains(origin.getHost())
                    || !Set.of("", "/").contains(origin.getPath()) || origin.getUserInfo() != null
                    || origin.getQuery() != null || origin.getFragment() != null || certificate.isBlank()) {
                throw new IllegalArgumentException("SQS_ENDPOINT requires a loopback HTTPS origin and SQS_CA_FILE");
            }
            for (var queue : Set.of(queues.commandQueueUrl(), queues.resultQueueUrl())) {
                if (!origin.getRawAuthority().equalsIgnoreCase(queue.getRawAuthority())
                        || !"https".equals(queue.getScheme()) || queue.getPath().endsWith(".fifo")) {
                    throw new IllegalArgumentException("SQS queue must be a Standard queue on the emulator origin");
                }
            }
            var trust = trustManagers(Path.of(certificate));
            http.tlsTrustManagersProvider(() -> trust);
            client.endpointOverride(origin);
            if (credentials.isBlank()) {
                client.credentialsProvider(StaticCredentialsProvider.create(AwsBasicCredentials.create("test", "test")));
            } else {
                var file = ProfileFile.builder().type(ProfileFile.Type.CREDENTIALS).content(Path.of(credentials)).build();
                client.credentialsProvider(ProfileCredentialsProvider.builder().profileFile(file).profileName("default").build());
            }
        }
        return client.httpClientBuilder(http).build();
    }

    @Bean
    public ThreadPoolTaskScheduler generationScheduler() {
        var scheduler = new ThreadPoolTaskScheduler();
        scheduler.setPoolSize(3);
        scheduler.setThreadNamePrefix("generation-sqs-");
        scheduler.setAwaitTerminationSeconds(35);
        scheduler.setWaitForTasksToCompleteOnShutdown(true);
        return scheduler;
    }

    @Bean
    public SqsGenerationTransport sqsGenerationTransport(SqsClient generationSqs, GenerationProperties properties,
            DispatchRepository dispatch, GenerationExecution execution, JsonMapper json,
            ObjectProvider<OpenTelemetry> telemetry, MeterRegistry meters) {
        return new SqsGenerationTransport(generationSqs, properties.messaging(), dispatch, execution, json,
                telemetry.getIfAvailable(OpenTelemetry::noop), meters);
    }

    private static void validateAwsQueue(URI queue, String region) {
        String host = "sqs." + region;
        if (queue == null || !"https".equals(queue.getScheme()) || queue.getPort() != -1
                || !Set.of(host + ".amazonaws.com", host + ".amazonaws.com.cn", host + ".api.aws").contains(queue.getHost())
                || queue.getPath().endsWith(".fifo")) {
            throw new IllegalArgumentException("SQS URL must identify a Standard queue in the configured region");
        }
    }

    private static TrustManager[] trustManagers(Path certificates) throws Exception {
        var store = KeyStore.getInstance(KeyStore.getDefaultType());
        store.load(null);
        try (var file = Files.newInputStream(certificates)) {
            int index = 0;
            for (var certificate : CertificateFactory.getInstance("X.509").generateCertificates(file)) {
                store.setCertificateEntry("sqs-emulator-" + index++, certificate);
            }
            if (index == 0) {
                throw new IllegalArgumentException("SQS CA file contains no certificates");
            }
        }
        var factory = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm());
        factory.init(store);
        return factory.getTrustManagers();
    }
}
