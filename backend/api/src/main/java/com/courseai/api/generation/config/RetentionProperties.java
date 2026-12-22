package com.courseai.api.generation.config;

import java.time.Duration;

import jakarta.validation.constraints.AssertTrue;
import jakarta.validation.constraints.Positive;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.boot.context.properties.bind.DefaultValue;
import org.springframework.validation.annotation.Validated;

@Validated
@ConfigurationProperties("app.generation.retention")
public record RetentionProperties(
        @DefaultValue("true") boolean enabled,
        @DefaultValue("PT1H") Duration interval,
        @DefaultValue("1000") @Positive int batchSize,
        @DefaultValue("50") @Positive int maxBatchesPerRun,
        @DefaultValue("90d") Duration events,
        @DefaultValue("7d") Duration publishedOutbox,
        @DefaultValue("30d") Duration resultInbox,
        @DefaultValue("7d") Duration retryCommands,
        @DefaultValue("1d") Duration rateLimitBudgets) {

    @AssertTrue(message = "retention durations must be positive")
    public boolean isDurationsValid() {
        return isPositive(interval)
                && isPositive(events)
                && isPositive(publishedOutbox)
                && isPositive(resultInbox)
                && isPositive(retryCommands)
                && isPositive(rateLimitBudgets);
    }

    private static boolean isPositive(Duration duration) {
        return duration != null && duration.isPositive();
    }
}