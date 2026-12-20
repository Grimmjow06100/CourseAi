package com.courseai.api.common.http;

import java.util.List;
import java.util.concurrent.CopyOnWriteArrayList;

import io.opentelemetry.api.common.AttributeKey;
import io.opentelemetry.instrumentation.logback.appender.v1_0.OpenTelemetryAppender;
import io.opentelemetry.sdk.OpenTelemetrySdk;
import io.opentelemetry.sdk.logs.LogRecordProcessor;
import io.opentelemetry.sdk.logs.SdkLoggerProvider;
import io.opentelemetry.sdk.logs.data.LogRecordData;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.slf4j.LoggerFactory;
import org.springframework.boot.logging.LoggingInitializationContext;
import org.springframework.boot.logging.LoggingSystem;
import org.springframework.boot.test.system.CapturedOutput;
import org.springframework.boot.test.system.OutputCaptureExtension;
import org.springframework.mock.env.MockEnvironment;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;

import static org.assertj.core.api.Assertions.assertThat;

@ExtendWith(OutputCaptureExtension.class)
class RequestIdLoggingTests {

    @Test
    void requestIdReachesConsoleAndOpenTelemetry(CapturedOutput output) throws Exception {
        var logging = LoggingSystem.get(getClass().getClassLoader());
        logging.beforeInitialize();
        logging.initialize(new LoggingInitializationContext(new MockEnvironment()), "classpath:logback-spring.xml", null);
        List<LogRecordData> emitted = new CopyOnWriteArrayList<>();
        LogRecordProcessor collect = (context, log) -> emitted.add(log.toLogRecordData());
        try (var sdk = OpenTelemetrySdk.builder()
                .setLoggerProvider(SdkLoggerProvider.builder()
                        .addLogRecordProcessor(collect).build())
                .build()) {
            OpenTelemetryAppender.install(sdk);
            var request = new MockHttpServletRequest("GET", "/probe");
            request.addHeader("X-Request-ID", "req-123");

            new RequestIdFilter().doFilter(request, new MockHttpServletResponse(),
                    (req, res) -> LoggerFactory.getLogger("probe").info("inside request"));

            assertThat(output.getOut()).contains("INFO  [req-123] probe - inside request");
            assertThat(emitted)
                    .filteredOn(log -> "inside request".equals(log.getBodyValue().asString()))
                    .singleElement()
                    .satisfies(log -> assertThat(log.getAttributes().get(AttributeKey.stringKey("request_id")))
                            .isEqualTo("req-123"));
        }
    }
}
