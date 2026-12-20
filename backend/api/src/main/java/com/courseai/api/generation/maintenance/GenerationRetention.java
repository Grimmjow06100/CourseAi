package com.courseai.api.generation.maintenance;

import java.time.Duration;
import java.util.function.BiFunction;

import com.courseai.api.generation.config.RetentionProperties;
import com.courseai.api.generation.repository.RetentionRepository;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.boot.autoconfigure.condition.ConditionalOnBooleanProperty;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.scheduling.annotation.EnableScheduling;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.scheduling.concurrent.ThreadPoolTaskScheduler;

/**
 * Purges generation history and delivery bookkeeping that the API no longer needs. The worker used to own this
 * maintenance; since it no longer connects to PostgreSQL, the API runs it on every replica.
 */
@Configuration(proxyBeanMethods = false)
@EnableScheduling
@ConditionalOnBooleanProperty(name = "app.generation.retention.enabled", matchIfMissing = true)
public class GenerationRetention {

    private static final Logger LOG = LoggerFactory.getLogger(GenerationRetention.class);

    private final RetentionRepository retention;
    private final RetentionProperties properties;

    GenerationRetention(RetentionRepository retention, RetentionProperties properties) {
        this.retention = retention;
        this.properties = properties;
    }

    @Bean
    ThreadPoolTaskScheduler retentionScheduler() {
        var scheduler = new ThreadPoolTaskScheduler();
        scheduler.setPoolSize(1);
        scheduler.setThreadNamePrefix("generation-retention-");
        return scheduler;
    }

    @Scheduled(initialDelayString = "PT1M", fixedDelayString = "${app.generation.retention.interval:PT1H}",
            scheduler = "retentionScheduler")
    public void purge() {
        purge("events", properties.events(), retention::purgeEvents);
        purge("published outbox", properties.publishedOutbox(), retention::purgePublishedOutbox);
        purge("result inbox", properties.resultInbox(), retention::purgeResultInbox);
        purge("retry commands", properties.retryCommands(), retention::purgeRetryCommands);
        purge("rate limit budgets", properties.rateLimitBudgets(), retention::purgeRateLimitBudgets);
    }

    private void purge(String name, Duration age, BiFunction<Duration, Integer, Integer> batch) {
        try {
            int total = 0;
            for (int run = 0; run < properties.maxBatchesPerRun(); run++) {
                int deleted = batch.apply(age, properties.batchSize());
                total += deleted;
                if (deleted < properties.batchSize()) {
                    break;
                }
            }
            if (total > 0) {
                LOG.info("Generation retention removed {} {} rows", total, name);
            }
        } catch (RuntimeException error) {
            LOG.warn("Generation retention of {} failed: {}", name, error.getClass().getSimpleName());
        }
    }
}
