package com.courseai.api.generation.config;

import java.net.URI;
import java.time.Duration;
import java.util.Objects;

import jakarta.validation.Valid;
import jakarta.validation.constraints.AssertTrue;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.PositiveOrZero;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;

@Validated
@ConfigurationProperties("app.generation")
public record GenerationProperties(@Valid Admission admission, @Valid Requirements requirements,
        @Valid Messaging messaging) {

    public record Admission(@Positive int maxActivePerUser, @Positive int maxDailyPerUser,
            @Positive int maxPendingJobs, @Positive int rateLimitRequests, Duration rateLimitWindow) {

        @AssertTrue(message = "rate-limit-window must be positive")
        public boolean isRateLimitWindowValid() {
            return rateLimitWindow != null && rateLimitWindow.isPositive();
        }
    }

    public record Requirements(boolean limitsEnabled, @Positive int maxAnalyses, Duration maxCollectionTime,
            @Positive int maxForms, @PositiveOrZero int maxOptionalQuestions, @Positive int maxQuestionsPerForm,
            @Positive int maxQuestionsTotal, @PositiveOrZero int maxRequiredQuestions) {

        @AssertTrue(message = "max-collection-time must be positive")
        public boolean isMaxCollectionTimeValid() {
            return maxCollectionTime != null && maxCollectionTime.isPositive();
        }

        @AssertTrue(message = "question limits must fit within the configured forms and total")
        public boolean isQuestionLimitsValid() {
            return !limitsEnabled || (maxQuestionsPerForm <= maxQuestionsTotal
                    && maxQuestionsTotal <= (long) maxForms * maxQuestionsPerForm
                    && (long) maxRequiredQuestions + maxOptionalQuestions <= maxQuestionsTotal);
        }
    }

    public record Messaging(URI commandQueueUrl, URI resultQueueUrl, @Positive int maxInFlight) {

        @AssertTrue(message = "command-queue-url and result-queue-url must be distinct HTTP(S) URLs when configured")
        public boolean isQueuePairValid() {
            if (commandQueueUrl == null && resultQueueUrl == null) {
                return true;
            }
            return isQueueUrl(commandQueueUrl) && isQueueUrl(resultQueueUrl)
                    && !Objects.equals(commandQueueUrl, resultQueueUrl);
        }

        private static boolean isQueueUrl(URI url) {
            return url != null && url.getHost() != null
                    && ("http".equalsIgnoreCase(url.getScheme()) || "https".equalsIgnoreCase(url.getScheme()))
                    && url.getRawUserInfo() == null && url.getRawQuery() == null && url.getRawFragment() == null
                    && url.getPath().length() > 1;
        }
    }
}
