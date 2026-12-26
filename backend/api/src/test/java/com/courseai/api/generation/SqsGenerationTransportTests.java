package com.courseai.api.generation;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.messaging.SqsGenerationTransport;
import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.service.GenerationExecution;
import com.courseai.api.generation.service.GenerationService;

import java.net.URI;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.UUID;
import java.util.concurrent.CopyOnWriteArrayList;

import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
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

    private final SimpleMeterRegistry meters = new SimpleMeterRegistry();
    private FakeSqs sqs;
    private SqsGenerationTransport transport;

    @BeforeEach
    void transport() {
        sqs = new FakeSqs();
        transport = new SqsGenerationTransport(sqs, new GenerationProperties.Messaging(COMMANDS, RESULTS, 100), dispatch,
                execution, json, OpenTelemetry.noop(), meters);
    }

    private SqsGenerationTransport limitedTo(int maxInFlight) {
        return new SqsGenerationTransport(sqs, new GenerationProperties.Messaging(COMMANDS, RESULTS, maxInFlight),
                dispatch, execution, json, OpenTelemetry.noop(), meters);
    }

    /** Ends the jobs left active by the other tests, for scenarios that count running jobs or need a given order. */
    private void onlyThisTest() {
        jdbc.sql("delete from generation_requests").update();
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
        assertThat(outcomes("applied")).isEqualTo(1);
        assertThat(outcomes("duplicate")).isEqualTo(1);
        assertThat(inboxRows(started.jobId())).isEqualTo(1);
        var job = jdbc.sql("select status::text, attempt_count from generation_jobs where id = :id")
                .param("id", started.jobId()).query((r, n) -> r.getString(1) + "/" + r.getInt(2)).single();
        assertThat(job).isEqualTo("failed/1");
    }

    @Test
    void anInvalidResultEndsTheAttemptAndIsRetriedAtOnce() {
        var started = commands.start(owner("poison"), new Start("Apprendre Java"), "");
        for (int attempt = 1; attempt <= 3; attempt++) {
            var body = result(reserve(started.jobId()), ResultStatus.success, """
                    {"decision":"not_a_decision","promptVersion":"test","update":{},"raw":{}}
                    """);
            sqs.inbox.add(message(body));
            sqs.inbox.add(message(body));

            transport.consume();
            transport.consume();

            assertThat(sqs.deleted).hasSize(2 * attempt);
            assertThat(jobSummary(started.jobId())).isEqualTo(attempt < 3
                    ? "retry_scheduled/" + attempt + "/invalid_result" : "failed/3/invalid_result");
            skipPublicationDelays();
        }
        assertThat(outcomes("rejected")).isEqualTo(3);
        assertThat(outcomes("duplicate")).isEqualTo(3);
        assertThat(pipelineStatus(started.requestId())).isEqualTo("failed");
    }

    @Test
    void aResultForAnUnknownJobIsLeftToTheDeadLetterQueue() {
        var started = commands.start(owner("unknown-job"), new Start("Apprendre Java"), "");
        sqs.inbox.add(message(json.writeValueAsString(new WorkerResult(2, UUID.randomUUID(), started.requestId(),
                Kind.brief_questionnaire, 1, ResultStatus.failed, null, "provider_unavailable", false))));

        transport.consume();

        assertThat(sqs.deleted).isEmpty();
        assertThat(outcomes("pending")).isEqualTo(1);
    }

    @Test
    void aDatabaseFailureKeepsTheResultForALaterDelivery() {
        var started = commands.start(owner("database"), new Start("Apprendre Java"), "");
        var body = result(reserve(started.jobId()), ResultStatus.failed, null);
        failing("before insert on generation_result_inbox", "57014", () -> {
            sqs.inbox.add(message(body));
            transport.consume();
        });
        assertThat(sqs.deleted).isEmpty();
        assertThat(jobStatus(started.jobId())).isEqualTo("running");

        sqs.inbox.add(message(body));
        transport.consume();

        assertThat(sqs.deleted).hasSize(1);
        assertThat(jobStatus(started.jobId())).isEqualTo("failed");
    }

    @Test
    void aFailedDeletionIsHarmless() {
        var started = commands.start(owner("deletion"), new Start("Apprendre Java"), "");
        var body = result(reserve(started.jobId()), ResultStatus.success, """
                {"decision":"out_of_scope","promptVersion":"test","update":{},"raw":{},"addedLater":true}
                """);
        sqs.failDeletes = true;
        sqs.inbox.add(message(body));
        transport.consume();
        sqs.failDeletes = false;
        sqs.inbox.add(message(body));
        transport.consume();

        assertThat(sqs.deleted).containsExactly("receipt-1");
        assertThat(inboxRows(started.jobId())).isEqualTo(1);
        assertThat(jobStatus(started.jobId())).isEqualTo("completed");
    }

    @Test
    void anUnknownEnvelopeFieldIsIgnored() {
        var started = commands.start(owner("new-field"), new Start("Apprendre Java"), "");
        var body = result(reserve(started.jobId()), ResultStatus.failed, null);
        sqs.inbox.add(message("{\"addedLater\":1," + body.substring(1)));

        transport.consume();

        assertThat(jobStatus(started.jobId())).isEqualTo("failed");
    }

    @Test
    void aFailedReceptionIsNotRetriedImmediately() {
        sqs.failReceives = true;

        transport.consume();
        transport.consume();

        assertThat(sqs.receives).isEqualTo(1);
    }

    @Test
    void aBrokenJobIsFailedAndDoesNotBlockTheOthers() {
        onlyThisTest();
        var broken = commands.start(owner("broken"), new Start("Apprendre Java"), "");
        var healthy = commands.start(owner("healthy"), new Start("Apprendre Java"), "");
        jdbc.sql("delete from requirements_sessions where request_id = :id").param("id", broken.requestId()).update();

        transport.relay();

        assertThat(jobSummary(broken.jobId())).isEqualTo("failed/1/invalid_command");
        assertThat(pipelineStatus(broken.requestId())).isEqualTo("failed");
        assertThat(jobStatus(healthy.jobId())).isEqualTo("running");
        assertThat(sqs.sent).hasSize(1);
    }

    @Test
    void aTemporaryFailurePostponesTheJobWithoutUsingAnAttempt() {
        onlyThisTest();
        var started = commands.start(owner("postponed"), new Start("Apprendre Java"), "");

        failing("before update on generation_jobs", "57014", transport::relay);

        assertThat(jobSummary(started.jobId())).isEqualTo("queued/0/-");
        assertThat(dispatch.pending(100)).isEmpty();
        skipPublicationDelays();
        transport.relay();
        assertThat(jobSummary(started.jobId())).isEqualTo("running/1/-");
    }

    @Test
    void theBacklogWaitsInTheDatabaseWhenTheWorkerIsBusy() {
        onlyThisTest();
        var limited = limitedTo(2);
        var jobs = new ArrayList<UUID>();
        for (int i = 0; i < 5; i++) {
            jobs.add(commands.start(owner("backlog"), new Start("Apprendre Java"), "").jobId());
        }

        limited.relay();
        limited.relay();

        assertThat(sqs.sent).hasSize(2);
        assertThat(jobs.stream().map(this::jobStatus)).containsExactlyInAnyOrder("running", "running", "queued", "queued", "queued");

        var running = json.readTree(sqs.sent.getFirst().messageBody());
        sqs.inbox.add(message(json.writeValueAsString(new WorkerResult(2, UUID.fromString(running.path("jobId").asString()),
                UUID.fromString(running.path("requestId").asString()), Kind.brief_questionnaire, 1, ResultStatus.failed, null,
                "provider_unavailable", false))));
        limited.consume();
        limited.relay();
        assertThat(sqs.sent).hasSize(3);
    }

    @Test
    void theCommandExpiresWithTheResultTimeout() {
        var started = commands.start(owner("expires"), new Start("Apprendre Java"), "");

        var command = json.readTree(json.writeValueAsString(reserve(started.jobId()).command()));

        var lockedUntil = jdbc.sql("select locked_until from generation_jobs where id = :id").param("id", started.jobId())
                .query((r, n) -> r.getTimestamp(1).toInstant()).single();
        assertThat(Instant.parse(command.path("expiresAt").asString())).isEqualTo(lockedUntil).isAfter(Instant.now());
    }

    @Test
    void anSqsOutageDoesNotUseUpTheAttempts() {
        onlyThisTest();
        var started = commands.start(owner("outage"), new Start("Apprendre Java"), "");
        sqs.failSends = true;
        for (int i = 0; i < 4; i++) {
            transport.relay();
            expireLock(started.jobId());
            transport.recover();
            skipPublicationDelays();
        }
        assertThat(jobSummary(started.jobId())).isEqualTo("running/1/-");

        sqs.failSends = false;
        transport.relay();

        assertThat(sqs.sent).hasSize(1);
        assertThat(jdbc.sql("select locked_until > current_timestamp from generation_jobs where id = :id")
                .param("id", started.jobId()).query(Boolean.class).single()).isTrue();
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
        var candidate = dispatch.pending(100).stream().filter(c -> c.job().equals(jobId)).findFirst().orElseThrow();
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

    /** Makes PostgreSQL raise an error with this SQLSTATE while the action runs. */
    private void failing(String event, String state, Runnable action) {
        var table = event.substring(event.lastIndexOf(' ') + 1);
        jdbc.sql("create or replace function simulated_failure() returns trigger language plpgsql as "
                + "$$ begin raise exception 'simulated' using errcode = '" + state + "'; end $$").update();
        jdbc.sql("create trigger simulated_failure " + event + " for each row execute function simulated_failure()").update();
        try {
            action.run();
        } finally {
            jdbc.sql("drop trigger simulated_failure on " + table).update();
        }
    }

    private void skipPublicationDelays() {
        jdbc.sql("""
                update generation_job_outbox set publish_after = current_timestamp - interval '1 second'
                where state = 'pending'
                """).update();
    }

    private double outcomes(String outcome) {
        return meters.counter("courseai.generation.results", "outcome", outcome).count();
    }

    private String jobSummary(UUID job) {
        return jdbc.sql("""
                select status || '/' || attempt_count || '/' || coalesce(last_error_code, '-') from generation_jobs
                where id = :id
                """).param("id", job).query(String.class).single();
    }

    private String pipelineStatus(UUID request) {
        return jdbc.sql("select pipeline_status::text from generation_requests where id = :id").param("id", request)
                .query(String.class).single();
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
        volatile boolean failDeletes;
        volatile boolean failReceives;
        int receives;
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
            receives++;
            if (failReceives) {
                throw SdkClientException.create("simulated SQS outage");
            }
            if (inbox.isEmpty()) {
                return ReceiveMessageResponse.builder().messages(List.of()).build();
            }
            return ReceiveMessageResponse.builder().messages(inbox.removeFirst()).build();
        }

        @Override
        public DeleteMessageResponse deleteMessage(DeleteMessageRequest request) {
            if (failDeletes) {
                throw SdkClientException.create("simulated SQS outage");
            }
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
