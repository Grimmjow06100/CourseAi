package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/application/jobqueue"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

func (s *CourseGeneratorService) enqueueLessonPlanJobs(ctx context.Context, parentJob domain.GenerationJob, course domain.Course) error {
	if len(course.Modules) == 0 {
		return ErrMissingGeneratedModules
	}
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		request, err := repositories.GenerationRequests().FindGenerationRequestByID(ctx, parentJob.RequestID)
		if err != nil {
			return err
		}
		for _, module := range course.Modules {
			if len(module.Lessons) > 0 {
				continue
			}
			targetID := module.ID
			parentID := parentJob.ID
			job, err := domain.NewGenerationJobAt(domain.NewGenerationJobParams{
				GenerationAttempt: request.GenerationAttempt,
				RequestID:         parentJob.RequestID,
				ParentJobID:       &parentID,
				Kind:              domain.GenerationJobKindLessonPlan,
				TargetID:          &targetID,
				IdempotencyKey:    fmt.Sprintf("lesson_plan:%s:v%d:%s", request.ID, jobqueue.RequirementsVersion(request), module.ID),
				Payload:           json.RawMessage(`{}`),
				AvailableAt:       s.now(),
			}, s.now())
			if err != nil {
				return err
			}
			if _, err := jobqueue.Enqueue(ctx, repositories.GenerationJobs(), job, s.config.MaxPendingJobs, s.now); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *CourseGeneratorService) enqueueLessonContentJobs(ctx context.Context, requestID uuid.UUID, lessons []domain.Lesson) error {
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		request, err := repositories.GenerationRequests().FindGenerationRequestByID(ctx, requestID)
		if err != nil {
			return err
		}
		jobs, err := repositories.GenerationJobs().ListByRequestID(ctx, requestID)
		if err != nil {
			return err
		}
		planParents := make(map[uuid.UUID]uuid.UUID)
		for _, job := range jobs {
			if job.IsCurrentForAttempt(request.GenerationAttempt) && job.Kind == domain.GenerationJobKindLessonPlan && job.TargetID != nil {
				planParents[*job.TargetID] = job.ID
			}
		}
		for _, lesson := range lessons {
			if lesson.HasContent() {
				continue
			}
			targetID := lesson.ID
			parentID, hasParent := planParents[lesson.ModuleID]
			var parentJobID *uuid.UUID
			if hasParent {
				parentJobID = &parentID
			}
			job, err := domain.NewGenerationJobAt(domain.NewGenerationJobParams{
				GenerationAttempt: request.GenerationAttempt,
				RequestID:         requestID,
				ParentJobID:       parentJobID,
				Kind:              domain.GenerationJobKindLessonContent,
				TargetID:          &targetID,
				IdempotencyKey:    fmt.Sprintf("lesson_content:%s:v%d:%s", request.ID, jobqueue.RequirementsVersion(request), lesson.ID),
				Payload:           json.RawMessage(`{}`),
				AvailableAt:       s.now(),
			}, s.now())
			if err != nil {
				return err
			}
			if _, err := jobqueue.Enqueue(ctx, repositories.GenerationJobs(), job, s.config.MaxPendingJobs, s.now); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *CourseGeneratorService) enqueueFinalizeIfReady(ctx context.Context, requestID, courseID uuid.UUID) error {
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		complete, err := repositories.Courses().IsCourseContentComplete(ctx, courseID)
		if err != nil || !complete {
			return err
		}
		request, err := repositories.GenerationRequests().FindGenerationRequestByID(ctx, requestID)
		if err != nil {
			return err
		}
		targetID := courseID
		job, err := domain.NewGenerationJobAt(domain.NewGenerationJobParams{
			GenerationAttempt: request.GenerationAttempt,
			RequestID:         requestID,
			Kind:              domain.GenerationJobKindFinalizeCourse,
			TargetID:          &targetID,
			IdempotencyKey:    fmt.Sprintf("finalize_course:%s:v%d:%s", request.ID, jobqueue.RequirementsVersion(request), courseID),
			Payload:           json.RawMessage(`{}`),
			AvailableAt:       s.now(),
		}, s.now())
		if err != nil {
			return err
		}
		_, err = jobqueue.Enqueue(ctx, repositories.GenerationJobs(), job, s.config.MaxPendingJobs, s.now)
		return err
	})
}
