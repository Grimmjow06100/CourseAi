package com.courseai.api.generation.messaging;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.service.GenerationExecution;
import com.courseai.api.generation.service.GenerationExecution.Outcome;

import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.List;
import java.util.Map;

import io.micrometer.core.instrument.MeterRegistry;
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
import org.springframework.dao.DataAccessException;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.transaction.TransactionException;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.InvalidMessageContentsException;
import software.amazon.awssdk.services.sqs.model.Message;
import software.amazon.awssdk.services.sqs.model.MessageAttributeValue;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageResponse;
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
    private final int maxInFlight;
    private final DispatchRepository dispatch;
    private final GenerationExecution execution;
    private final JsonMapper json;
    private final Tracer tracer;
    private final MeterRegistry meters;

    // Only consume() uses these, and the scheduler never runs it twice at once.
    private volatile int receiveFailures;
    private volatile long receiveAfter = System.nanoTime();

    public SqsGenerationTransport(SqsClient sqs, GenerationProperties.Messaging messaging, DispatchRepository dispatch,
                           GenerationExecution execution, JsonMapper json, OpenTelemetry telemetry,
                           MeterRegistry meters) {
        this.sqs = sqs;
        this.commands = messaging.commandQueueUrl().toString();
        this.results = messaging.resultQueueUrl().toString();
        this.maxInFlight = messaging.maxInFlight();
        this.dispatch = dispatch;
        this.execution = execution;
        this.json = json;
        this.tracer = telemetry.getTracer("courseai.sqs");
        this.meters = meters;
    }

    @Scheduled(fixedDelay = 1000, scheduler = "generationScheduler")
    public void relay() {
        for (var candidate : dispatch.pending(maxInFlight)) {
            try {
                publish(candidate);
            } catch (RuntimeException error) {
                contain(candidate, error);
            }
        }
    }

    private void publish(DispatchRepository.Candidate candidate) {
        var reservation = execution.reserve(candidate);
        if (reservation == null) {
            return;
        }
        String body = json.writeValueAsString(reservation.command());
        try {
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
        } catch (InvalidMessageContentsException error) {
            throw error;
        } catch (RuntimeException error) {
            dispatch.release(candidate, reservation.token());
            LOG.warn("Unable to publish generation command {}: {}", candidate.job(), error.getClass().getSimpleName());
        }
    }

    @Scheduled(fixedDelay = 500, scheduler = "generationScheduler")
    public void consume() {
        if (System.nanoTime() - receiveAfter < 0) {
            return;
        }
        ReceiveMessageResponse received;
        try {
            received = sqs.receiveMessage(request -> request.queueUrl(results).waitTimeSeconds(20)
                    .maxNumberOfMessages(1).visibilityTimeout(60).messageAttributeNames(TRACE_PARENT));
        } catch (RuntimeException error) {
            receiveFailures = Math.min(receiveFailures + 1, 6);
            receiveAfter = System.nanoTime() + Duration.ofSeconds(1L << (receiveFailures - 1)).toNanos();
            LOG.warn("Unable to receive generation results: {}", error.getClass().getSimpleName());
            return;
        }
        receiveFailures = 0;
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
            String outcome;
            try {
                outcome = handle(message).name();
            } catch (RuntimeException error) {
                span.setStatus(StatusCode.ERROR);
                count("pending");
                LOG.warn("Generation result {} remains pending: {}", message.messageId(), error.getClass().getSimpleName());
                return;
            }
            span.setAttribute("courseai.result.outcome", outcome);
            count(outcome);
            try {
                sqs.deleteMessage(request -> request.queueUrl(results).receiptHandle(message.receiptHandle()));
            } catch (RuntimeException error) {
                span.setStatus(StatusCode.ERROR);
                LOG.warn("Generation result {} was handled ({}) but not deleted, SQS will deliver it again: {}",
                        message.messageId(), outcome, error.getClass().getSimpleName());
            }
        } finally {
            span.end();
        }
    }

    private Outcome handle(Message message) {
        var body = message.body();
        if (body.getBytes(StandardCharsets.UTF_8).length > MESSAGE_BYTES) {
            throw new IllegalArgumentException("result is too large");
        }
        // Unknown fields are ignored so that the worker can be deployed first when it adds one.
        var result = json.readerFor(WorkerResult.class).with(DeserializationFeature.FAIL_ON_TRAILING_TOKENS)
                .without(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES).<WorkerResult>readValue(body);
        try {
            return execution.apply(result);
        } catch (RuntimeException error) {
            if (!permanent(error) || !execution.reject(result)) {
                throw error;
            }
            LOG.warn("Generation result {} of job {} is invalid: {}", message.messageId(), result.jobId(),
                    error.getClass().getSimpleName());
            return Outcome.rejected;
        }
    }

    @Scheduled(fixedDelay = 10000, scheduler = "generationScheduler")
    public void recover() {
        for (var candidate : dispatch.expired()) {
            try {
                execution.expire(candidate);
            } catch (RuntimeException error) {
                contain(candidate, error);
            }
        }
    }

    /** Keeps the failure of one job away from the others: the job is failed if retrying is pointless, or postponed. */
    private void contain(DispatchRepository.Candidate candidate, RuntimeException error) {
        boolean permanent = permanent(error);
        LOG.warn("Generation job {} {}: {}", candidate.job(), permanent ? "is abandoned" : "is postponed",
                error.getClass().getSimpleName());
        try {
            if (permanent) {
                execution.abandon(candidate);
            } else {
                dispatch.postpone(candidate);
            }
        } catch (RuntimeException failure) {
            LOG.error("Generation job {} could not be set aside: {}", candidate.job(), failure.getClass().getSimpleName());
        }
    }

    /** Database and transaction errors may pass, except when PostgreSQL refuses the data itself. */
    private static boolean permanent(RuntimeException error) {
        return error instanceof DataIntegrityViolationException
                || !(error instanceof DataAccessException || error instanceof TransactionException);
    }

    private void count(String outcome) {
        meters.counter("courseai.generation.results", "outcome", outcome).increment();
    }
}
