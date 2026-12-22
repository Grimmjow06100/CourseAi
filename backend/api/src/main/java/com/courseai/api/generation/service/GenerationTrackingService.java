package com.courseai.api.generation.service;

import com.courseai.api.generation.repository.GenerationRepository;
import com.courseai.api.generation.repository.GenerationTrackingRepository;

import java.time.Instant;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ObjectNode;

import static com.courseai.api.generation.model.GenerationJson.*;

@Service
@Transactional(readOnly = true)
public class GenerationTrackingService {

    private static final Set<String> ACTIVE = Set.of("queued", "running", "retry_scheduled");
    private static final List<String> PHASES = List.of("analysis", "architecture", "lesson_plan", "lesson_content", "finalize_course");
    private static final List<String> PRIORITY = List.of("pending", "completed", "cancelled", "failed", "queued", "retry_scheduled", "running");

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
        String pipeline = result.path("pipelineStatus").asString();
        int active = 0;
        int failed = 0;
        int completed = 0;
        var stages = new HashMap<String, String>();
        for (var item : result.withArray("operations")) {
            var operation = (ObjectNode) item;
            String state = operation.path("status").asString();
            String kind = operation.path("kind").asString();
            active += ACTIVE.contains(state) ? 1 : 0;
            boolean terminalFailure = Set.of("failed", "cancelled").contains(state);
            failed += terminalFailure ? 1 : 0;
            completed += "completed".equals(state) ? 1 : 0;
            boolean retryable = terminalFailure && !outOfScope && !Set.of("completed", "awaiting_clarification").contains(pipeline)
                    && !"operator_action_required".equals(operation.path("failureCode").asString());
            if ("lesson_content".equals(kind)) {
                retryable &= allPlans && !availability.getOrDefault(operation.path("targetId").asString(), false);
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

    private static String reconciliation(boolean complete, String pipeline, int active) {
        if (complete && !"completed".equals(pipeline)) {
            return "pending";
        }
        return !complete && active == 0 && Set.of("queued", "running").contains(pipeline) ? "attention_required" : "none";
    }

    private static String phase(ObjectNode result, String kind, Map<String, String> states, boolean allPlans,
                                boolean complete, String pipeline) {
        String fallback = states.getOrDefault(kind, "pending");
        return switch (kind) {
            case "analysis" -> "awaiting_clarification".equals(pipeline) ? pipeline
                    : !result.path("courseId").isNull() ? "completed" : fallback;
            case "architecture" -> result.path("modules").isEmpty() ? fallback : "completed";
            case "lesson_plan" -> allPlans ? "completed" : fallback;
            case "lesson_content" -> !allPlans ? "blocked" : complete ? "completed" : fallback;
            case "finalize_course" -> "completed".equals(pipeline) ? "completed" : fallback;
            default -> fallback;
        };
    }
}
