package com.courseai.api.generation.service;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.repository.CourseMaterialRepository;
import com.courseai.api.generation.repository.GenerationRepository;

import java.util.ArrayList;
import java.util.HashSet;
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
            key = "analysis:owner:" + owner + ":client:" + key;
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
        var job = store.enqueue(request, Kind.analysis, null, null, null,
                key.isEmpty() ? "analysis:" + request.id() + ":v1" : key);
        return Started.of(request, job);
    }

    @Transactional(noRollbackFor = RequirementsWorkflow.Expired.class)
    public Started submit(String owner, UUID id, Answers input) {
        var request = store.owned(owner, id, true);
        if (request.status() != PipelineStatus.awaiting_clarification) {
            throw ApiException.conflict("generation_not_awaiting_requirements", "generation is not awaiting questionnaire answers");
        }
        checkCapacity();
        requirements.submit(requirements.current(id), input);
        var previous = store.current(request, Kind.analysis, null).orElse(null);
        if (previous != null) {
            store.supersede(previous);
        }
        request = store.transition(id, PipelineStatus.queued, "analysis", null);
        return Started.of(request, queue(request, Kind.analysis, null, previous));
    }

    @Transactional(noRollbackFor = RequirementsWorkflow.Expired.class)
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
        checkCapacity();
        var confirmed = requirements.confirm(session, input.requirementsVersion());
        var confirmedRequest = store.confirm(id, confirmed);
        return Started.of(confirmedRequest, queue(confirmedRequest, Kind.architecture, null, null));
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
        if (session.status() == RequirementsStatus.out_of_scope || !request.status().stopped()) {
            throw ApiException.conflict("generation_retry_not_allowed", "generation is not eligible for retry");
        }
        checkCapacity();
        var course = courses.course(id).orElse(null);
        if (course == null) {
            var kind = request.confirmedBrief() == null ? Kind.analysis : Kind.architecture;
            if (kind == Kind.analysis) {
                requirements.reopen(session);
            }
            var restarted = store.restart(request, kind.name());
            return Started.of(restarted, queue(restarted, kind, null, null));
        }
        var plans = courses.missingPlans(course.id());
        var contents = courses.missingContents(course.id());
        Kind first = !plans.isEmpty() ? Kind.lesson_plan : !contents.isEmpty() ? Kind.lesson_content : Kind.finalize_course;
        var restarted = store.restart(request, first.name());
        var jobs = new ArrayList<Job>();
        plans.forEach(module -> jobs.add(queue(restarted, Kind.lesson_plan, module, null)));
        contents.forEach(lesson -> jobs.add(queue(restarted, Kind.lesson_content, lesson, null)));
        if (jobs.isEmpty()) {
            jobs.add(queue(restarted, Kind.finalize_course, course.id(), null));
        }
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
                || requirements.current(id).status() == RequirementsStatus.out_of_scope) {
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
        if (previous.kind() == Kind.analysis) {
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
