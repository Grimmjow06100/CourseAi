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

    private static final List<String> PHASES = List.of("analysis", "architecture", "lesson_plan", "lesson_content", "finalize_course");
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
        var availability = new HashMap<String, Boolean>();
        for (var module : modules) {
            var lessons = module.path("lessons");
            if (!lessons.isEmpty()) {
                plans++;
            }
            lessons.forEach(lesson -> availability.put(lesson.path("id").asString(), lesson.path("hasContent").asBoolean()));
        }
        int available = (int) availability.values().stream().filter(Boolean::booleanValue).count();
        boolean allPlans = !modules.isEmpty() && plans == modules.size();
        boolean contentComplete = result.path("contentComplete").asBoolean();
        boolean outOfScope = result.path("isOutOfScope").asBoolean();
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
            boolean retryable = terminalFailure && !outOfScope && pipeline != PipelineStatus.completed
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
            phases.addObject().put("kind", kind).put("status", phase(result, kind, stages, allPlans, contentComplete, pipeline));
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

    private static String phase(ObjectNode result, String kind, Map<String, JobStatus> states, boolean allPlans,
                                boolean complete, PipelineStatus pipeline) {
        String fallback = states.containsKey(kind) ? states.get(kind).name() : "pending";
        return switch (kind) {
            case "analysis" -> pipeline == PipelineStatus.awaiting_clarification ? pipeline.name()
                    : !result.path("courseId").isNull() ? "completed" : fallback;
            case "architecture" -> result.path("modules").isEmpty() ? fallback : "completed";
            case "lesson_plan" -> allPlans ? "completed" : fallback;
            case "lesson_content" -> complete ? "completed" : lessonContent(states.get(kind), allPlans);
            case "finalize_course" -> pipeline == PipelineStatus.completed ? "completed" : fallback;
            default -> fallback;
        };
    }

    /** Lessons are written as soon as their module is planned; the phase is blocked when only plans can add work. */
    private static String lessonContent(JobStatus state, boolean allPlans) {
        if (!allPlans && (state == null || state == JobStatus.completed)) {
            return "blocked";
        }
        return state == null ? "pending" : state.name();
    }
}
