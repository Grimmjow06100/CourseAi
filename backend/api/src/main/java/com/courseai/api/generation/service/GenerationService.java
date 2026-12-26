package com.courseai.api.generation.service;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.repository.CourseMaterialRepository;
import com.courseai.api.generation.repository.GenerationRepository;

import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.UUID;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import com.courseai.api.common.http.ApiException;
import jakarta.validation.Valid;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.Size;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.generation.model.GenerationModels.*;

@Service
@Transactional
public class GenerationService {

    public record Operation(@NotNull UUID jobId, @Positive int operationVersion) {}
    public record RetryOperations(@NotEmpty @Size(max = 500) List<@NotNull @Valid Operation> operations) {}
    public record OperationVersion(@Positive int operationVersion) {}
    public record Replacement(UUID previousJobId, UUID jobId, int operationVersion) {}
    public record RetryOutcome(UUID requestId, List<Replacement> replacements, String revision, int generationAttempt) {}

    private final GenerationRepository store;
    private final CourseMaterialRepository courses;
    private final RequirementsWorkflow requirements;
    private final GenerationProperties.Admission limits;
    private final JsonMapper json;

    GenerationService(GenerationRepository store, CourseMaterialRepository courses, RequirementsWorkflow requirements,
                      GenerationProperties settings, JsonMapper json) {
        this.store = store;
        this.courses = courses;
        this.requirements = requirements;
        this.limits = settings.admission();
        this.json = json;
    }

    public Started start(String owner, Start input, String idempotencyKey) {
        String prompt = input.prompt().strip();
        String key = key(idempotencyKey);
        store.lockAdmission(owner);
        if (!key.isEmpty()) {
            key = Kind.brief_questionnaire + ":owner:" + owner + ":client:" + key;
            var existing = store.byKey(owner, key).orElse(null);
            if (existing != null) {
                var request = store.owned(owner, existing.requestId(), false);
                if (!request.prompt().equals(prompt)) {
                    throw ApiException.conflict("idempotency_conflict", "idempotency key is already used by another generation");
                }
                return Started.of(request, existing);
            }
        }
        checkAdmission(owner);
        checkCapacity();
        var request = store.create(UUID.randomUUID(), owner, prompt);
        requirements.initialize(request);
        var job = store.enqueue(request, Kind.brief_questionnaire, null, null, null,
                key.isEmpty() ? firstKey(Kind.brief_questionnaire, request) : key);
        return Started.of(request, job);
    }

    public Started submit(String owner, UUID id, Answers input) {
        var request = store.owned(owner, id, true);
        var session = requirements.current(id);
        var current = store.current(request, Kind.brief_finalize, null).orElse(null);
        if (current != null && requirements.alreadySubmitted(session, input)) {
            return Started.of(request, current);
        }
        if (request.status() != PipelineStatus.awaiting_clarification) {
            throw ApiException.conflict("generation_not_awaiting_requirements", "generation is not awaiting questionnaire answers");
        }
        checkCapacity();
        requirements.submit(session, input);
        request = store.transition(id, PipelineStatus.queued, Kind.brief_finalize.name(), null);
        return Started.of(request, store.enqueue(request, Kind.brief_finalize, null, null, null,
                firstKey(Kind.brief_finalize, request)));
    }

    public Started confirm(String owner, UUID id, Confirmation input) {
        var request = store.owned(owner, id, true);
        var session = requirements.current(id);
        if (request.confirmedBrief() != null) {
            if (session.version() - 1 != input.requirementsVersion()) {
                throw ApiException.conflict("requirements_version_conflict", "requirements version has changed");
            }
            return store.current(request, Kind.architecture, null).map(job -> Started.of(request, job))
                    .orElseThrow(() -> ApiException.conflict("generation_analysis_required", "architecture job is unavailable"));
        }
        if (session.status().closed()) {
            throw ApiException.conflict("requirements_confirmation_required", "requirements collection is closed");
        }
        checkCapacity();
        var confirmed = requirements.confirm(session, input);
        var confirmedRequest = store.confirm(id, confirmed);
        return Started.of(confirmedRequest, queue(confirmedRequest, Kind.architecture, null, null));
    }

    /** Abandons a request before its confirmation, which frees its place among the active generations. */
    public void cancel(String owner, UUID id) {
        var request = store.owned(owner, id, true);
        var session = requirements.current(id);
        if (session.status() == RequirementsStatus.cancelled) {
            return;
        }
        if (request.confirmedBrief() != null || request.status().stopped()) {
            throw ApiException.conflict("generation_cancel_not_allowed", "generation can no longer be cancelled");
        }
        for (var kind : List.of(Kind.brief_questionnaire, Kind.brief_finalize)) {
            store.current(request, kind, null).filter(job -> job.status().active()).ifPresent(store::supersede);
        }
        requirements.cancel(session);
        store.transition(id, PipelineStatus.failed, "cancelled", "cancelled by the user");
    }

    public Started architecture(String owner, UUID id, boolean retry) {
        var request = store.owned(owner, id, true);
        requireBrief(request);
        var current = store.current(request, Kind.architecture, null).orElse(null);
        if (retry && current != null && current.status() == JobStatus.failed && courses.course(id).isEmpty()) {
            checkCapacity();
            store.supersede(current);
            request = store.transition(id, PipelineStatus.queued, "architecture", null);
            return Started.of(request, queue(request, Kind.architecture, null, current));
        }
        if (retry || request.status() == PipelineStatus.failed) {
            throw ApiException.conflict("generation_structure_retry_not_allowed", "course structure cannot be retried");
        }
        if (current != null) {
            return Started.of(request, current);
        }
        checkCapacity();
        return Started.of(request, queue(request, Kind.architecture, null, null));
    }

    public Started targeted(String owner, Kind kind, UUID target) {
        var request = store.owned(owner, courses.requestFor(owner, kind, target), true);
        requireBrief(request);
        var current = store.current(request, kind, target).orElse(null);
        if (current != null) {
            return Started.of(request, current);
        }
        if (kind == Kind.module_content && courses.moduleLessons(target).isEmpty()) {
            throw ApiException.conflict("generation_not_completed", "module lessons are not available");
        }
        checkCapacity();
        request = store.transition(request.id(), PipelineStatus.running, kind.name(), null);
        return Started.of(request, queue(request, kind, target, null));
    }

    public Started retry(String owner, UUID id) {
        var request = store.owned(owner, id, true);
        var session = requirements.current(id);
        if (session.status().closed() || !request.status().stopped()) {
            throw ApiException.conflict("generation_retry_not_allowed", "generation is not eligible for retry");
        }
        checkCapacity();
        var course = courses.course(id).orElse(null);
        if (course == null) {
            var kind = request.confirmedBrief() == null ? requirements.reopen(session) : Kind.architecture;
            var restarted = store.restart(request, kind.name());
            return Started.of(restarted, queue(restarted, kind, null, null));
        }
        // The quizzes that wait for these lessons are queued once the lessons are written.
        var missing = new LinkedHashMap<Kind, List<UUID>>();
        missing.put(Kind.lesson_plan, courses.missingPlans(course.id()));
        missing.put(Kind.lesson_content, courses.missingContents(course.id()));
        missing.put(Kind.module_quiz, courses.modulesReadyForQuiz(course.id()));
        missing.put(Kind.course_quiz, courses.readyForCourseQuiz(course.id()) ? List.of(course.id()) : List.of());
        missing.values().removeIf(List::isEmpty);
        if (missing.isEmpty()) {
            missing.put(Kind.finalize_course, List.of(course.id()));
        }
        var first = missing.keySet().iterator().next();
        var restarted = store.restart(request, first.name());
        var jobs = new ArrayList<Job>();
        missing.forEach((kind, targets) -> targets.forEach(target -> jobs.add(queue(restarted, kind, target, null))));
        courses.updateStatus(id, first == Kind.lesson_plan ? CourseStatus.lessons_generating : CourseStatus.content_generating);
        return Started.of(restarted, jobs.getFirst());
    }

    public RetryOutcome retryOperations(String owner, UUID id, List<Operation> operations, String idempotencyKey) {
        var request = store.owned(owner, id, true);
        var key = key(idempotencyKey);
        var payload = json.valueToTree(operations);
        var cached = key.isEmpty() ? null : store.retryCommand(id, key);
        if (cached != null) {
            if (!cached.payload().equals(payload)) {
                throw ApiException.conflict("idempotency_conflict", "idempotency key is already used by another retry");
            }
            return json.treeToValue(cached.result(), RetryOutcome.class);
        }
        if (request.status() == PipelineStatus.completed || request.status() == PipelineStatus.awaiting_clarification
                || requirements.current(id).status().closed()) {
            throw ApiException.conflict("generation_operation_conflict", "generation operation is no longer retryable");
        }
        var unique = new HashSet<UUID>();
        var candidates = new ArrayList<Job>();
        for (var operation : operations) {
            if (!unique.add(operation.jobId())) {
                throw ApiException.badRequest("duplicate generation operation");
            }
            var job = store.ownedJob(owner, operation.jobId());
            if (!job.requestId().equals(id)) {
                throw ApiException.notFound("generation job");
            }
            if (!job.isCurrent() || job.generationAttempt() != request.attempt()
                    || job.operationVersion() != operation.operationVersion()
                    || job.status() != JobStatus.failed && job.status() != JobStatus.cancelled
                    || "operator_action_required".equals(GenerationQueryService.publicFailure(job))) {
                throw ApiException.conflict("generation_operation_conflict", "generation operation is no longer retryable");
            }
            candidates.add(job);
        }
        checkCapacity();
        var replacements = new ArrayList<Replacement>();
        for (var candidate : candidates) {
            var next = replace(request, candidate);
            replacements.add(new Replacement(candidate.id(), next.id(), next.operationVersion()));
        }
        var updated = store.owned(owner, id, false);
        var result = new RetryOutcome(id, replacements, Long.toString(updated.revision()), updated.attempt());
        if (!key.isEmpty()) {
            store.saveRetryCommand(id, key, payload, json.valueToTree(result));
        }
        return result;
    }

    public void delete(String owner, UUID id) {
        store.owned(owner, id, true);
        store.delete(id);
    }

    private Job replace(Request request, Job previous) {
        if (previous.kind().brief()) {
            requirements.reopen(requirements.current(request.id()));
        }
        store.supersede(previous);
        store.transition(request.id(), PipelineStatus.queued, previous.kind().name(), null);
        return queue(request, previous.kind(), previous.targetId(), previous);
    }

    private Job queue(Request request, Kind kind, UUID target, Job previous) {
        return store.enqueue(request, kind, target, null, previous,
                kind.name() + ":" + request.id() + ":" + UUID.randomUUID());
    }

    private static String firstKey(Kind kind, Request request) {
        return kind + ":" + request.id() + ":v1";
    }

    private void requireBrief(Request request) {
        var session = requirements.current(request.id());
        if (session.status() == RequirementsStatus.out_of_scope) {
            throw new ApiException(HttpStatus.UNPROCESSABLE_CONTENT, "generation_out_of_scope", "request is outside the course scope");
        }
        if (request.confirmedBrief() == null) {
            throw ApiException.conflict("requirements_confirmation_required", "confirm the requirements before generating the course");
        }
    }

    private void checkAdmission(String owner) {
        if (store.active(owner) >= limits.maxActivePerUser()) {
            throw new ApiException(HttpStatus.TOO_MANY_REQUESTS, "active_generation_limit_exceeded", "too many active generations");
        }
        if (store.daily(owner) >= limits.maxDailyPerUser()) {
            throw new ApiException(HttpStatus.TOO_MANY_REQUESTS, "daily_generation_limit_exceeded", "daily generation limit exceeded");
        }
    }

    private void checkCapacity() {
        store.lockAdmission("course-ai:queue-capacity");
        if (store.pending() >= limits.maxPendingJobs()) {
            throw new ApiException(HttpStatus.SERVICE_UNAVAILABLE, "generation_queue_saturated",
                    "generation capacity is temporarily exhausted");
        }
    }

    private static String key(String value) {
        String key = value == null ? "" : value.strip();
        if (key.codePointCount(0, key.length()) > 200) {
            throw ApiException.badRequest("idempotency key exceeds 200 characters");
        }
        return key;
    }
}
