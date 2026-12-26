package com.courseai.api.generation.service;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import com.courseai.api.generation.repository.CourseMaterialRepository;
import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.repository.GenerationRepository;

import java.time.Instant;
import java.util.Comparator;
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

    /** What became of a result: written, already written, sent for an attempt that is over, or refused. */
    public enum Outcome { applied, duplicate, stale, rejected }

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
        } else {
            dispatch.renew(job, resultTimeoutSeconds);
        }
        job = store.lockJob(job.id()).orElseThrow();
        if (request.status() == PipelineStatus.queued) {
            store.transition(request.id(), PipelineStatus.running, job.kind().name(), null);
        }
        if (job.kind().local()) {
            applyLocal(request, job);
            dispatch.completed(job);
            dispatch.markPublished(candidate, token);
            advanceCourse(request, job);
            return null;
        }
        return new Reservation(candidate, token, new Command(2, job.id(), job.requestId(), job.kind(),
                job.dispatchSeq(), job.lockedUntil(), input(request, job)), job.traceParent());
    }

    @Transactional
    public Outcome apply(WorkerResult result) {
        validate(result);
        var request = store.lock(result.requestId()).orElse(null);
        if (request == null) {
            return Outcome.stale;
        }
        var job = store.lockJob(result.jobId()).orElse(null);
        if (job == null || !job.requestId().equals(request.id()) || job.kind() != result.kind()) {
            throw new IllegalArgumentException("result has an unknown job or kind");
        }
        if (!matches(request, job, result.dispatchSeq()) || job.status() != JobStatus.running || !dispatch.receive(job)) {
            return dispatch.received(result.jobId(), result.dispatchSeq()) ? Outcome.duplicate : Outcome.stale;
        }
        if (result.status() == ResultStatus.failed) {
            fail(request, job, result.errorCode(), Boolean.TRUE.equals(result.retryable()));
            return Outcome.applied;
        }
        switch (job.kind()) {
            case brief_questionnaire, brief_finalize -> applyBrief(request, job.kind(), result.output());
            case architecture -> {
                for (var module : courses.createArchitecture(request, result.output())) {
                    enqueue(request, Kind.lesson_plan, module, job);
                }
            }
            case lesson_plan -> {
                for (var lesson : courses.createLessonPlan(job.targetId(), result.output())) {
                    enqueue(request, Kind.lesson_content, lesson, job);
                }
                courses.updateStatus(request.id(), CourseStatus.content_generating);
            }
            case lesson_content -> courses.saveLessonContent(job.targetId(), result.output());
            case module_quiz, course_quiz -> courses.saveQuiz(job.kind(), job.targetId(), result.output());
            default -> throw new IllegalArgumentException("non-compute job in worker result");
        }
        dispatch.completed(job);
        if (!job.kind().brief()) {
            advanceCourse(request, job);
        }
        return Outcome.applied;
    }

    /**
     * Ends the attempt of a result that {@link #apply} can never write, instead of waiting for the result timeout.
     * Another computation may succeed, so the job is retried within its attempts. Returns false when the result does
     * not identify a job, which leaves the message to the dead-letter queue.
     */
    @Transactional
    public boolean reject(WorkerResult result) {
        if (result == null || result.jobId() == null || result.requestId() == null) {
            return false;
        }
        var request = store.lock(result.requestId()).orElse(null);
        if (request == null) {
            return true;
        }
        var job = store.lockJob(result.jobId()).orElse(null);
        if (job == null || !job.requestId().equals(request.id()) || job.kind() != result.kind()) {
            return false;
        }
        if (matches(request, job, result.dispatchSeq()) && job.status() == JobStatus.running && dispatch.receive(job)) {
            fail(request, job, "invalid_result", true);
        }
        return true;
    }

    /** Fails a job that can be neither published nor expired, so that it stops being picked up. */
    @Transactional
    public void abandon(DispatchRepository.Candidate candidate) {
        var request = store.lock(candidate.request()).orElse(null);
        if (request == null) {
            return;
        }
        var job = store.lockJob(candidate.job()).orElse(null);
        if (!matches(request, job, candidate.sequence()) || !job.status().active()) {
            return;
        }
        if (job.status() != JobStatus.running) {
            // The schema only lets a job fail once it has started.
            dispatch.running(job, resultTimeoutSeconds);
        }
        fail(request, job, "invalid_command", false);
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

    private void applyBrief(Request request, Kind kind, JsonNode output) {
        var session = requirements.current(request.id());
        var state = kind == Kind.brief_questionnaire ? requirements.applyQuestionnaire(request, session, output)
                : requirements.applyFinal(request, session, output);
        if (state == RequirementsStatus.out_of_scope) {
            store.transition(request.id(), PipelineStatus.failed, kind.name(), "request is outside the course scope");
        } else {
            store.transition(request.id(), PipelineStatus.awaiting_clarification, "requirements", null);
        }
    }

    private void applyLocal(Request request, Job job) {
        if (job.kind() == Kind.module_content) {
            for (var lesson : courses.moduleLessons(job.targetId())) {
                enqueue(request, Kind.lesson_content, lesson, job);
            }
        }
    }

    /** Queues the quizzes whose lessons are written, then settles the course once no operation is active. */
    private void advanceCourse(Request request, Job cause) {
        var course = courses.course(request.id()).orElse(null);
        if (course == null) {
            return;
        }
        courses.modulesReadyForQuiz(course.id()).forEach(module -> enqueue(request, Kind.module_quiz, module, cause));
        if (courses.readyForCourseQuiz(course.id())) {
            enqueue(request, Kind.course_quiz, course.id(), cause);
        }
        var active = store.jobs(request).stream().filter(j -> j.isCurrent() && j.generationAttempt() == request.attempt()
                && j.status().active()).map(Job::kind).min(Comparator.naturalOrder());
        if (active.isPresent()) {
            // The step is the earliest one still running: parts of later steps may already be done.
            store.transition(request.id(), PipelineStatus.running, active.get().name(), null);
        } else if (course.complete()) {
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
        } else if (job.kind().brief() || job.kind() == Kind.architecture) {
            // A job is abandoned precisely when its session cannot be read.
            var session = store.session(request.id());
            if (job.kind().brief() && session != null) {
                requirements.fail(session);
            }
            store.transition(request.id(), PipelineStatus.failed, job.kind().name(), "generation operation failed");
        } else {
            advanceCourse(request, job);
        }
    }

    private JsonNode input(Request request, Job job) {
        return switch (job.kind()) {
            case brief_questionnaire, brief_finalize -> requirements.input(request, job.kind());
            case architecture -> NODES.objectNode().put("requestId", request.id().toString())
                    .set("brief", request.confirmedBrief());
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
