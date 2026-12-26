package com.courseai.api.generation.config;

import java.net.URI;
import java.time.Duration;
import java.util.Objects;

import jakarta.validation.Valid;
import jakarta.validation.constraints.AssertTrue;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.PositiveOrZero;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;

@Validated
@ConfigurationProperties("app.generation")
public record GenerationProperties(@Valid Admission admission, @Valid Requirements requirements,
        @NotNull @Valid QuizQuestions quizQuestions, @Valid Messaging messaging) {

    public record Admission(@Positive int maxActivePerUser, @Positive int maxDailyPerUser,
            @Positive int maxPendingJobs, @Positive int rateLimitRequests, Duration rateLimitWindow) {

        @AssertTrue(message = "rate-limit-window must be positive")
        public boolean isRateLimitWindowValid() {
            return rateLimitWindow != null && rateLimitWindow.isPositive();
        }
    }

    /** Bounds of the single questionnaire, sent to the worker with each job. */
    public record Requirements(@Positive int maxRootQuestions, @Positive int maxQuestions,
            @PositiveOrZero int maxDependencyDepth, @Min(2) int maxOptionsPerQuestion,
            @Positive int maxQuestionLength, @Positive int maxOptionLength) {

        @AssertTrue(message = "max-root-questions must not exceed max-questions")
        public boolean isQuestionLimitsValid() {
            return maxRootQuestions <= maxQuestions;
        }
    }

    /** Number of questions expected in each generated quiz. */
    public record QuizQuestions(@NotNull @Valid Range lesson, @NotNull @Valid Range module, @NotNull @Valid Range course) {}

    public record Range(@Positive int min, @Positive int max) {

        @AssertTrue(message = "min must not exceed max")
        public boolean isOrdered() {
            return min <= max;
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
