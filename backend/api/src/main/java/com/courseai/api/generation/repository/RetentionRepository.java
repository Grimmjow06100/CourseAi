package com.courseai.api.generation.repository;

import java.time.Duration;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

/**
 * Batched deletes of expired history and delivery bookkeeping. Each call removes at most {@code batch} rows and
 * skips rows locked by another replica, so concurrent purges never wait on each other.
 */
@Repository
public class RetentionRepository {

    private final JdbcClient jdbc;

    RetentionRepository(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    /** Deletes old public events and marks the affected requests as having an incomplete history. */
    public int purgeEvents(Duration age, int batch) {
        return jdbc.sql("""
                with doomed as (
                    select id from generation_events
                    where occurred_at < current_timestamp - make_interval(secs => :age)
                    order by occurred_at, id limit :batch for update skip locked),
                gone as (
                    delete from generation_events e using doomed d where e.id = d.id returning e.request_id),
                marked as (
                    update generation_requests r set history_complete = false
                    where r.id in (select request_id from gone) and r.history_complete returning r.id)
                select count(*) from gone
                """).param("age", (double) age.toSeconds()).param("batch", batch).query(Integer.class).single();
    }

    public int purgePublishedOutbox(Duration age, int batch) {
        return jdbc.sql("""
                delete from generation_job_outbox o using (
                    select job_id, dispatch_seq from generation_job_outbox
                    where state = 'published' and published_at < current_timestamp - make_interval(secs => :age)
                    order by published_at limit :batch for update skip locked) d
                where o.job_id = d.job_id and o.dispatch_seq = d.dispatch_seq
                """).param("age", (double) age.toSeconds()).param("batch", batch).update();
    }

    public int purgeResultInbox(Duration age, int batch) {
        return jdbc.sql("""
                delete from generation_result_inbox i using (
                    select job_id, dispatch_seq from generation_result_inbox
                    where received_at < current_timestamp - make_interval(secs => :age)
                    order by received_at limit :batch for update skip locked) d
                where i.job_id = d.job_id and i.dispatch_seq = d.dispatch_seq
                """).param("age", (double) age.toSeconds()).param("batch", batch).update();
    }

    public int purgeRetryCommands(Duration age, int batch) {
        return jdbc.sql("""
                delete from generation_retry_commands c using (
                    select request_id, idempotency_key from generation_retry_commands
                    where created_at < current_timestamp - make_interval(secs => :age)
                    order by created_at limit :batch for update skip locked) d
                where c.request_id = d.request_id and c.idempotency_key = d.idempotency_key
                """).param("age", (double) age.toSeconds()).param("batch", batch).update();
    }

    public int purgeRateLimitBudgets(Duration age, int batch) {
        return jdbc.sql("""
                delete from generation_http_budgets b using (
                    select owner_id from generation_http_budgets
                    where window_start < current_timestamp - make_interval(secs => :age)
                    limit :batch for update skip locked) d
                where b.owner_id = d.owner_id
                """).param("age", (double) age.toSeconds()).param("batch", batch).update();
    }
}
