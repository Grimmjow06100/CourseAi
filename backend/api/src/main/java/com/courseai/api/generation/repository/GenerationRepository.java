package com.courseai.api.generation.repository;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import com.courseai.api.common.jdbc.Rows;

import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse.Pagination;
import io.opentelemetry.api.trace.Span;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.common.jdbc.Rows.instant;
import static com.courseai.api.common.jdbc.Rows.uuid;
import static com.courseai.api.generation.model.GenerationModels.*;

/**
 * Generation requests, jobs, sessions and analyses. Methods named {@code owned...}, {@code byKey}, {@code list},
 * {@code summaries} and {@code count} filter on the owner. The other methods take ids that the calling service has
 * already checked against the owner, or are used by the worker pipeline, which has no owner.
 */
@Repository
public class GenerationRepository {

    private static final String[] REQUEST_FIELDS = {"id", "owner_id", "initial_user_prompt", "pipeline_status",
            "current_step", "generation_attempt", "confirmed_brief", "created_at", "updated_at", "started_at",
            "completed_at", "tracking_revision", "history_complete"};
    private static final String[] JOB_FIELDS = {"id", "request_id", "parent_job_id", "kind", "status", "target_id",
            "priority", "attempt_count", "max_attempts", "available_at", "locked_until", "started_at", "completed_at",
            "last_error_code", "last_error_message", "created_at", "updated_at", "is_current", "operation_version",
            "supersedes_job_id", "generation_attempt", "dispatch_seq", "trace_parent"};
    private static final String REQUEST_COLUMNS = Rows.columns(null, REQUEST_FIELDS);
    private static final String JOB_COLUMNS = Rows.columns(null, JOB_FIELDS);
    private static final String STATUS_FILTER = """
            (:status = '' or r.pipeline_status = cast(nullif(:status, '') as generation_pipeline_status))""";
    private static final String NO_TARGET = "'00000000-0000-0000-0000-000000000000'::uuid";

    private final JdbcClient jdbc;
    private final JsonMapper json;

    GenerationRepository(JdbcClient jdbc, JsonMapper json) {
        this.jdbc = jdbc;
        this.json = json;
    }

    public Request owned(String owner, UUID id, boolean lock) {
        return jdbc.sql("select " + REQUEST_COLUMNS + " from generation_requests where id = :id and owner_id = :owner"
                        + (lock ? " for update" : ""))
                .param("id", id).param("owner", owner).query(this::requestRow).optional()
                .orElseThrow(() -> ApiException.notFound("generation request"));
    }

    public Optional<Request> lock(UUID id) {
        return jdbc.sql("select " + REQUEST_COLUMNS + " from generation_requests where id = :id for update")
                .param("id", id)
                .query(this::requestRow).optional();
    }

    /** One page of the owner's requests with their course, content state, session and first failed job. */
    public record SummaryRow(Request request, UUID courseId, CourseStatus courseStatus, boolean contentComplete,
                             Session session, JobStatus failedJobStatus, String failedJobErrorCode,
                             int failedJobAttempts, int failedJobMaxAttempts) {}

    public List<SummaryRow> summaries(String owner, String status, Pagination page) {
        String columns = Rows.columns("r", REQUEST_FIELDS);
        return jdbc.sql("""
                select %s, c.id as course_id, c.status as course_status,
                  coalesce(cs.content_complete, false) as content_complete,
                  s.id as session_id, s.version as session_version, s.status as session_status,
                  s.payload as session_payload, f.status as failed_status, f.last_error_code as failed_code,
                  f.attempt_count as failed_attempts, f.max_attempts as failed_max_attempts
                from generation_requests r
                left join courses c on c.request_id = r.id
                left join course_content_states cs on cs.course_id = c.id
                left join requirements_sessions s on s.request_id = r.id
                left join lateral (
                    select j.status, j.last_error_code, j.attempt_count, j.max_attempts from generation_jobs j
                    where j.request_id = r.id and j.is_current and j.status = 'failed'
                    order by j.created_at, j.id limit 1) f on r.pipeline_status in ('failed', 'partial')
                where r.owner_id = :owner and %s
                order by r.updated_at desc, r.id desc limit :size offset :offset
                """.formatted(columns, STATUS_FILTER)).param("owner", owner).param("status", status)
                .param("size", page.size()).param("offset", page.offset()).query((r, n) -> new SummaryRow(
                        requestRow(r, n), uuid(r, "course_id"), r.getString("course_status") == null ? null
                        : CourseStatus.valueOf(r.getString("course_status")),
                        r.getBoolean("content_complete"), r.getObject("session_id") == null ? null
                        : new Session(uuid(r, "session_id"), uuid(r, "id"), r.getInt("session_version"),
                                RequirementsStatus.valueOf(r.getString("session_status")), json(r, "session_payload")),
                        r.getString("failed_status") == null ? null
                        : JobStatus.valueOf(r.getString("failed_status")), r.getString("failed_code"), r.getInt("failed_attempts"),
                        r.getInt("failed_max_attempts"))).list();
    }

    public long count(String owner, String status) {
        return jdbc.sql("select count(*) from generation_requests r where r.owner_id = :owner and " + STATUS_FILTER)
                .param("owner", owner).param("status", status).query(Long.class).single();
    }

    public void lockAdmission(String owner) {
        jdbc.sql("select pg_advisory_xact_lock(hashtextextended(:owner, 0))").param("owner", owner)
                .query((row, number) -> true).single();
    }

    public long active(String owner) {
        return jdbc.sql("""
                select count(*) from generation_requests where owner_id = :owner
                and pipeline_status in ('queued', 'running', 'awaiting_clarification')
                """).param("owner", owner).query(Long.class).single();
    }

    public long daily(String owner) {
        return jdbc.sql("""
                select count(*) from generation_requests where owner_id = :owner
                and created_at >= current_timestamp - interval '24 hours'
                """).param("owner", owner).query(Long.class).single();
    }

    public long pending() {
        return jdbc.sql("""
                select count(*) from generation_jobs j join generation_requests r on r.id = j.request_id
                where j.is_current and j.generation_attempt = r.generation_attempt
                  and j.status in ('queued', 'running', 'retry_scheduled')
                """).query(Long.class).single();
    }

    public Request create(UUID id, String owner, String prompt) {
        return jdbc.sql("""
                insert into generation_requests(id, owner_id, initial_user_prompt, pipeline_status, current_step, updated_at)
                values (:id, :owner, :prompt, 'queued', 'brief_questionnaire', current_timestamp)
                returning %s
                """.formatted(REQUEST_COLUMNS)).param("id", id).param("owner", owner).param("prompt", prompt).query(this::requestRow).single();
    }

    public Request transition(UUID id, PipelineStatus status, String step, String failure) {
        return jdbc.sql("""
                update generation_requests set pipeline_status = cast(:status as generation_pipeline_status),
                  current_step = :step, failure_message = :failure,
                  started_at = case when :status = 'running' then coalesce(started_at, current_timestamp) else started_at end,
                  completed_at = case when :status in ('completed', 'failed', 'partial') then current_timestamp end,
                  updated_at = current_timestamp
                where id = :id returning %s
                """.formatted(REQUEST_COLUMNS)).param("id", id).param("status", status.name()).param("step", step).param("failure", failure)
                .query(this::requestRow).single();
    }

    /** Stores the confirmed brief and freezes the component catalog that every lesson of the course will use. */
    public Request confirm(UUID id, JsonNode brief) {
        return jdbc.sql("""
                update generation_requests set confirmed_brief = cast(:brief as jsonb), pipeline_status = 'queued',
                  mdx_catalog_version = (select version from mdx_catalog_versions where status = 'active'),
                  current_step = 'architecture', updated_at = current_timestamp where id = :id returning %s
                """.formatted(REQUEST_COLUMNS)).param("id", id).param("brief", brief.toString()).query(this::requestRow).single();
    }

    public void delete(UUID id) {
        jdbc.sql("delete from generation_requests where id = :id").param("id", id).update();
    }

    public Request restart(Request request, String step) {
        jdbc.sql("""
                update generation_jobs set status = 'cancelled', is_current = false,
                    locked_by = null, locked_until = null, completed_at = current_timestamp,
                    updated_at = current_timestamp
                where request_id = :id and generation_attempt = :attempt and is_current
                  and status in ('queued', 'running', 'retry_scheduled')
                """).param("id", request.id()).param("attempt", request.attempt()).update();
        return jdbc.sql("""
                update generation_requests set generation_attempt = generation_attempt + 1,
                  pipeline_status = 'queued', current_step = :step, failure_message = null,
                  started_at = null, completed_at = null, updated_at = current_timestamp
                where id = :id returning %s
                """.formatted(REQUEST_COLUMNS)).param("id", request.id()).param("step", step).query(this::requestRow).single();
    }

    public Optional<Job> byKey(String owner, String key) {
        return jdbc.sql("""
                select %s from generation_jobs j join generation_requests r on r.id = j.request_id
                where r.owner_id = :owner and j.idempotency_key = :key
                """.formatted(Rows.columns("j", JOB_FIELDS))).param("owner", owner).param("key", key).query(this::jobRow).optional();
    }

    public Optional<Job> current(Request r, Kind kind, UUID target) {
        // Same expression as the unique index generation_jobs_current_operation, so that the index is used.
        return jdbc.sql("""
                select %s from generation_jobs where request_id = :id and generation_attempt = :attempt
                  and kind = cast(:kind as generation_job_kind)
                  and coalesce(target_id, %s) = coalesce(cast(:target as uuid), %s)
                  and is_current
                """.formatted(JOB_COLUMNS, NO_TARGET, NO_TARGET)).param("id", r.id()).param("attempt", r.attempt()).param("kind", kind.name())
                .param("target", target).query(this::jobRow).optional();
    }

    public Job enqueue(Request r, Kind kind, UUID target, Job parent, Job previous, String key) {
        var context = Span.current().getSpanContext();
        var traceParent = context.isValid()
                ? "00-" + context.getTraceId() + "-" + context.getSpanId() + "-" + context.getTraceFlags().asHex()
                : parent == null ? null : parent.traceParent();
        var job = jdbc.sql("""
                insert into generation_jobs(request_id, kind, target_id, parent_job_id, idempotency_key,
                   generation_attempt, operation_version, supersedes_job_id, trace_parent)
                values (:request, cast(:kind as generation_job_kind), :target, :parent, :key, :attempt, :version, :previous, :traceParent)
                returning %s
                """.formatted(JOB_COLUMNS)).param("request", r.id()).param("kind", kind.name()).param("target", target)
                .param("parent", parent == null ? null : parent.id()).param("key", key).param("attempt", r.attempt())
                .param("version", previous == null ? 1 : previous.operationVersion() + 1)
                .param("previous", previous == null ? null : previous.id()).param("traceParent", traceParent)
                .query(this::jobRow).single();
        outbox(job, 0);
        return job;
    }

    public void outbox(Job job, int delaySeconds) {
        jdbc.sql("""
                insert into generation_job_outbox(job_id, dispatch_seq, publish_after)
                values (:id, :seq, current_timestamp + make_interval(secs => :delay))
                on conflict do nothing
                """).param("id", job.id()).param("seq", job.dispatchSeq()).param("delay", delaySeconds).update();
    }

    public void supersede(Job job) {
        jdbc.sql("""
                update generation_jobs set is_current = false,
                  status = case when status in ('queued', 'running', 'retry_scheduled')
                                then 'cancelled'::generation_job_status else status end,
                  completed_at = coalesce(completed_at, current_timestamp),
                  locked_by = null, locked_until = null, updated_at = current_timestamp
                where id = :id
                """).param("id", job.id()).update();
    }

    public Optional<Job> lockJob(UUID id) {
        return jdbc.sql("select " + JOB_COLUMNS + " from generation_jobs where id = :id for update").param("id", id)
                .query(this::jobRow).optional();
    }

    public Job ownedJob(String owner, UUID id) {
        return jdbc.sql("""
                select %s from generation_jobs j join generation_requests r on r.id = j.request_id
                where j.id = :id and r.owner_id = :owner
                """.formatted(Rows.columns("j", JOB_FIELDS))).param("id", id).param("owner", owner).query(this::jobRow).optional()
                .orElseThrow(() -> ApiException.notFound("generation job"));
    }

    public List<Job> jobs(Request request) {
        return jdbc.sql("select " + JOB_COLUMNS + " from generation_jobs where request_id = :id order by created_at, id")
                .param("id", request.id()).query(this::jobRow).list();
    }

    public Session session(UUID request) {
        return jdbc.sql("select id, version, status, payload from requirements_sessions where request_id = :id")
                .param("id", request)
                .query((row, n) -> new Session(row.getObject("id", UUID.class), request, row.getInt("version"),
                        RequirementsStatus.valueOf(row.getString("status")), json(row, "payload"))).optional().orElse(null);
    }

    public void saveSession(Session session) {
        jdbc.sql("""
                insert into requirements_sessions(id, request_id, version, status, payload, created_at, updated_at)
                values (:id, :request, :version, :status, cast(:payload as jsonb), current_timestamp, current_timestamp)
                on conflict(request_id) do update set version = excluded.version, status = excluded.status,
                  payload = excluded.payload, updated_at = current_timestamp
                """).param("id", session.id()).param("request", session.requestId()).param("version", session.version())
                .param("status", session.status().name()).param("payload", session.payload().toString()).update();
    }

    public Optional<Analysis> latestAnalysis(UUID id) {
        return jdbc.sql("""
                select id, version, decision, payload from generation_analyses
                where request_id = :request order by version desc limit 1
                """).param("request", id).query((r, n) -> new Analysis(r.getObject("id", UUID.class),
                        r.getInt("version"), r.getString("decision"), json(r, "payload"))).optional();
    }

    public void saveAnalysis(UUID request, int basedOn, Analysis analysis, JsonNode raw, String promptVersion) {
        jdbc.sql("""
                insert into generation_analyses(id, request_id, version, based_on_requirements_version, decision,
                   payload, raw_output, prompt_version, completed_at)
                values (:id, :request, :version, :basedOn, :decision, cast(:payload as jsonb),
                  cast(:raw as jsonb), :promptVersion, current_timestamp)
                """).param("id", analysis.id()).param("request", request).param("version", analysis.version())
                .param("basedOn", basedOn).param("decision", analysis.decision())
                .param("payload", analysis.payload().toString()).param("raw", raw.toString())
                .param("promptVersion", promptVersion).update();
    }

    public record RetryCommand(JsonNode payload, JsonNode result) {}

    public RetryCommand retryCommand(UUID request, String key) {
        return jdbc.sql("select payload, result from generation_retry_commands where request_id = :id and idempotency_key = :key")
                .param("id", request).param("key", key)
                .query((row, n) -> new RetryCommand(json(row, "payload"), json(row, "result"))).optional().orElse(null);
    }

    public void saveRetryCommand(UUID request, String key, JsonNode payload, JsonNode result) {
        jdbc.sql("""
                insert into generation_retry_commands(request_id, idempotency_key, payload, result)
                values (:id, :key, cast(:payload as jsonb), cast(:result as jsonb))
                """).param("id", request).param("key", key).param("payload", payload.toString())
                .param("result", result.toString()).update();
    }

    private Request requestRow(ResultSet r, int n) throws SQLException {
        return new Request(r.getObject("id", UUID.class), r.getString("owner_id"), r.getString("initial_user_prompt"),
                PipelineStatus.valueOf(r.getString("pipeline_status")), r.getString("current_step"), r.getInt("generation_attempt"),
                json(r, "confirmed_brief"), instant(r, "created_at"), instant(r, "updated_at"), instant(r, "started_at"),
                instant(r, "completed_at"), r.getLong("tracking_revision"), r.getBoolean("history_complete"));
    }

    private Job jobRow(ResultSet r, int n) throws SQLException {
        return new Job(r.getObject("id", UUID.class), r.getObject("request_id", UUID.class),
                r.getObject("parent_job_id", UUID.class), Kind.valueOf(r.getString("kind")), JobStatus.valueOf(r.getString("status")),
                r.getObject("target_id", UUID.class), r.getInt("priority"), r.getInt("attempt_count"),
                r.getInt("max_attempts"), instant(r, "available_at"), instant(r, "locked_until"),
                instant(r, "started_at"), instant(r, "completed_at"), r.getString("last_error_code"),
                r.getString("last_error_message") == null ? null : "generation operation failed",
                instant(r, "created_at"), instant(r, "updated_at"), r.getBoolean("is_current"), r.getInt("operation_version"),
                r.getObject("supersedes_job_id", UUID.class), r.getInt("generation_attempt"), r.getLong("dispatch_seq"),
                r.getString("trace_parent"));
    }

    private JsonNode json(ResultSet r, String field) throws SQLException {
        return Rows.json(json, r, field);
    }

}
