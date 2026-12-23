package com.courseai.api.generation.repository;

import java.util.List;
import java.util.UUID;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

import static com.courseai.api.generation.model.GenerationModels.*;

@Repository
public class DispatchRepository {

    public record Candidate(UUID job, UUID request, long sequence) {}

    private final JdbcClient jdbc;

    DispatchRepository(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    /**
     * Commands ready to be published. A job that is not running yet needs a free slot among {@code maxInFlight}, so
     * that the backlog waits here, where no result timeout runs, rather than in the queue. Local steps and commands
     * that already hold a slot are always returned. Replicas may exceed the limit briefly.
     */
    public List<Candidate> pending(int maxInFlight) {
        return jdbc.sql("""
                select job_id, request_id, dispatch_seq from (
                    select o.job_id, j.request_id, o.dispatch_seq, o.publish_after, s.needs_slot,
                      row_number() over (partition by s.needs_slot order by o.publish_after, o.job_id) as position
                    from generation_job_outbox o join generation_jobs j on j.id = o.job_id
                    join generation_requests r on r.id = j.request_id
                    cross join lateral (select j.status <> 'running'
                        and j.kind not in ('module_content', 'finalize_course') as needs_slot) s
                    where o.dispatch_seq = j.dispatch_seq and j.is_current
                      and j.generation_attempt = r.generation_attempt
                      and j.status in ('queued', 'retry_scheduled', 'running')
                      and (o.state = 'pending' or (o.state = 'publishing' and o.lease_until < current_timestamp))
                      and o.publish_after <= current_timestamp) ready
                where not needs_slot or position <= :maxInFlight
                    - (select count(*) from generation_jobs where is_current and status = 'running')
                order by publish_after, job_id limit 16
                """).param("maxInFlight", maxInFlight).query((r, n) -> new Candidate(r.getObject(1, UUID.class), r.getObject(2, UUID.class), r.getLong(3)))
                .list();
    }

    /**
     * Running jobs whose result is overdue. A command that never reached the queue is left out: the relay is still
     * trying to send it, and the worker had no chance to answer.
     */
    public List<Candidate> expired() {
        return jdbc.sql("""
                select j.id, j.request_id, j.dispatch_seq from generation_jobs j
                where j.status = 'running' and j.is_current and j.locked_until < current_timestamp
                  and not exists (select from generation_job_outbox o
                      where o.job_id = j.id and o.dispatch_seq = j.dispatch_seq and o.state <> 'published')
                order by j.locked_until, j.id limit 16
                """).query((r, n) -> new Candidate(r.getObject(1, UUID.class), r.getObject(2, UUID.class), r.getLong(3)))
                .list();
    }

    public boolean reserve(Candidate candidate, UUID token) {
        return jdbc.sql("""
                update generation_job_outbox set state = 'publishing', lease_token = :token,
                    lease_until = current_timestamp + interval '45 seconds', attempts = attempts + 1
                where job_id = :id and dispatch_seq = :seq and publish_after <= current_timestamp
                  and (state = 'pending' or (state = 'publishing' and lease_until < current_timestamp))
                """).param("id", candidate.job()).param("seq", candidate.sequence()).param("token", token).update() == 1;
    }

    public void markPublished(Candidate candidate, UUID token) {
        jdbc.sql("""
                update generation_job_outbox set state = 'published', published_at = current_timestamp,
                    lease_token = null, lease_until = null
                where job_id = :id and dispatch_seq = :seq and lease_token = :token
                """).param("id", candidate.job()).param("seq", candidate.sequence()).param("token", token).update();
    }

    public void release(Candidate candidate, UUID token) {
        jdbc.sql("""
                update generation_job_outbox set state = 'pending', lease_token = null, lease_until = null,
                  publish_after = current_timestamp + make_interval(secs => least(60, attempts * 3))
                where job_id = :id and dispatch_seq = :seq and lease_token = :token
                """).param("id", candidate.job()).param("seq", candidate.sequence()).param("token", token).update();
    }

    /** Lets the other commands go first after a failure that may pass. */
    public void postpone(Candidate candidate) {
        jdbc.sql("""
                update generation_job_outbox set publish_after = current_timestamp + interval '30 seconds'
                where job_id = :id and dispatch_seq = :seq and state <> 'published'
                """).param("id", candidate.job()).param("seq", candidate.sequence()).update();
    }

    /** Restarts the result timeout of a job whose command is about to be sent again. */
    public void renew(Job job, double leaseSeconds) {
        jdbc.sql("""
                update generation_jobs set locked_until = current_timestamp + make_interval(secs => :lease)
                where id = :id and status = 'running'
                """).param("id", job.id()).param("lease", leaseSeconds).update();
    }

    public void running(Job job, double leaseSeconds) {
        jdbc.sql("""
                update generation_jobs set status = 'running', attempt_count = attempt_count + 1,
                  locked_by = 'sqs', locked_until = current_timestamp + make_interval(secs => :lease),
                  started_at = coalesce(started_at, current_timestamp), last_error_code = null,
                  last_error_message = null, updated_at = current_timestamp
                where id = :id and status in ('queued', 'retry_scheduled') and attempt_count < max_attempts
                """).param("id", job.id()).param("lease", leaseSeconds).update();
    }

    public void completed(Job job) {
        jdbc.sql("""
                update generation_jobs set status = 'completed', locked_by = null, locked_until = null,
                    completed_at = current_timestamp, updated_at = current_timestamp
                where id = :id and status = 'running'
                """).param("id", job.id()).update();
    }

    public void fail(Job job, String code, boolean retry, int delay) {
        jdbc.sql("""
                update generation_jobs set status = cast(:state as generation_job_status), locked_by = null,
                    locked_until = null, last_error_code = :code, last_error_message = 'generation operation failed',
                    completed_at = case when :retry then null else current_timestamp end,
                    available_at = current_timestamp + make_interval(secs => :delay),
                    dispatch_seq = dispatch_seq + case when :retry then 1 else 0 end,
                    updated_at = current_timestamp
                where id = :id and status = 'running'
                """).param("id", job.id()).param("state", (retry ? JobStatus.retry_scheduled : JobStatus.failed).name())
                .param("code", code).param("retry", retry).param("delay", delay).update();
    }

    public boolean receive(Job job) {
        return jdbc.sql("""
                insert into generation_result_inbox(job_id, dispatch_seq) values (:id, :seq)
                on conflict do nothing
                """).param("id", job.id()).param("seq", job.dispatchSeq()).update() == 1;
    }

    public boolean received(UUID job, long sequence) {
        return jdbc.sql("""
                select exists(select from generation_result_inbox where job_id = :id and dispatch_seq = :seq)
                """).param("id", job).param("seq", sequence).query(Boolean.class).single();
    }
}
