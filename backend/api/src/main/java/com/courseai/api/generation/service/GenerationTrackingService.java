package com.courseai.api.generation.service;

import com.courseai.api.generation.repository.GenerationRepository;
import com.courseai.api.generation.repository.GenerationTrackingRepository;

import java.time.Instant;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ObjectNode;

import static com.courseai.api.generation.model.GenerationModels.*;

@Service
@Transactional(readOnly = true)
public class GenerationTrackingService {

    private static final List<String> PHASES = List.of("brief_questionnaire", "brief_finalize", "architecture",
            "lesson_plan", "lesson_content", "module_quiz", "course_quiz", "finalize_course");
    /** The last status wins when the jobs of a phase differ. It must list every status. */
    static final List<JobStatus> PRIORITY = List.of(JobStatus.completed, JobStatus.cancelled, JobStatus.failed,
            JobStatus.queued, JobStatus.retry_scheduled, JobStatus.running);

    public record Event(String id, int generationAttempt, UUID jobId, String kind, String status, UUID targetId,
                 Integer operationVersion, Integer attemptCount, Instant occurredAt) {}
    public record EventPage(List<Event> items, String nextCursor) {}

    private final GenerationTrackingRepository tracking;
    private final GenerationRepository store;

    GenerationTrackingService(GenerationTrackingRepository tracking, GenerationRepository store) {
        this.tracking = tracking;
        this.store = store;
    }

    public JsonNode snapshot(String owner, UUID id) {
        var result = tracking.snapshot(owner, id);
        var modules = result.withArray("modules");
        int plans = 0;
        int moduleQuizzes = 0;
        var availability = new HashMap<String, Boolean>();
        for (var module : modules) {
            var lessons = module.path("lessons");
            if (!lessons.isEmpty()) {
                plans++;
            }
            moduleQuizzes += module.path("hasQuiz").asBoolean() ? 1 : 0;
            lessons.forEach(lesson -> availability.put(lesson.path("id").asString(), lesson.path("hasContent").asBoolean()));
        }
        int available = (int) availability.values().stream().filter(Boolean::booleanValue).count();
        boolean allPlans = !modules.isEmpty() && plans == modules.size();
        var ready = new Ready(allPlans, allPlans && available == availability.size(),
                !modules.isEmpty() && moduleQuizzes == modules.size(), result.path("hasCourseQuiz").asBoolean());
        boolean contentComplete = result.path("contentComplete").asBoolean();
        boolean closed = result.path("isOutOfScope").asBoolean()
                || RequirementsStatus.cancelled.name().equals(result.path("requirementsStatus").asString());
        var pipeline = PipelineStatus.valueOf(result.path("pipelineStatus").asString());
        int active = 0;
        int failed = 0;
        int completed = 0;
        var stages = new HashMap<String, JobStatus>();
        for (var item : result.withArray("operations")) {
            var operation = (ObjectNode) item;
            var state = JobStatus.valueOf(operation.path("status").asString());
            String kind = operation.path("kind").asString();
            active += state.active() ? 1 : 0;
            boolean terminalFailure = state == JobStatus.failed || state == JobStatus.cancelled;
            failed += terminalFailure ? 1 : 0;
            completed += state == JobStatus.completed ? 1 : 0;
            boolean retryable = terminalFailure && !closed && pipeline != PipelineStatus.completed
                    && pipeline != PipelineStatus.awaiting_clarification
                    && !"operator_action_required".equals(operation.path("failureCode").asString());
            if ("lesson_content".equals(kind)) {
                retryable &= !availability.getOrDefault(operation.path("targetId").asString(), false);
            }
            operation.put("retryable", retryable);
            stages.merge(kind, state, (left, right) -> PRIORITY.indexOf(left) >= PRIORITY.indexOf(right) ? left : right);
        }
        var counts = result.putObject("counts").put("modules", modules.size()).put("plansReady", plans)
                .put("lessonsAvailable", available).put("jobsActive", active).put("jobsFailed", failed)
                .put("jobsCompleted", completed);
        if (allPlans) {
            counts.put("lessonsExpected", availability.size());
        } else {
            counts.putNull("lessonsExpected");
        }
        result.put("contentAvailability", contentComplete ? "complete" : available > 0 ? "partial" : "none");
        result.put("hasActiveWork", active > 0);
        result.put("reconciliation", reconciliation(contentComplete, pipeline, active));
        var phases = result.putArray("phases");
        for (var kind : PHASES) {
            phases.addObject().put("kind", kind).put("status", phase(result, kind, stages, ready, pipeline));
        }
        return result;
    }

    public EventPage events(String owner, UUID id, long cursor, int limit) {
        if (cursor < 0 || limit < 1 || limit > 100) {
            throw ApiException.badRequest("invalid event cursor or limit");
        }
        store.owned(owner, id, false);
        var rows = tracking.events(owner, id, cursor, limit + 1);
        var items = rows.subList(0, Math.min(rows.size(), limit));
        return new EventPage(items, rows.size() > limit ? items.getLast().id() : null);
    }

    private static String reconciliation(boolean complete, PipelineStatus pipeline, int active) {
        if (complete && pipeline != PipelineStatus.completed) {
            return "pending";
        }
        return !complete && active == 0 && (pipeline == PipelineStatus.queued || pipeline == PipelineStatus.running)
                ? "attention_required" : "none";
    }

    /** The parts of the course that are already stored. */
    private record Ready(boolean plans, boolean lessons, boolean moduleQuizzes, boolean courseQuiz) {}

    private static String phase(ObjectNode result, String kind, Map<String, JobStatus> states, Ready ready,
                                PipelineStatus pipeline) {
        var state = states.get(kind);
        String fallback = state == null ? "pending" : state.name();
        return switch (kind) {
            case "brief_questionnaire", "brief_finalize" -> brief(result, kind, state, pipeline);
            case "architecture" -> result.path("modules").isEmpty() ? fallback : "completed";
            case "lesson_plan" -> ready.plans() ? "completed" : fallback;
            case "lesson_content" -> ready.lessons() ? "completed" : dependent(state, ready.plans());
            case "module_quiz" -> ready.moduleQuizzes() ? "completed" : dependent(state, ready.lessons());
            case "course_quiz" -> ready.courseQuiz() ? "completed" : dependent(state, ready.moduleQuizzes());
            case "finalize_course" -> pipeline == PipelineStatus.completed ? "completed" : fallback;
            default -> fallback;
        };
    }

    /** The first phase waits for the answers, the second for the confirmation, which may need no second computation. */
    private static String brief(ObjectNode result, String kind, JobStatus state, PipelineStatus pipeline) {
        boolean first = "brief_questionnaire".equals(kind);
        if (!result.path("courseId").isNull()) {
            return "completed";
        }
        if (pipeline == PipelineStatus.awaiting_clarification) {
            boolean answering = RequirementsStatus.awaiting_answer.name().equals(result.path("requirementsStatus").asString());
            if (first == answering) {
                return pipeline.name();
            }
        }
        return state == null ? "pending" : state.name();
    }

    /** Work starts as soon as one module allows it; the phase is blocked when only the previous phase can add work. */
    private static String dependent(JobStatus state, boolean previousDone) {
        if (!previousDone && (state == null || state == JobStatus.completed)) {
            return "blocked";
        }
        return state == null ? "pending" : state.name();
    }
}
