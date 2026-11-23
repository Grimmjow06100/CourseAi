package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/shared/textutil"
	"github.com/google/uuid"
)

func (s *CourseGeneratorService) enqueueFullCourseGeneration(ctx context.Context, params contract.StartGenerationParams) (contract.GenerationStarted, error) {
	if err := s.validateDependencies(); err != nil {
		return contract.GenerationStarted{}, err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	prompt := strings.TrimSpace(params.Prompt)
	if prompt == "" {
		return contract.GenerationStarted{}, ErrPromptRequired
	}
	if utf8.RuneCountInString(prompt) > 4000 {
		return contract.GenerationStarted{}, ErrPromptTooLong
	}
	// Compare retries using the same normalization as the persisted domain entity.
	prompt = textutil.CollapseWhitespace(prompt)
	if utf8.RuneCountInString(strings.TrimSpace(params.IdempotencyKey)) > 200 {
		return contract.GenerationStarted{}, fmt.Errorf("%w: idempotency key exceeds 200 characters", domain.ErrInvalidCollection)
	}

	var request domain.GenerationRequest
	var job domain.GenerationJob
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		idempotencyKey := generationRequestIdempotencyKey(owner, params.IdempotencyKey)
		if idempotencyKey != "" {
			existing, err := repositories.GenerationJobs().FindByIdempotencyKey(ctx, idempotencyKey)
			if err == nil {
				existingRequest, findErr := repositories.GenerationRequests().FindGenerationRequestByID(ctx, existing.RequestID)
				if findErr != nil {
					return findErr
				}
				if existingRequest.InitialUserPrompt != prompt {
					return contract.ErrGenerationJobIdempotencyConflict
				}
				if existingRequest.ClerkUserID != owner {
					return contract.ErrGenerationJobNotFound
				}
				request = existingRequest
				job = existing
				return nil
			}
			if !errors.Is(err, contract.ErrGenerationJobNotFound) {
				return err
			}
		}
		if err := s.enforceGenerationAdmission(ctx, repositories.GenerationRequests(), owner); err != nil {
			return err
		}

		now := s.now()
		createdRequest, err := domain.NewGenerationRequestWithPolicyAt(prompt, owner, s.config.QuestionnairePolicy, now)
		if err != nil {
			return err
		}
		if idempotencyKey == "" {
			idempotencyKey = "analysis:" + createdRequest.ID.String() + ":v1"
		}
		createdJob, err := domain.NewGenerationJobAt(domain.NewGenerationJobParams{
			GenerationAttempt: createdRequest.GenerationAttempt,
			RequestID:         createdRequest.ID,
			Kind:              domain.GenerationJobKindAnalysis,
			IdempotencyKey:    idempotencyKey,
			Payload:           json.RawMessage(`{}`),
			AvailableAt:       now,
		}, now)
		if err != nil {
			return err
		}

		request, err = repositories.GenerationRequests().SaveGenerationRequest(ctx, createdRequest)
		if err != nil {
			return err
		}
		job, err = repositories.GenerationJobs().Enqueue(ctx, createdJob)
		return err
	})
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	return s.generationStarted(request, job), nil
}

func (s *CourseGeneratorService) EnqueueCourseStructure(ctx context.Context, params contract.GenerateStructureParams) (contract.GenerationStarted, error) {
	if err := s.validateDependencies(); err != nil {
		return contract.GenerationStarted{}, err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	params, err = normalizeStructureParams(params)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	var request domain.GenerationRequest
	var job domain.GenerationJob
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if err := authorizeOwnedResource(ctx, repositories.Ownership(), ownedGenerationRequest, params.RequestID, owner); err != nil {
			return err
		}
		locked, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, params.RequestID)
		if err != nil {
			return err
		}
		if locked.RequirementsSession != nil && locked.RequirementsSession.Status == domain.RequirementsOutOfScope {
			return ErrGenerationOutOfScope
		}
		if !requestHasAnalysis(locked) {
			return ErrGenerationAnalysisRequired
		}
		if locked.PipelineStatus == domain.PipelineStatusFailed {
			return ErrGenerationStructureRetryNotAllowed
		}
		if locked.PipelineStatus == domain.PipelineStatusAwaitingClarification {
			return ErrRequirementsConfirmationRequired
		}
		if locked.ConfirmedBrief == nil {
			return ErrGenerationBriefRequired
		}
		request = locked
		job, err = s.enqueueArchitectureJobWithRepositories(ctx, repositories, request, nil)
		return err
	})
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	return s.generationStarted(request, job), nil
}

func (s *CourseGeneratorService) SubmitRequirementsAnswers(ctx context.Context, params contract.SubmitRequirementsAnswersParams) (contract.GenerationStarted, error) {
	if err := s.validateDependencies(); err != nil {
		return contract.GenerationStarted{}, err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	if params.RequestID == uuid.Nil {
		return contract.GenerationStarted{}, fmt.Errorf("%w: generation request id", domain.ErrBlankField)
	}
	if params.RoundID == uuid.Nil {
		return contract.GenerationStarted{}, fmt.Errorf("%w: questionnaire round id", domain.ErrBlankField)
	}
	if params.RequirementsVersion <= 0 {
		return contract.GenerationStarted{}, ErrRequirementsVersionConflict
	}

	var request domain.GenerationRequest
	var job domain.GenerationJob
	var actionErr error
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if err := authorizeOwnedResource(ctx, repositories.Ownership(), ownedGenerationRequest, params.RequestID, owner); err != nil {
			return err
		}
		locked, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, params.RequestID)
		if err != nil {
			return err
		}
		if locked.PipelineStatus != domain.PipelineStatusAwaitingClarification || locked.RequirementsSession == nil {
			return ErrGenerationNotAwaitingRequirements
		}
		if locked.RequirementsSession.Version != params.RequirementsVersion {
			return ErrRequirementsVersionConflict
		}
		if err := locked.SubmitRequirementsAnswers(params.RoundID, params.Answers, s.now()); err != nil {
			if !errors.Is(err, domain.ErrQuestionnaireTimeout) {
				return err
			}
			if exhaustErr := locked.ExhaustRequirements(err, s.now()); exhaustErr != nil {
				return exhaustErr
			}
			if _, persistErr := repositories.GenerationRequests().UpdateGenerationRequest(ctx, locked); persistErr != nil {
				return persistErr
			}
			actionErr = err
			return nil
		}
		request, err = repositories.GenerationRequests().UpdateGenerationRequest(ctx, locked)
		if err != nil {
			return err
		}
		now := s.now()
		createdJob, err := domain.NewGenerationJobAt(domain.NewGenerationJobParams{
			GenerationAttempt: request.GenerationAttempt,
			RequestID:         request.ID,
			Kind:              domain.GenerationJobKindAnalysis,
			IdempotencyKey:    requirementsAnalysisJobKey(request),
			Payload:           json.RawMessage(`{}`),
			AvailableAt:       now,
		}, now)
		if err != nil {
			return err
		}
		job, err = s.enqueueWithCapacity(ctx, repositories, createdJob)
		return err
	})
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	if actionErr != nil {
		return contract.GenerationStarted{}, actionErr
	}
	return s.generationStarted(request, job), nil
}

func (s *CourseGeneratorService) ConfirmRequirements(ctx context.Context, params contract.ConfirmRequirementsParams) (contract.GenerationStarted, error) {
	if err := s.validateDependencies(); err != nil {
		return contract.GenerationStarted{}, err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	if params.RequestID == uuid.Nil {
		return contract.GenerationStarted{}, fmt.Errorf("%w: generation request id", domain.ErrBlankField)
	}
	if params.RequirementsVersion <= 0 {
		return contract.GenerationStarted{}, ErrRequirementsVersionConflict
	}

	var request domain.GenerationRequest
	var job domain.GenerationJob
	var actionErr error
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if err := authorizeOwnedResource(ctx, repositories.Ownership(), ownedGenerationRequest, params.RequestID, owner); err != nil {
			return err
		}
		locked, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, params.RequestID)
		if err != nil {
			return err
		}
		if locked.ConfirmedBrief != nil {
			if locked.RequirementsSession != nil && locked.RequirementsSession.Version-1 == params.RequirementsVersion {
				request = locked
				job, err = s.enqueueArchitectureJobWithRepositories(ctx, repositories, locked, nil)
				return err
			}
			return ErrRequirementsVersionConflict
		}
		if err := locked.ConfirmRequirements(params.RequirementsVersion, s.now()); err != nil {
			if !errors.Is(err, domain.ErrQuestionnaireTimeout) {
				return err
			}
			if exhaustErr := locked.ExhaustRequirements(err, s.now()); exhaustErr != nil {
				return exhaustErr
			}
			if _, persistErr := repositories.GenerationRequests().UpdateGenerationRequest(ctx, locked); persistErr != nil {
				return persistErr
			}
			actionErr = err
			return nil
		}
		request, err = repositories.GenerationRequests().UpdateGenerationRequest(ctx, locked)
		if err != nil {
			return err
		}
		job, err = s.enqueueArchitectureJobWithRepositories(ctx, repositories, request, nil)
		return err
	})
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	if actionErr != nil {
		return contract.GenerationStarted{}, actionErr
	}
	return s.generationStarted(request, job), nil
}

func (s *CourseGeneratorService) EnqueueStructureRetry(ctx context.Context, params contract.GenerateStructureParams) (contract.GenerationStarted, error) {
	if err := s.validateDependencies(); err != nil {
		return contract.GenerationStarted{}, err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	params, err = normalizeStructureParams(params)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	var request domain.GenerationRequest
	var job domain.GenerationJob
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if err := authorizeOwnedResource(ctx, repositories.Ownership(), ownedGenerationRequest, params.RequestID, owner); err != nil {
			return err
		}
		loadedRequest, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, params.RequestID)
		if err != nil {
			return err
		}
		if loadedRequest.PipelineStatus != domain.PipelineStatusFailed {
			return ErrGenerationStructureRetryNotAllowed
		}
		if !isStructureRetryableStep(loadedRequest.CurrentStep) {
			return ErrGenerationStructureRetryStepMismatch
		}
		if loadedRequest.RequirementsSession != nil && loadedRequest.RequirementsSession.Status == domain.RequirementsOutOfScope {
			return ErrGenerationOutOfScope
		}
		if !requestHasAnalysis(loadedRequest) {
			return ErrGenerationAnalysisRequired
		}
		if err := repositories.Courses().DeleteCourseByRequestID(ctx, loadedRequest.ID); err != nil && !errors.Is(err, contract.ErrCourseNotFound) {
			return err
		}
		if loadedRequest.ConfirmedBrief == nil {
			return ErrGenerationBriefRequired
		}
		if err := loadedRequest.RestartFromFailure(stepAnalysisCompleted, s.now()); err != nil {
			return err
		}
		if err := s.cancelSupersededJobs(ctx, repositories, loadedRequest); err != nil {
			return err
		}
		request, err = repositories.GenerationRequests().UpdateGenerationRequest(ctx, loadedRequest)
		if err != nil {
			return err
		}
		job, err = s.enqueueArchitectureJobWithRepositories(ctx, repositories, request, nil)
		return err
	})
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	return s.generationStarted(request, job), nil
}

func (s *CourseGeneratorService) EnqueueLessonContentGeneration(ctx context.Context, lessonID uuid.UUID) (contract.GenerationStarted, error) {
	return s.enqueueTargetedContentJob(ctx, domain.GenerationJobKindLessonContent, lessonID)
}

func (s *CourseGeneratorService) EnqueueModuleContentGeneration(ctx context.Context, moduleID uuid.UUID) (contract.GenerationStarted, error) {
	return s.enqueueTargetedContentJob(ctx, domain.GenerationJobKindModuleContent, moduleID)
}

func (s *CourseGeneratorService) DeleteGenerationRequest(ctx context.Context, requestID uuid.UUID) error {
	if err := s.validateDependencies(); err != nil {
		return err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return err
	}
	if requestID == uuid.Nil {
		return fmt.Errorf("%w: generation request id", domain.ErrBlankField)
	}
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if err := authorizeOwnedResource(ctx, repositories.Ownership(), ownedGenerationRequest, requestID, owner); err != nil {
			return err
		}
		if _, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, requestID); err != nil {
			return err
		}
		return repositories.GenerationRequests().DeleteGenerationRequest(ctx, requestID)
	})
}

func (s *CourseGeneratorService) enqueueTargetedContentJob(ctx context.Context, kind domain.GenerationJobKind, targetID uuid.UUID) (contract.GenerationStarted, error) {
	if err := s.validateDependencies(); err != nil {
		return contract.GenerationStarted{}, err
	}
	owner, err := authenticatedOwner(ctx)
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	if targetID == uuid.Nil {
		return contract.GenerationStarted{}, fmt.Errorf("%w: generation job target id", domain.ErrBlankField)
	}

	var request domain.GenerationRequest
	var job domain.GenerationJob
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		resource := ownedModule
		if kind == domain.GenerationJobKindLessonContent {
			resource = ownedLesson
		}
		if err := authorizeOwnedResource(ctx, repositories.Ownership(), resource, targetID, owner); err != nil {
			return err
		}
		requestID, err := requestIDForTarget(ctx, repositories, kind, targetID)
		if err != nil {
			return err
		}
		request, err = repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, requestID)
		if err != nil {
			return err
		}
		if request.PipelineStatus == domain.PipelineStatusFailed || request.PipelineStatus == domain.PipelineStatusPartial {
			return ErrGenerationNotRetryable
		}
		idempotencyKey := fmt.Sprintf("%s:%s:v%d:%s", kind, request.ID, generationRequirementsVersion(request), targetID)
		existing, findErr := repositories.GenerationJobs().FindByIdempotencyKey(ctx, idempotencyKey)
		if findErr == nil && existing.Status != domain.GenerationJobStatusFailed && existing.Status != domain.GenerationJobStatusCancelled {
			job = existing
			return nil
		}
		if findErr != nil && !errors.Is(findErr, contract.ErrGenerationJobNotFound) {
			return findErr
		}
		if findErr == nil {
			idempotencyKey += ":retry:" + uuid.NewString()
		}
		createdJob, err := domain.NewGenerationJobAt(domain.NewGenerationJobParams{
			GenerationAttempt: request.GenerationAttempt,
			RequestID:         request.ID,
			Kind:              kind,
			TargetID:          &targetID,
			IdempotencyKey:    idempotencyKey,
			Payload:           json.RawMessage(`{}`),
			AvailableAt:       s.now(),
		}, s.now())
		if err != nil {
			return err
		}
		job, err = s.enqueueWithCapacity(ctx, repositories, createdJob)
		return err
	})
	if err != nil {
		return contract.GenerationStarted{}, err
	}
	return s.generationStarted(request, job), nil
}

func requestIDForTarget(ctx context.Context, repositories contract.TransactionalRepositories, kind domain.GenerationJobKind, targetID uuid.UUID) (uuid.UUID, error) {
	switch kind {
	case domain.GenerationJobKindLessonContent:
		lesson, err := repositories.Lessons().FindLessonByID(ctx, targetID)
		if err != nil {
			return uuid.Nil, err
		}
		module, err := repositories.Modules().FindModuleByID(ctx, lesson.ModuleID)
		if err != nil {
			return uuid.Nil, err
		}
		course, err := repositories.Courses().FindCourseStateByID(ctx, module.CourseID)
		if err != nil {
			return uuid.Nil, err
		}
		return course.RequestID, nil
	case domain.GenerationJobKindModuleContent:
		module, err := repositories.Modules().FindModuleByID(ctx, targetID)
		if err != nil {
			return uuid.Nil, err
		}
		course, err := repositories.Courses().FindCourseStateByID(ctx, module.CourseID)
		if err != nil {
			return uuid.Nil, err
		}
		return course.RequestID, nil
	default:
		return uuid.Nil, fmt.Errorf("%w: unsupported targeted command %s", domain.ErrInvalidGenerationJobKind, kind)
	}
}

func (s *CourseGeneratorService) StartFullCourseGeneration(ctx context.Context, params contract.StartGenerationParams) (contract.GenerationStarted, error) {
	return s.enqueueFullCourseGeneration(ctx, params)
}
