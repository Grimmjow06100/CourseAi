package com.courseai.api.generation.config;

import java.io.IOException;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.web.servlet.HandlerInterceptor;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

@Configuration(proxyBeanMethods = false)
public class GenerationRateLimit implements WebMvcConfigurer, HandlerInterceptor {

    private final JdbcClient jdbc;
    private final GenerationProperties.Admission policy;

    GenerationRateLimit(JdbcClient jdbc, GenerationProperties settings) {
        this.jdbc = jdbc;
        this.policy = settings.admission();
    }

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(this).addPathPatterns("/api/generations", "/api/generations/**");
    }

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) throws IOException {
        var owner = request.getUserPrincipal();
        if (owner == null || "OPTIONS".equals(request.getMethod())) {
            return true;
        }
        // Every replica consumes the same owner budget. PostgreSQL serializes the upsert per owner.
        var budget = jdbc.sql("""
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
                """).param("owner", owner.getName()).param("window", policy.rateLimitWindow().toMillis() / 1000d)
                .param("limit", (long) policy.rateLimitRequests())
                .query((r, n) -> new Budget(r.getLong("used"), r.getLong("retry_after"))).single();
        if (budget.used() <= policy.rateLimitRequests()) {
            return true;
        }
        response.setStatus(429);
        response.setContentType(MediaType.APPLICATION_JSON_VALUE);
        response.setHeader(HttpHeaders.RETRY_AFTER, Long.toString(budget.retryAfter()));
        response.getWriter().write("""
                {"code":"rate_limit_exceeded","message":"too many requests"}""");
        return false;
    }

    private record Budget(long used, long retryAfter) {}
}
