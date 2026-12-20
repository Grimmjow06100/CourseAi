package com.courseai.api.generation.repository;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;

/** Per-owner request budget shared by every API replica. */
@Repository
public class RateLimitRepository {

    public record Budget(long used, long retryAfterSeconds) {}

    private final JdbcClient jdbc;

    RateLimitRepository(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    /** Counts one request in the owner's current window. PostgreSQL serializes the upsert per owner. */
    public Budget consume(String owner, double windowSeconds, long limit) {
        return jdbc.sql("""
                insert into generation_http_budgets(owner_id, window_start, used)
                values (:owner, current_timestamp, 1)
                on conflict(owner_id) do update set
                  window_start = case
                    when generation_http_budgets.window_start + make_interval(secs => :window) <= current_timestamp
                    then current_timestamp else generation_http_budgets.window_start end,
                  used = case
                    when generation_http_budgets.window_start + make_interval(secs => :window) <= current_timestamp
                    then 1 else least(generation_http_budgets.used + 1, :limit + 1) end
                returning used, greatest(1, ceil(extract(epoch from
                    window_start + make_interval(secs => :window) - current_timestamp)))::bigint as retry_after
                """).param("owner", owner).param("window", windowSeconds).param("limit", limit)
                .query((r, n) -> new Budget(r.getLong("used"), r.getLong("retry_after"))).single();
    }
}
