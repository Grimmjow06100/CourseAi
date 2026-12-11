package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

type retryContinuation int

const (
	retryFromAnalysis retryContinuation = iota
	retryFromArchitecture
)

func (s *CourseGeneratorService) RetryFullCourseGeneration(ctx context.Context, requestID uuid.UUID) (contract.GenerationStarted, error) {
	if err := s.validateDependencies(); err != nil {
		return contract.GenerationStarted{}, err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return contract.GenerationStarted{}, err
	}

	var request domain.GenerationRequest
	var job domain.GenerationJob
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if err := authorizeOwnedResource(ctx, repositories.Ownership(), ownedGenerationRequest, requestID, owner); err != nil {
			return err
		}

		lockedRequest, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, requestID)
		if err != nil {
			return err
		}
		if err := s.enforceGenerationAdmission(ctx, repositories.GenerationRequests(), owner); err != nil {
			return err
		}
		continuation, err := s.prepareFailedRequestRetry(&lockedRequest)
		if err != nil {
			return err
		}
		if err := s.cancelSupersededJobs(ctx, repositories, lockedRequest); err != nil {
			return err
		}
		request, err = repositories.GenerationRequests().UpdateGenerationRequest(ctx, lockedRequest)
		if err != nil {
			return err
		}

		if continuation == retryFromAnalysis {
			job, err = s.enqueueAnalysisRetry(ctx, repositories, request)
			return err
		}
		if err := s.recoverFailedCourse(ctx, repositories, request.ID); err != nil {
			return err
		}
		job, err = s.enqueueArchitectureJobWithRepositories(ctx, repositories, request, nil)
		return err
	})
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	return generationStarted(request, job), nil
}

func (s *CourseGeneratorService) prepareFailedRequestRetry(request *domain.GenerationRequest) (retryContinuation, error) {
	if request.PipelineStatus != domain.PipelineStatusFailed && request.PipelineStatus != domain.PipelineStatusPartial {
		return retryFromAnalysis, contract.ErrGenerationNotRetryable
	}

	now := s.now()
	if request.ConfirmedBrief == nil {
		if request.RequirementsSession == nil || request.RequirementsSession.Status != domain.RequirementsCollecting {
			return retryFromAnalysis, contract.ErrGenerationNotRetryable
		}
		return retryFromAnalysis, request.RestartFromFailure(stepAnalysis, now)
	}
	if err := request.RestartFromFailure(stepAnalysisCompleted, now); err != nil {
		return retryFromArchitecture, err
	}
	return retryFromArchitecture, nil
}

func (s *CourseGeneratorService) enqueueAnalysisRetry(
	ctx context.Context,
	repositories contract.TransactionalRepositories,
	request domain.GenerationRequest,
) (domain.GenerationJob, error) {
	now := s.now()
	job, err := domain.NewGenerationJobAt(domain.NewGenerationJobParams{
		GenerationAttempt: request.GenerationAttempt,
		RequestID:         request.ID,
		Kind:              domain.GenerationJobKindAnalysis,
		IdempotencyKey:    "requirements_analysis:" + request.ID.String() + ":retry:" + uuid.NewString(),
		Payload:           json.RawMessage(`{}`),
		AvailableAt:       now,
	}, now)
	if err != nil {
		return domain.GenerationJob{}, err
	}
	return s.enqueueWithCapacity(ctx, repositories, job)
}

func (s *CourseGeneratorService) recoverFailedCourse(
	ctx context.Context,
	repositories contract.TransactionalRepositories,
	requestID uuid.UUID,
) error {
	course, err := repositories.Courses().FindCourseByRequestID(ctx, requestID)
	if errors.Is(err, contract.ErrCourseNotFound) {
		return nil
	}
	if err != nil || (course.Status != domain.CourseStatusFailed && course.Status != domain.CourseStatusPartial) {
		return err
	}
	if err := course.RestartGenerationFromFailure(courseRecoveryStatus(course)); err != nil {
		return err
	}
	course.UpdatedAt = s.now()
	_, err = repositories.Courses().UpdateCourse(ctx, course)
	return err
}
