package com.courseai.api.generation.service;

import com.courseai.api.generation.repository.CourseMaterialRepository;
import com.courseai.api.generation.repository.GenerationRepository;

import java.time.Instant;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.UUID;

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

    private static final Set<String> PIPELINE = Set.of("", "queued", "running", "awaiting_clarification", "completed",
            "partial", "failed");

    public record JobView(UUID id, UUID requestId, UUID parentJobId, Kind kind, String status, UUID targetId, int priority,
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
                   String initialUserPrompt, String title, String pipelineStatus, String requirementsStatus,
                   String courseStatus, String currentStep, boolean isOutOfScope, boolean requiresUserAction,
                   String failureMessage, Instant createdAt, Instant updatedAt) {}

    public record Status(int generationAttempt, boolean contentComplete, String failureCode, UUID requestId, UUID courseId,
                  String pipelineStatus, String courseStatus, String currentStep, String failureMessage,
                  AnalysisView analysis, RequirementsView requirements, JsonNode confirmedBrief, Action actionRequired) {}

    public record AnalysisView(int version, String decision, JsonNode fieldsToClarify, String outOfScopeReason,
                        String warningMessage) {}
    public record RequirementsView(String stopReason, int version, String status, JsonNode draftBrief,
                            JsonNode missingRequiredFields, JsonNode assumptions, JsonNode conflicts,
                            Questionnaire currentQuestionnaire) {}
    public record Questionnaire(String roundId, int sequence, int version, JsonNode questions) {}
    public record Action(String type, String url, int requirementsVersion, String roundId) {}
    public record Result(RequestView request, Object course) {}
    public record RequestView(int generationAttempt, UUID id, String initialUserPrompt, String pipelineStatus,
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
        if (!PIPELINE.contains(filter)) {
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
        if (!"completed".equals(request.status())) {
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
        var title = value(session.draftBrief(), "Title");
        var failure = row.failedJobStatus() == null || !Set.of("failed", "partial").contains(request.status()) ? null
                : publicFailure(row.failedJobStatus(), row.failedJobErrorCode(), row.failedJobAttempts(),
                        row.failedJobMaxAttempts());
        return new Summary(request.attempt(), row.courseId() != null && row.contentComplete(), failure, request.id(),
                row.courseId(), request.prompt(), title, request.status(), session.status(), row.courseStatus(),
                request.step(), "out_of_scope".equals(session.status()), action(request, session) != null,
                failureMessage(request), request.createdAt(), request.updatedAt());
    }

    private static RequirementsView requirementView(Session session) {
        if (session == null) {
            return new RequirementsView(null, 0, "collecting", publicBrief(null), NODES.arrayNode(),
                    NODES.arrayNode(), NODES.arrayNode(), null);
        }
        var source = session.payload();
        var round = field(source, "CurrentRound");
        var questions = NODES.arrayNode();
        for (var question : array(round, "Questions")) {
            var view = copy(publicShape(question));
            view.set("options", publicShape(array(question, "Options")));
            view.set("targetFields", publicShape(array(question, "TargetFields")));
            questions.add(view);
        }
        var questionnaire = "awaiting_answer".equals(session.status())
                ? new Questionnaire(value(round, "ID"), field(round, "Sequence").asInt(), field(round, "Version").asInt(),
                questions) : null;
        return new RequirementsView(field(source, "StopReason").asString(null), session.version(), session.status(),
                publicBrief(field(source, "DraftBrief")), publicShape(array(source, "MissingRequiredFields")),
                publicShape(array(source, "Assumptions")), publicShape(array(source, "Conflicts")), questionnaire);
    }

    private AnalysisView analysis(UUID request) {
        return store.latestAnalysis(request).map(value -> new AnalysisView(value.version(), value.decision(),
                array(value.payload(), "FieldsToClarify"), field(value.payload(), "OutOfScopeReason").asString(null),
                field(value.payload(), "WarningMessage").asString(null))).orElse(null);
    }

    private static Action action(Request request, RequirementsView session) {
        if (!"awaiting_clarification".equals(request.status())) {
            return null;
        }
        String base = "/api/generations/" + request.id() + "/requirements/";
        return switch (session.status()) {
            case "awaiting_answer" -> new Action("submit_answers", base + "answers", session.version(),
                    session.currentQuestionnaire().roundId());
            case "ready_for_confirmation" -> new Action("confirm_brief", base + "confirm", session.version(), null);
            default -> null;
        };
    }

    public static String publicFailure(Job job) {
        return publicFailure(job.status(), job.lastErrorCode(), job.attemptCount(), job.maxAttempts());
    }

    private static String publicFailure(String status, String errorCode, int attempts, int maxAttempts) {
        if ("cancelled".equals(status)) {
            return "cancelled";
        }
        if (!Set.of("failed", "retry_scheduled").contains(status)) {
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
        if (!Set.of("failed", "partial").contains(request.status())) {
            return null;
        }
        return store.jobs(request).stream().filter(j -> j.isCurrent() && "failed".equals(j.status()))
                .map(GenerationQueryService::publicFailure).findFirst().orElse(null);
    }

    private static String failureMessage(Request request) {
        return Set.of("failed", "partial").contains(request.status()) ? "generation could not be completed" : null;
    }

    private static JsonNode publicBrief(JsonNode source) {
        var brief = copy(publicShape(source));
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
