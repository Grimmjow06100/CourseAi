package com.courseai.api.generation.service;

import com.courseai.api.generation.repository.CourseMaterialRepository;
import com.courseai.api.generation.repository.GenerationRepository;

import java.time.Instant;
import java.util.Arrays;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.UUID;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import com.courseai.api.catalog.service.CatalogService;
import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse;
import com.courseai.api.common.http.PageResponse.Pagination;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Isolation;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.JsonNode;

import static com.courseai.api.generation.model.GenerationJson.*;
import static com.courseai.api.generation.model.GenerationModels.*;

@Service
@Transactional(readOnly = true, isolation = Isolation.REPEATABLE_READ)
public class GenerationQueryService {

    public record JobView(UUID id, UUID requestId, UUID parentJobId, Kind kind, JobStatus status, UUID targetId, int priority,
                   int attemptCount, int maxAttempts, Instant availableAt, Instant lockedUntil, Instant startedAt,
                   Instant completedAt, String lastErrorCode, String lastErrorMessage, Instant createdAt,
                   Instant updatedAt, boolean isCurrent, int operationVersion, UUID supersedesJobId, int generationAttempt) {
        static JobView of(Job j) {
            return new JobView(j.id(), j.requestId(), j.parentJobId(), j.kind(), j.status(), j.targetId(), j.priority(),
                    j.attemptCount(), j.maxAttempts(), j.availableAt(), j.lockedUntil(), j.startedAt(), j.completedAt(),
                    publicFailure(j), j.lastErrorMessage(), j.createdAt(), j.updatedAt(), j.isCurrent(),
                    j.operationVersion(), j.supersedesJobId(), j.generationAttempt());
        }
    }

    public record Summary(int generationAttempt, boolean contentComplete, String failureCode, UUID requestId, UUID courseId,
                   String initialUserPrompt, String title, PipelineStatus pipelineStatus, RequirementsStatus requirementsStatus,
                   CourseStatus courseStatus, String currentStep, boolean isOutOfScope, boolean requiresUserAction,
                   String failureMessage, Instant createdAt, Instant updatedAt) {}

    public record Status(int generationAttempt, boolean contentComplete, String failureCode, UUID requestId, UUID courseId,
                  PipelineStatus pipelineStatus, CourseStatus courseStatus, String currentStep, String failureMessage,
                  AnalysisView analysis, RequirementsView requirements, JsonNode confirmedBrief, Action actionRequired) {}

    public record AnalysisView(int version, String decision, JsonNode fieldsToClarify, String outOfScopeReason,
                        String warningMessage) {}
    public record RequirementsView(String stopReason, int version, RequirementsStatus status, JsonNode draftBrief,
                            JsonNode missingRequiredFields, JsonNode assumptions, JsonNode conflicts,
                            Questionnaire currentQuestionnaire) {}
    public record Questionnaire(String roundId, int sequence, int version, JsonNode questions) {}
    public record Action(String type, String url, int requirementsVersion, String roundId) {}
    public record Result(RequestView request, Object course) {}
    public record RequestView(int generationAttempt, UUID id, String initialUserPrompt, PipelineStatus pipelineStatus,
                       String currentStep, String failureMessage, Instant startedAt, Instant completedAt,
                       AnalysisView analysis, RequirementsView requirements, JsonNode confirmedBrief,
                       Instant createdAt, Instant updatedAt) {}

    private final GenerationRepository store;
    private final CourseMaterialRepository courses;
    private final CatalogService catalog;

    GenerationQueryService(GenerationRepository store, CourseMaterialRepository courses, CatalogService catalog) {
        this.store = store;
        this.courses = courses;
        this.catalog = catalog;
    }

    public PageResponse<Summary> list(String owner, String status, Pagination page) {
        String filter = status.strip().toLowerCase(Locale.ROOT);
        if (!filter.isEmpty() && Arrays.stream(PipelineStatus.values()).noneMatch(s -> s.name().equals(filter))) {
            throw ApiException.badRequest("invalid status query parameter");
        }
        var items = store.summaries(owner, filter, page).stream().map(GenerationQueryService::summary).toList();
        return page.result(items, store.count(owner, filter));
    }

    public Status status(String owner, UUID id) {
        var request = store.owned(owner, id, false);
        var course = courses.course(id).orElse(null);
        var session = requirementView(store.session(id));
        var action = action(request, session);
        return new Status(request.attempt(), course != null && course.complete(), failure(request), id,
                course == null ? null : course.id(), request.status(), course == null ? null : course.status(),
                request.step(), failureMessage(request), analysis(id), session,
                request.confirmedBrief() == null ? null : publicBrief(request.confirmedBrief()), action);
    }

    public Result result(String owner, UUID id) {
        var request = store.owned(owner, id, false);
        if (request.status() != PipelineStatus.completed) {
            throw ApiException.conflict("generation_not_completed", "generation is not completed");
        }
        var course = courses.course(id).orElseThrow(() -> ApiException.notFound("course"));
        var view = new RequestView(request.attempt(), id, request.prompt(), request.status(), request.step(),
                failureMessage(request), request.startedAt(), request.completedAt(), analysis(id),
                requirementView(store.session(id)), request.confirmedBrief() == null ? null : publicBrief(request.confirmedBrief()),
                request.createdAt(), request.updatedAt());
        return new Result(view, catalog.course(owner, course.id()));
    }

    public List<JobView> jobs(String owner, UUID id) {
        return store.jobs(store.owned(owner, id, false)).stream().map(JobView::of).toList();
    }

    public JobView job(String owner, UUID id) {
        return JobView.of(store.ownedJob(owner, id));
    }

    private static Summary summary(GenerationRepository.SummaryRow row) {
        var request = row.request();
        var session = requirementView(row.session());
        var title = value(session.draftBrief(), "title");
        var failure = row.failedJobStatus() == null || !request.status().stopped() ? null
                : publicFailure(row.failedJobStatus(), row.failedJobErrorCode(), row.failedJobAttempts(),
                        row.failedJobMaxAttempts());
        return new Summary(request.attempt(), row.courseId() != null && row.contentComplete(), failure, request.id(),
                row.courseId(), request.prompt(), title, request.status(), session.status(), row.courseStatus(),
                request.step(), session.status() == RequirementsStatus.out_of_scope, action(request, session) != null,
                failureMessage(request), request.createdAt(), request.updatedAt());
    }

    private static RequirementsView requirementView(Session session) {
        if (session == null) {
            return new RequirementsView(null, 0, RequirementsStatus.collecting, publicBrief(null), NODES.arrayNode(),
                    NODES.arrayNode(), NODES.arrayNode(), null);
        }
        var source = session.payload();
        var round = field(source, "currentRound");
        var questions = NODES.arrayNode();
        for (var question : array(round, "questions")) {
            var view = copy(question);
            view.set("options", array(question, "options"));
            view.set("targetFields", array(question, "targetFields"));
            questions.add(view);
        }
        var questionnaire = session.status() == RequirementsStatus.awaiting_answer
                ? new Questionnaire(value(round, "id"), field(round, "sequence").asInt(), field(round, "version").asInt(),
                questions) : null;
        return new RequirementsView(field(source, "stopReason").asString(null), session.version(), session.status(),
                publicBrief(field(source, "draftBrief")), array(source, "missingRequiredFields"),
                array(source, "assumptions"), array(source, "conflicts"), questionnaire);
    }

    private AnalysisView analysis(UUID request) {
        return store.latestAnalysis(request).map(value -> new AnalysisView(value.version(), value.decision(),
                array(value.payload(), "fieldsToClarify"), field(value.payload(), "outOfScopeReason").asString(null),
                field(value.payload(), "warningMessage").asString(null))).orElse(null);
    }

    private static Action action(Request request, RequirementsView session) {
        if (request.status() != PipelineStatus.awaiting_clarification) {
            return null;
        }
        String base = "/api/generations/" + request.id() + "/requirements/";
        return switch (session.status()) {
            case awaiting_answer -> new Action("submit_answers", base + "answers", session.version(),
                    session.currentQuestionnaire().roundId());
            case ready_for_confirmation -> new Action("confirm_brief", base + "confirm", session.version(), null);
            default -> null;
        };
    }

    public static String publicFailure(Job job) {
        return publicFailure(job.status(), job.lastErrorCode(), job.attemptCount(), job.maxAttempts());
    }

    private static String publicFailure(JobStatus status, String errorCode, int attempts, int maxAttempts) {
        if (status == JobStatus.cancelled) {
            return "cancelled";
        }
        if (status != JobStatus.failed && status != JobStatus.retry_scheduled) {
            return null;
        }
        if (errorCode != null && Set.of("invalid_command", "invalid_api_key", "insufficient_quota", "model_not_found",
                "invalid_request_error", "openai_http_400", "openai_http_401", "openai_http_403",
                "openai_http_404").contains(errorCode)) {
            return "operator_action_required";
        }
        return attempts >= maxAttempts ? "retry_exhausted" : "generation_failed";
    }

    private String failure(Request request) {
        if (!request.status().stopped()) {
            return null;
        }
        return store.jobs(request).stream().filter(j -> j.isCurrent() && j.status() == JobStatus.failed)
                .map(GenerationQueryService::publicFailure).findFirst().orElse(null);
    }

    private static String failureMessage(Request request) {
        return request.status().stopped() ? "generation could not be completed" : null;
    }

    private static JsonNode publicBrief(JsonNode source) {
        var brief = copy(source);
        for (var field : List.of("goals", "secondaryGoals", "priorExperience", "prerequisites")) {
            if (!brief.path(field).isArray()) {
                brief.putArray(field);
            }
        }
        for (var field : List.of("title", "synopsis", "subject", "currentLevel", "targetLevel", "primaryGoal", "language")) {
            if (!brief.path(field).isString()) {
                brief.put(field, "");
            }
        }
        for (var field : List.of("scope", "schedule", "pedagogy", "assessment", "constraints", "freshness", "resolution")) {
            if (!brief.path(field).isObject()) {
                brief.putObject(field);
            }
        }
        return brief;
    }
}
