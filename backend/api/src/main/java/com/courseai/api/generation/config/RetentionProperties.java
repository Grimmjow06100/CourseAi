package com.courseai.api.generation.config;

import java.time.Duration;

import jakarta.validation.constraints.Positive;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.boot.context.properties.bind.DefaultValue;
import org.springframework.validation.annotation.Validated;

/** How long the API keeps generation history and delivery bookkeeping before the purge removes it. */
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

    public RetentionProperties {
        for (var age : new Duration[] {interval, events, publishedOutbox, resultInbox, retryCommands, rateLimitBudgets}) {
            if (age == null || !age.isPositive()) {
                throw new IllegalArgumentException("generation retention interval and durations must be positive");
            }
        }
    }
}
