package com.courseai.api.generation.messaging;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.service.GenerationExecution;

import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Map;

import io.opentelemetry.api.OpenTelemetry;
import io.opentelemetry.api.trace.Span;
import io.opentelemetry.api.trace.SpanKind;
import io.opentelemetry.api.trace.StatusCode;
import io.opentelemetry.api.trace.Tracer;
import io.opentelemetry.api.trace.propagation.W3CTraceContextPropagator;
import io.opentelemetry.context.Context;
import io.opentelemetry.context.propagation.TextMapGetter;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.scheduling.annotation.Scheduled;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.Message;
import software.amazon.awssdk.services.sqs.model.MessageAttributeValue;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.generation.model.GenerationModels.*;

public class SqsGenerationTransport {

    private static final Logger LOG = LoggerFactory.getLogger(SqsGenerationTransport.class);
    private static final int MESSAGE_BYTES = 256 * 1024;
    private static final String TRACE_PARENT = "traceparent";
    private static final TextMapGetter<String> TRACE_GETTER = new TextMapGetter<>() {
        @Override public Iterable<String> keys(String carrier) { return List.of(TRACE_PARENT); }
        @Override public String get(String carrier, String key) { return TRACE_PARENT.equals(key) ? carrier : null; }
    };

    private final SqsClient sqs;
    private final String commands;
    private final String results;
    private final DispatchRepository dispatch;
    private final GenerationExecution execution;
    private final JsonMapper json;
    private final Tracer tracer;

    public SqsGenerationTransport(SqsClient sqs, GenerationProperties.Messaging messaging, DispatchRepository dispatch,
                           GenerationExecution execution, JsonMapper json, OpenTelemetry telemetry) {
        this.sqs = sqs;
        this.commands = messaging.commandQueueUrl().toString();
        this.results = messaging.resultQueueUrl().toString();
        this.dispatch = dispatch;
        this.execution = execution;
        this.json = json;
        this.tracer = telemetry.getTracer("courseai.sqs");
    }

    @Scheduled(fixedDelay = 1000, scheduler = "generationScheduler")
    public void relay() {
        for (var candidate : dispatch.pending()) {
            var reservation = execution.reserve(candidate);
            if (reservation == null) {
                continue;
            }
            try {
                String body = json.writeValueAsString(reservation.command());
                if (body.getBytes(StandardCharsets.UTF_8).length > MESSAGE_BYTES) {
                    execution.apply(new WorkerResult(2, reservation.command().jobId(), reservation.command().requestId(),
                            reservation.command().kind(), reservation.command().dispatchSeq(),
                            ResultStatus.failed, null, "command_too_large", false));
                } else {
                    var trace = reservation.traceParent();
                    sqs.sendMessage(request -> {
                        request.queueUrl(commands).messageBody(body);
                        if (trace != null) {
                            request.messageAttributes(Map.of(TRACE_PARENT,
                                    MessageAttributeValue.builder().dataType("String").stringValue(trace).build()));
                        }
                    });
                }
                dispatch.markPublished(candidate, reservation.token());
            } catch (RuntimeException error) {
                dispatch.release(candidate, reservation.token());
                LOG.warn("Unable to publish generation command {}: {}", candidate.job(), error.getClass().getSimpleName());
            }
        }
    }

    @Scheduled(fixedDelay = 500, scheduler = "generationScheduler")
    public void consume() {
        var received = sqs.receiveMessage(request -> request.queueUrl(results).waitTimeSeconds(20)
                .maxNumberOfMessages(1).visibilityTimeout(60).messageAttributeNames(TRACE_PARENT));
        for (var message : received.messages()) {
            consume(message);
        }
    }

    private void consume(Message message) {
        var builder = tracer.spanBuilder("process generation result").setSpanKind(SpanKind.CONSUMER)
                .setAttribute("messaging.system.name", "aws.sqs").setAttribute("messaging.operation.type", "process");
        var trace = message.messageAttributes().get(TRACE_PARENT);
        if (trace != null) {
            var origin = W3CTraceContextPropagator.getInstance().extract(Context.root(), trace.stringValue(), TRACE_GETTER);
            builder.addLink(Span.fromContext(origin).getSpanContext());
        }
        var span = builder.startSpan();
        try (var scope = span.makeCurrent()) {
            var body = message.body();
            if (body.getBytes(StandardCharsets.UTF_8).length > MESSAGE_BYTES) {
                throw new IllegalArgumentException("result is too large");
            }
            var result = json.readerFor(WorkerResult.class)
                    .with(DeserializationFeature.FAIL_ON_TRAILING_TOKENS).<WorkerResult>readValue(body);
            execution.apply(result);
            sqs.deleteMessage(request -> request.queueUrl(results).receiptHandle(message.receiptHandle()));
        } catch (RuntimeException error) {
            span.setStatus(StatusCode.ERROR);
            LOG.warn("Generation result {} remains pending: {}", message.messageId(), error.getClass().getSimpleName());
        } finally {
            span.end();
        }
    }

    @Scheduled(fixedDelay = 10000, scheduler = "generationScheduler")
    public void recover() {
        for (var candidate : dispatch.expired()) {
            execution.expire(candidate);
        }
    }
}
