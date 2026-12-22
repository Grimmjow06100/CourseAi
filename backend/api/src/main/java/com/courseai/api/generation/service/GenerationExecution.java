package com.courseai.api.generation.service;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import com.courseai.api.generation.repository.CourseMaterialRepository;
import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.repository.GenerationRepository;

import java.time.Instant;
import java.util.UUID;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.JsonNode;

import static com.courseai.api.generation.model.GenerationJson.*;
import static com.courseai.api.generation.model.GenerationModels.*;

@Service
public class GenerationExecution {

    public record Reservation(DispatchRepository.Candidate candidate, UUID token, Command command, String traceParent) {}

    private final GenerationRepository store;
    private final DispatchRepository dispatch;
    private final CourseMaterialRepository courses;
    private final RequirementsWorkflow requirements;
    private final double resultTimeoutSeconds;

    GenerationExecution(GenerationRepository store, DispatchRepository dispatch, CourseMaterialRepository courses,
                        RequirementsWorkflow requirements,
                        @Value("${app.generation.messaging.result-timeout-seconds:1920}") double resultTimeoutSeconds) {
        this.store = store;
        this.dispatch = dispatch;
        this.courses = courses;
        this.requirements = requirements;
        if (resultTimeoutSeconds < 60 || resultTimeoutSeconds > 43200) {
            throw new IllegalArgumentException("SQS result timeout must be between 60 and 43200 seconds");
        }
        this.resultTimeoutSeconds = resultTimeoutSeconds;
    }

    @Transactional
    public Reservation reserve(DispatchRepository.Candidate candidate) {
        var request = store.lock(candidate.request()).orElse(null);
        if (request == null) {
            return null;
        }
        var job = store.lockJob(candidate.job()).orElse(null);
        if (!matches(request, job, candidate.sequence()) || !job.status().active()) {
            return null;
        }
        var token = UUID.randomUUID();
        if (!dispatch.reserve(candidate, token)) {
            return null;
        }
        if (job.status() != JobStatus.running) {
            if (job.attemptCount() >= job.maxAttempts()) {
                dispatch.markPublished(candidate, token);
                return null;
            }
            dispatch.running(job, resultTimeoutSeconds);
        }
        if (request.status() == PipelineStatus.queued) {
            store.transition(request.id(), PipelineStatus.running, job.kind().name(), null);
        }
        if (job.kind() == Kind.module_content || job.kind() == Kind.finalize_course) {
            applyLocal(request, job);
            dispatch.completed(job);
            dispatch.markPublished(candidate, token);
            advanceCourse(request);
            return null;
        }
        return new Reservation(candidate, token, new Command(2, job.id(), job.requestId(), job.kind(),
                job.dispatchSeq(), input(request, job)), job.traceParent());
    }

    @Transactional
    public void apply(WorkerResult result) {
        validate(result);
        var request = store.lock(result.requestId()).orElse(null);
        if (request == null) {
            return;
        }
        var job = store.lockJob(result.jobId()).orElse(null);
        if (job == null || !job.requestId().equals(request.id()) || job.kind() != result.kind()) {
            throw new IllegalArgumentException("result has an unknown job or kind");
        }
        if (!matches(request, job, result.dispatchSeq()) || job.status() != JobStatus.running || !dispatch.receive(job)) {
            return;
        }
        if (result.status() == ResultStatus.failed) {
            fail(request, job, result.errorCode(), Boolean.TRUE.equals(result.retryable()));
            return;
        }
        switch (job.kind()) {
            case analysis -> applyAnalysis(request, result.output());
            case architecture -> {
                for (var module : courses.createArchitecture(request, result.output())) {
                    enqueue(request, Kind.lesson_plan, module, job);
                }
                store.transition(request.id(), PipelineStatus.running, "lesson_plan", null);
            }
            case lesson_plan -> {
                for (var lesson : courses.createLessonPlan(job.targetId(), result.output())) {
                    enqueue(request, Kind.lesson_content, lesson, job);
                }
                courses.updateStatus(request.id(), CourseStatus.content_generating);
                store.transition(request.id(), PipelineStatus.running, "lesson_content", null);
            }
            case lesson_content -> courses.saveLessonContent(job.targetId(), result.output());
            default -> throw new IllegalArgumentException("non-compute job in worker result");
        }
        dispatch.completed(job);
        if (job.kind() != Kind.analysis) {
            advanceCourse(request);
        }
    }

    @Transactional
    public void expire(DispatchRepository.Candidate candidate) {
        var request = store.lock(candidate.request()).orElse(null);
        if (request == null) {
            return;
        }
        var job = store.lockJob(candidate.job()).orElse(null);
        if (matches(request, job, candidate.sequence()) && job.status() == JobStatus.running
                && job.lockedUntil() != null && job.lockedUntil().isBefore(Instant.now())) {
            fail(request, job, "worker_result_timeout", true);
        }
    }

    private void applyAnalysis(Request request, JsonNode output) {
        var state = requirements.apply(request, requirements.current(request.id()), output);
        switch (state) {
            case out_of_scope -> store.transition(request.id(), PipelineStatus.failed, "analysis", "request is outside the course scope");
            case exhausted -> store.transition(request.id(), PipelineStatus.failed, "analysis", "requirements collection exhausted");
            default -> store.transition(request.id(), PipelineStatus.awaiting_clarification, "requirements", null);
        }
    }

    private void applyLocal(Request request, Job job) {
        if (job.kind() == Kind.module_content) {
            for (var lesson : courses.moduleLessons(job.targetId())) {
                enqueue(request, Kind.lesson_content, lesson, job);
            }
        }
    }

    private void advanceCourse(Request request) {
        var course = courses.course(request.id()).orElse(null);
        if (course == null) {
            return;
        }
        var jobs = store.jobs(request).stream().filter(j -> j.isCurrent() && j.generationAttempt() == request.attempt()).toList();
        if (jobs.stream().anyMatch(j -> j.status().active())) {
            return;
        }
        if (course.complete()) {
            courses.updateStatus(request.id(), CourseStatus.completed);
            store.transition(request.id(), PipelineStatus.completed, "completed", null);
        } else {
            courses.updateStatus(request.id(), CourseStatus.partial);
            store.transition(request.id(), PipelineStatus.partial, "content", "some course operations failed");
        }
    }

    private void fail(Request request, Job job, String suppliedCode, boolean retryable) {
        String code = suppliedCode != null && suppliedCode.matches("[a-zA-Z0-9_]{1,64}") ? suppliedCode : "worker_failed";
        boolean retry = retryable && job.attemptCount() < job.maxAttempts();
        int delay = retry ? 5 * job.attemptCount() : 0;
        dispatch.fail(job, code, retry, delay);
        if (retry) {
            store.lockJob(job.id()).ifPresent(updated -> store.outbox(updated, delay));
        } else if (job.kind() == Kind.analysis || job.kind() == Kind.architecture) {
            if (job.kind() == Kind.analysis) {
                requirements.fail(requirements.current(request.id()));
            }
            store.transition(request.id(), PipelineStatus.failed, job.kind().name(), "generation operation failed");
        } else {
            advanceCourse(request);
        }
    }

    private JsonNode input(Request request, Job job) {
        var input = NODES.objectNode();
        return switch (job.kind()) {
            case analysis -> {
                input.put("initialUserPrompt", request.prompt());
                input.set("session", requirements.current(request.id()).payload());
                store.latestAnalysis(request.id()).ifPresent(analysis -> input.set("previousAnalysis", analysis.payload()));
                yield input;
            }
            case architecture -> {
                input.put("requestId", request.id().toString());
                input.set("brief", request.confirmedBrief());
                yield input;
            }
            default -> courses.input(request, job);
        };
    }

    private void enqueue(Request request, Kind kind, UUID target, Job parent) {
        if (store.current(request, kind, target).isEmpty()) {
            store.enqueue(request, kind, target, parent, null, kind.name() + ":" + request.id()
                    + ":" + request.attempt() + ":" + target);
        }
    }

    private static boolean matches(Request request, Job job, long sequence) {
        return job != null && request.id().equals(job.requestId()) && job.isCurrent()
                && request.attempt() == job.generationAttempt() && sequence == job.dispatchSeq();
    }

    private static void validate(WorkerResult result) {
        if (result == null || result.version() != 2 || result.jobId() == null || result.requestId() == null
                || result.kind() == null || result.dispatchSeq() < 1 || result.status() == null
                || (result.status() == ResultStatus.success && (result.output() == null || !result.output().isObject()))) {
            throw new IllegalArgumentException("invalid generation result envelope");
        }
    }
}
