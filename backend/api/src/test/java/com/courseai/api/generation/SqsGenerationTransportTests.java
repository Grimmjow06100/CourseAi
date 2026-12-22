package com.courseai.api.generation;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.messaging.SqsGenerationTransport;
import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.service.GenerationExecution;
import com.courseai.api.generation.service.GenerationService;

import java.net.URI;
import java.util.ArrayList;
import java.util.List;
import java.util.UUID;
import java.util.concurrent.CopyOnWriteArrayList;

import io.opentelemetry.api.OpenTelemetry;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.testcontainers.postgresql.PostgreSQLContainer;
import org.testcontainers.utility.DockerImageName;
import software.amazon.awssdk.core.exception.SdkClientException;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.DeleteMessageRequest;
import software.amazon.awssdk.services.sqs.model.DeleteMessageResponse;
import software.amazon.awssdk.services.sqs.model.Message;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageRequest;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageResponse;
import software.amazon.awssdk.services.sqs.model.SendMessageRequest;
import software.amazon.awssdk.services.sqs.model.SendMessageResponse;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.generation.model.GenerationModels.*;
import static org.assertj.core.api.Assertions.*;

/**
 * Exercises the SQS transport of the API against PostgreSQL, with an in-memory SQS client.
 * The scenarios come from the 2026-12-20 audit of the generation workflow (outbox, poisoned
 * results, expiry and late results), which had no automated coverage.
 */
@SpringBootTest
@ActiveProfiles("test")
class SqsGenerationTransportTests {

    private static final URI COMMANDS = URI.create("https://sqs.us-east-1.amazonaws.com/000000000000/commands");
    private static final URI RESULTS = URI.create("https://sqs.us-east-1.amazonaws.com/000000000000/results");

    private static PostgreSQLContainer postgres;

    @DynamicPropertySource
    static void database(DynamicPropertyRegistry properties) {
        String jdbc = System.getProperty("courseai.test.jdbc");
        if (jdbc != null) {
            properties.add("spring.datasource.url", () -> jdbc);
            properties.add("spring.datasource.username", () -> "course_test");
            properties.add("spring.datasource.password", () -> "");
            return;
        }
        postgres = new PostgreSQLContainer(DockerImageName.parse("postgres:18.3"));
        postgres.start();
        properties.add("spring.datasource.url", postgres::getJdbcUrl);
        properties.add("spring.datasource.username", postgres::getUsername);
        properties.add("spring.datasource.password", postgres::getPassword);
    }

    @AfterAll
    static void stopDatabase() {
        if (postgres != null) {
            postgres.stop();
        }
    }

    @Autowired private GenerationService commands;
    @Autowired private DispatchRepository dispatch;
    @Autowired private GenerationExecution execution;
    @Autowired private JdbcClient jdbc;
    @Autowired private JsonMapper json;

    private FakeSqs sqs;
    private SqsGenerationTransport transport;

    @BeforeEach
    void transport() {
        sqs = new FakeSqs();
        transport = new SqsGenerationTransport(sqs, new GenerationProperties.Messaging(COMMANDS, RESULTS), dispatch,
                execution, json, OpenTelemetry.noop());
    }

    @Test
    void relayPublishesTheCommandAndMarksTheOutboxPublished() {
        var started = commands.start(owner("relay"), new Start("Apprendre Java"), "");

        transport.relay();

        var sent = sqs.sent.stream().filter(r -> r.messageBody().contains(started.jobId().toString())).toList();
        assertThat(sent).hasSize(1);
        assertThat(sent.getFirst().queueUrl()).isEqualTo(COMMANDS.toString());
        var command = json.readTree(sent.getFirst().messageBody());
        assertThat(command.path("version").asInt()).isEqualTo(2);
        assertThat(command.path("dispatchSeq").asLong()).isEqualTo(1);
        assertThat(outboxState(started.jobId(), 1)).isEqualTo("published");
        assertThat(jobStatus(started.jobId())).isEqualTo("running");
    }

    @Test
    void aFailedSendPutsTheOutboxBackToPending() {
        var started = commands.start(owner("send-failure"), new Start("Apprendre Java"), "");
        sqs.failSends = true;

        transport.relay();

        assertThat(outboxState(started.jobId(), 1)).isEqualTo("pending");
        var row = jdbc.sql("""
                select attempts, lease_token is null as released, publish_after > current_timestamp as delayed
                from generation_job_outbox where job_id = :id and dispatch_seq = 1
                """).param("id", started.jobId())
                .query((r, n) -> List.of(r.getInt(1), r.getBoolean(2), r.getBoolean(3))).single();
        assertThat(row).containsExactly(1, true, true);
        // The job was moved to running inside the reservation transaction, before the send failed.
        assertThat(jobStatus(started.jobId())).isEqualTo("running");
    }

    @Test
    void consumeDeletesTheMessageAfterASuccessfulApply() {
        var started = commands.start(owner("consume"), new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        sqs.inbox.add(message(result(attempt, ResultStatus.success, """
                {"decision":"out_of_scope","promptVersion":"test","update":{},"raw":{}}
                """)));

        transport.consume();

        assertThat(sqs.deleted).containsExactly("receipt-0");
        assertThat(jobStatus(started.jobId())).isEqualTo("completed");
        assertThat(inboxRows(started.jobId())).isEqualTo(1);
    }

    @Test
    void aDuplicatedResultIsAppliedOnceAndBothCopiesAreDeleted() {
        var started = commands.start(owner("duplicate"), new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        var body = result(attempt, ResultStatus.failed, null);
        sqs.inbox.add(message(body));
        sqs.inbox.add(message(body));

        transport.consume();
        transport.consume();

        assertThat(sqs.deleted).containsExactly("receipt-0", "receipt-1");
        assertThat(inboxRows(started.jobId())).isEqualTo(1);
        var job = jdbc.sql("select status::text, attempt_count from generation_jobs where id = :id")
                .param("id", started.jobId()).query((r, n) -> r.getString(1) + "/" + r.getInt(2)).single();
        assertThat(job).isEqualTo("failed/1");
    }

    /**
     * Documents current behaviour flagged by the 2026-12-20 audit: a poisoned result (here an
     * analysis output with an unknown decision) rolls back, is never deleted and is redelivered by
     * SQS until its retention ends, while the job stays running until the result timeout expires.
     * There is no dead-letter handling in the API. Update this test when that behaviour changes.
     */
    @Test
    void aPoisonedResultIsNotDeletedAndLeavesTheJobRunning() {
        var started = commands.start(owner("poison"), new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        sqs.inbox.add(message(result(attempt, ResultStatus.success, """
                {"decision":"not_a_decision","promptVersion":"test","update":{},"raw":{}}
                """)));

        transport.consume();

        assertThat(sqs.deleted).isEmpty();
        assertThat(jobStatus(started.jobId())).isEqualTo("running");
        assertThat(inboxRows(started.jobId())).isZero();
    }

    @Test
    void anUnreadableResultIsNotDeleted() {
        sqs.inbox.add(message("{not json"));

        transport.consume();

        assertThat(sqs.deleted).isEmpty();
    }

    @Test
    void anExpiredRunningJobIsRescheduledThenFailsOnItsLastAttempt() {
        var started = commands.start(owner("expiry"), new Start("Apprendre Java"), "");
        reserve(started.jobId());
        expireLock(started.jobId());

        transport.recover();

        var retried = jdbc.sql("""
                select status::text, dispatch_seq, last_error_code from generation_jobs where id = :id
                """).param("id", started.jobId())
                .query((r, n) -> List.of(r.getString(1), r.getLong(2), r.getString(3))).single();
        assertThat(retried).containsExactly("retry_scheduled", 2L, "worker_result_timeout");
        assertThat(outboxState(started.jobId(), 2)).isEqualTo("pending");

        // Skip the remaining backoff and attempts, then let the last attempt time out as well.
        jdbc.sql("update generation_jobs set attempt_count = max_attempts - 1 where id = :id")
                .param("id", started.jobId()).update();
        jdbc.sql("""
                update generation_job_outbox set publish_after = current_timestamp - interval '1 second'
                where job_id = :id and dispatch_seq = 2
                """).param("id", started.jobId()).update();
        reserve(started.jobId());
        expireLock(started.jobId());

        transport.recover();

        var failed = jdbc.sql("select status::text, dispatch_seq from generation_jobs where id = :id")
                .param("id", started.jobId()).query((r, n) -> r.getString(1) + "/" + r.getLong(2)).single();
        assertThat(failed).isEqualTo("failed/2");
        assertThat(jdbc.sql("select count(*) from generation_job_outbox where job_id = :id")
                .param("id", started.jobId()).query(Long.class).single()).isEqualTo(2L);
        assertThat(jdbc.sql("select pipeline_status::text from generation_requests where id = :id")
                .param("id", started.requestId()).query(String.class).single()).isEqualTo("failed");
    }

    @Test
    void aLateResultFromAnOlderDispatchIsIgnoredAndDeleted() {
        var started = commands.start(owner("late"), new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        expireLock(started.jobId());
        transport.recover();
        sqs.inbox.add(message(result(attempt, ResultStatus.success, """
                {"decision":"out_of_scope","promptVersion":"test","update":{},"raw":{}}
                """)));

        transport.consume();

        assertThat(sqs.deleted).containsExactly("receipt-0");
        assertThat(jobStatus(started.jobId())).isEqualTo("retry_scheduled");
        assertThat(inboxRows(started.jobId())).isZero();
    }

    private static String owner(String scenario) {
        return "sqs-" + scenario + "-" + UUID.randomUUID();
    }

    private GenerationExecution.Reservation reserve(UUID jobId) {
        var candidate = dispatch.pending().stream().filter(c -> c.job().equals(jobId)).findFirst().orElseThrow();
        var reservation = execution.reserve(candidate);
        assertThat(reservation).isNotNull();
        dispatch.markPublished(candidate, reservation.token());
        return reservation;
    }

    private String result(GenerationExecution.Reservation reservation, ResultStatus status, String output) {
        var command = reservation.command();
        var payload = output == null ? null : json.readTree(output);
        return json.writeValueAsString(new WorkerResult(2, command.jobId(), command.requestId(), command.kind(),
                command.dispatchSeq(), status, payload, status == ResultStatus.failed ? "provider_unavailable" : null,
                false));
    }

    private Message message(String body) {
        int index = sqs.queued++;
        return Message.builder().messageId("message-" + index).receiptHandle("receipt-" + index).body(body).build();
    }

    private void expireLock(UUID job) {
        jdbc.sql("update generation_jobs set locked_until = current_timestamp - interval '10 minutes' where id = :id")
                .param("id", job).update();
    }

    private String jobStatus(UUID job) {
        return jdbc.sql("select status::text from generation_jobs where id = :id").param("id", job)
                .query(String.class).single();
    }

    private String outboxState(UUID job, long sequence) {
        return jdbc.sql("select state::text from generation_job_outbox where job_id = :id and dispatch_seq = :seq")
                .param("id", job).param("seq", sequence).query(String.class).single();
    }

    private long inboxRows(UUID job) {
        return jdbc.sql("select count(*) from generation_result_inbox where job_id = :id").param("id", job)
                .query(Long.class).single();
    }

    /** In-memory SQS: records sent and deleted messages and serves queued results one at a time. */
    static final class FakeSqs implements SqsClient {
        final List<SendMessageRequest> sent = new CopyOnWriteArrayList<>();
        final List<String> deleted = new CopyOnWriteArrayList<>();
        final List<Message> inbox = new ArrayList<>();
        volatile boolean failSends;
        int queued;

        @Override
        public SendMessageResponse sendMessage(SendMessageRequest request) {
            if (failSends) {
                throw SdkClientException.create("simulated SQS outage");
            }
            sent.add(request);
            return SendMessageResponse.builder().messageId(UUID.randomUUID().toString()).build();
        }

        @Override
        public ReceiveMessageResponse receiveMessage(ReceiveMessageRequest request) {
            if (inbox.isEmpty()) {
                return ReceiveMessageResponse.builder().messages(List.of()).build();
            }
            return ReceiveMessageResponse.builder().messages(inbox.removeFirst()).build();
        }

        @Override
        public DeleteMessageResponse deleteMessage(DeleteMessageRequest request) {
            deleted.add(request.receiptHandle());
            return DeleteMessageResponse.builder().build();
        }

        @Override
        public String serviceName() {
            return "sqs";
        }

        @Override
        public void close() {
        }
    }
}
