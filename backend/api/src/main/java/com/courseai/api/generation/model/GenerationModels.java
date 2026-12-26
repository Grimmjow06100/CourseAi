package com.courseai.api.generation.model;

import java.time.Instant;
import java.util.List;
import java.util.UUID;
import com.fasterxml.jackson.annotation.JsonProperty;

import jakarta.validation.Valid;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.Size;
import tools.jackson.databind.JsonNode;

public final class GenerationModels {

    private GenerationModels() {}

    public enum Kind {
        brief_questionnaire, brief_finalize, architecture, lesson_plan, lesson_content, module_quiz, course_quiz,
        module_content, finalize_course;

        /** The API settles these jobs itself: it never sends them to the worker. */
        public boolean local() {
            return this == module_content || this == finalize_course;
        }

        public boolean brief() {
            return this == brief_questionnaire || this == brief_finalize;
        }
    }

    // Constant names are the wire and database values, as for Kind. StatusVocabularyTests and GenerationFlowTests
    // compare them with the OpenAPI contract, the worker and PostgreSQL.

    public enum PipelineStatus {
        queued, running, awaiting_clarification, completed, failed, partial;

        public boolean stopped() {
            return this == failed || this == partial;
        }
    }

    public enum JobStatus {
        queued, running, retry_scheduled, completed, failed, cancelled;

        public boolean active() {
            return this == queued || this == running || this == retry_scheduled;
        }
    }

    public enum RequirementsStatus {
        analyzing, awaiting_answer, finalizing, ready_for_confirmation, completed, out_of_scope, cancelled, failed;

        /** The request ended without a course and cannot be retried. */
        public boolean closed() {
            return this == out_of_scope || this == cancelled;
        }
    }

    public enum ResultStatus {
        success, failed
    }

    public record Request(UUID id, String owner, String prompt, PipelineStatus status, String step, int attempt,
                   JsonNode confirmedBrief, Instant createdAt, Instant updatedAt, Instant startedAt,
                   Instant completedAt, long revision, boolean historyComplete) {}

    public record Job(UUID id, UUID requestId, UUID parentJobId, Kind kind, JobStatus status, UUID targetId, int priority,
               int attemptCount, int maxAttempts, Instant availableAt, Instant lockedUntil, Instant startedAt,
               Instant completedAt, String lastErrorCode, String lastErrorMessage, Instant createdAt,
               Instant updatedAt, boolean isCurrent, int operationVersion, UUID supersedesJobId,
               int generationAttempt, long dispatchSeq, String traceParent) {}

    public record Started(UUID jobId, UUID requestId, PipelineStatus status, JobStatus jobStatus, String statusUrl,
                   String jobStatusUrl, String resultUrl) {
        public static Started of(Request request, Job job) {
            var path = "/api/generations/" + request.id();
            return new Started(job.id(), request.id(), request.status(), job.status(), path + "/status",
                    "/api/generation-jobs/" + job.id(), path + "/result");
        }
    }

    public record Start(@NotBlank @Size(max = 4000) String prompt) {}
    public record Confirmation(@Positive int requirementsVersion,
                   @Size(max = 6) List<@NotNull @Valid BriefOverride> overrides) {}
    /** A correction of one closed field of the brief, see {@code BriefOverrides}. */
    public record BriefOverride(@NotBlank @Size(max = 100) String fieldPath, @NotNull JsonNode value) {}
    public record Answers(@Positive int requirementsVersion, @NotNull @Size(max = 100) List<@NotNull @Valid Answer> answers) {}
    public record Answer(@NotBlank @Size(max = 200) String questionId, @Size(max = 50) List<@NotNull @Size(max = 500) String> selectedValues,
                  @JsonProperty("boolean") Boolean booleanValue) {}
    public record Session(UUID id, UUID requestId, int version, RequirementsStatus status, JsonNode payload) {}
    public record Analysis(UUID id, int version, String decision, JsonNode payload) {}
    /** The worker drops a command received after {@code expiresAt}: its result would be ignored. */
    public record Command(int version, UUID jobId, UUID requestId, Kind kind, long dispatchSeq, Instant expiresAt,
                          JsonNode input) {}
    public record WorkerResult(int version, UUID jobId, UUID requestId, Kind kind, long dispatchSeq, ResultStatus status,
                        JsonNode output, String errorCode, Boolean retryable) {}
}
