package com.courseai.api.generation.config;

import java.io.IOException;
import java.util.Set;

import com.courseai.api.generation.repository.RateLimitRepository;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.web.servlet.HandlerInterceptor;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;

@Configuration(proxyBeanMethods = false)
public class GenerationRateLimit implements WebMvcConfigurer, HandlerInterceptor {

    /** Reads only consult state; the budget protects the commands that create or change work. */
    private static final Set<String> COUNTED_METHODS = Set.of("POST", "PUT", "PATCH", "DELETE");

    private final RateLimitRepository budgets;
    private final GenerationProperties.Admission policy;

    GenerationRateLimit(RateLimitRepository budgets, GenerationProperties settings) {
        this.budgets = budgets;
        this.policy = settings.admission();
    }

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(this).addPathPatterns("/api/generations", "/api/generations/**");
    }

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) throws IOException {
        var owner = request.getUserPrincipal();
        if (owner == null || !COUNTED_METHODS.contains(request.getMethod())) {
            return true;
        }
        var budget = budgets.consume(owner.getName(), policy.rateLimitWindow().toMillis() / 1000d,
                policy.rateLimitRequests());
        if (budget.used() <= policy.rateLimitRequests()) {
            return true;
        }
        response.setStatus(429);
        response.setHeader(HttpHeaders.CACHE_CONTROL, "no-store");
        response.setContentType(MediaType.APPLICATION_JSON_VALUE);
        response.setHeader(HttpHeaders.RETRY_AFTER, Long.toString(budget.retryAfterSeconds()));
        response.getWriter().write("""
                {"code":"rate_limit_exceeded","message":"too many requests"}""");
        return false;
    }
}
