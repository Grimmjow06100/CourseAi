package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/jsonutil"
	"github.com/google/uuid"
)

func (s *CourseGeneratorService) runAnalysisJob(ctx context.Context, job domain.GenerationJob) error {
	if err := s.validateExecutionDependencies(); err != nil {
		return err
	}
	request, err := s.loadGenerationRequest(ctx, job.RequestID)
	if err != nil {
		return err
	}
	if request.PipelineStatus.IsTerminal() || request.PipelineStatus == domain.PipelineStatusAwaitingClarification || request.RequirementsSession == nil {
		return nil
	}
	switch request.RequirementsSession.Status {
	case domain.RequirementsAwaitingAnswer, domain.RequirementsReadyForConfirmation,
		domain.RequirementsCompleted, domain.RequirementsOutOfScope,
		domain.RequirementsCancelled, domain.RequirementsExhausted:
		return nil
	case domain.RequirementsCollecting:
		return s.runRequirementsAnalysis(ctx, request)
	default:
		return domain.ErrRequirementsSessionNotReady
	}
}

func (s *CourseGeneratorService) runArchitectureJob(ctx context.Context, job domain.GenerationJob) error {
	if err := s.validateExecutionDependencies(); err != nil {
		return err
	}
	request, err := s.loadRunnableJobRequest(ctx, job.RequestID)
	if err != nil {
		return err
	}
	if request.PipelineStatus == domain.PipelineStatusAwaitingClarification {
		return contract.ErrGenerationAwaitingRequirements
	}
	if request.RequirementsSession != nil && request.RequirementsSession.Status == domain.RequirementsOutOfScope {
		return contract.ErrGenerationOutOfScope
	}
	if request.ConfirmedBrief == nil {
		return contract.ErrGenerationBriefRequired
	}
	request, err = s.updateRequestStep(ctx, request.ID, stepArchitecture)
	if err != nil {
		return err
	}

	course, err := s.loadCourseByRequestID(ctx, request.ID)
	if errors.Is(err, contract.ErrCourseNotFound) {
		_, course, err = s.generateArchitectureJob(ctx, request)
	}
	if err != nil {
		return err
	}
	if course.HasAllLessonPlans() {
		return s.finishLessonPlanPhaseAndEnqueueContents(ctx, job, course.ID)
	}
	return s.enqueueLessonPlanJobs(ctx, job, course)
}

func (s *CourseGeneratorService) runLessonPlanJob(ctx context.Context, job domain.GenerationJob) error {
	if err := s.validateExecutionDependencies(); err != nil {
		return err
	}
	request, err := s.loadRunnableJobRequest(ctx, job.RequestID)
	if err != nil {
		return err
	}
	moduleID := *job.TargetID
	course, module, err := s.loadModuleGenerationContext(ctx, moduleID)
	if err != nil {
		return err
	}
	if course.RequestID != request.ID {
		return fmt.Errorf("%w: module does not belong to generation request", domain.ErrInvalidCollection)
	}
	if len(module.Lessons) > 0 {
		return s.finishLessonPlanPhaseAndEnqueueContents(ctx, job, course.ID)
	}
	if request.PipelineStatus == domain.PipelineStatusCompleted {
		return contract.ErrGenerationNotCompleted
	}

	course, err = s.prepareCourseForLessonPlans(ctx, course)
	if err != nil {
		return err
	}
	if _, err := s.updateRequestStep(ctx, request.ID, stepLessonPlan); err != nil {
		return err
	}

	output, err := s.ai.GenerateLessonPlan(ctx, contract.LessonPlanInput{Course: course, Module: module})
	if err != nil {
		return fmt.Errorf("generate lesson plan for module %s: %w", module.ID, err)
	}
	lessons, err := s.normalizeGeneratedLessons(module.ID, output.Lessons)
	if err != nil {
		return err
	}
	module.RawLessonsPlanOutput = jsonutil.Clone(output.Raw)
	module.UpdatedAt = s.now()
	if _, err := s.persistLessonPlan(ctx, module, lessons); err != nil {
		return err
	}
	return s.finishLessonPlanPhaseAndEnqueueContents(ctx, job, course.ID)
}

func (s *CourseGeneratorService) runLessonContentJob(ctx context.Context, job domain.GenerationJob) error {
	if err := s.validateExecutionDependencies(); err != nil {
		return err
	}
	request, err := s.loadRunnableJobRequest(ctx, job.RequestID)
	if err != nil {
		return err
	}
	lessonID := *job.TargetID
	course, module, lesson, err := s.loadLessonGenerationContext(ctx, lessonID)
	if err != nil {
		return err
	}
	if course.RequestID != request.ID {
		return fmt.Errorf("%w: lesson does not belong to generation request", domain.ErrInvalidCollection)
	}
	if !lesson.HasContent() {
		course, err = s.prepareCourseForLessonContent(ctx, course)
		if err != nil {
			return err
		}
		if request.PipelineStatus != domain.PipelineStatusCompleted {
			if _, err := s.updateRequestStep(ctx, request.ID, stepLessonContent); err != nil {
				return err
			}
		}
		if err := s.generateAndPersistSingleLessonContent(ctx, course, module, lesson); err != nil {
			return err
		}
	}
	return s.enqueueFinalizeIfReady(ctx, job.RequestID, course.ID)
}

func (s *CourseGeneratorService) runModuleContentJob(ctx context.Context, job domain.GenerationJob) error {
	if err := s.validateExecutionDependencies(); err != nil {
		return err
	}
	request, err := s.loadRunnableJobRequest(ctx, job.RequestID)
	if err != nil {
		return err
	}
	course, module, err := s.loadModuleGenerationContext(ctx, *job.TargetID)
	if err != nil {
		return err
	}
	if course.RequestID != request.ID {
		return fmt.Errorf("%w: module does not belong to generation request", domain.ErrInvalidCollection)
	}
	if len(module.Lessons) == 0 {
		return ErrMissingGeneratedLessons
	}
	if _, err := s.prepareCourseForLessonContent(ctx, course); err != nil && course.Status != domain.CourseStatusCompleted {
		return err
	}
	if err := s.enqueueLessonContentJobs(ctx, job.RequestID, module.Lessons); err != nil {
		return err
	}
	return s.enqueueFinalizeIfReady(ctx, request.ID, course.ID)
}

func (s *CourseGeneratorService) runFinalizeCourseJob(ctx context.Context, job domain.GenerationJob) error {
	if err := s.validateExecutionDependencies(); err != nil {
		return err
	}
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		request, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, job.RequestID)
		if err != nil {
			return err
		}
		if request.GenerationAttempt != job.GenerationAttempt {
			return nil
		}
		course, err := repositories.Courses().FindCourseStateByID(ctx, *job.TargetID)
		if err != nil {
			return err
		}
		if course.RequestID != request.ID {
			return domain.ErrInvalidCollection
		}
		complete, err := s.finalizePersistedCourse(ctx, repositories, request)
		if err != nil {
			return err
		}
		if !complete {
			return domain.ErrMissingCourseContent
		}
		return nil
	})
}

func (s *CourseGeneratorService) generateArchitectureJob(
	ctx context.Context,
	request domain.GenerationRequest,
) (domain.GenerationRequest, domain.Course, error) {
	if request.ConfirmedBrief == nil {
		return domain.GenerationRequest{}, domain.Course{}, contract.ErrGenerationBriefRequired
	}
	architecture, err := s.ai.GenerateArchitecture(ctx, contract.ArchitectureInput{
		RequestID: request.ID,
		Brief:     request.ConfirmedBrief.Clone(),
	})
	if err != nil {
		return domain.GenerationRequest{}, domain.Course{}, fmt.Errorf("generate architecture: %w", err)
	}
	course, err := s.persistArchitecture(ctx, request, architecture.Course, architecture.Raw)
	if err != nil {
		return domain.GenerationRequest{}, domain.Course{}, err
	}
	return request, course, nil
}

func (s *CourseGeneratorService) generateAndPersistSingleLessonContent(ctx context.Context, course domain.Course, module domain.Module, lesson domain.Lesson) error {
	output, err := s.ai.GenerateLessonContent(ctx, contract.LessonContentInput{Course: course, Module: module, Lesson: lesson})
	if err != nil {
		return fmt.Errorf("generate content for lesson %s: %w", lesson.ID, err)
	}
	lessonWithContent, err := s.attachGeneratedContent(lesson, output)
	if err != nil {
		return err
	}
	return s.persistLessonContent(ctx, lessonWithContent)
}

func (s *CourseGeneratorService) runRequirementsAnalysis(ctx context.Context, request domain.GenerationRequest) error {
	now := s.now()
	if err := request.RequirementsSession.CanAnalyzeAt(now); err != nil {
		if isRequirementsCollectionExhaustion(err) {
			return s.persistRequirementsExhaustion(ctx, request.ID, err, now)
		}
		return err
	}
	request, err := s.updateRequestStep(ctx, request.ID, stepAnalysis)
	if err != nil {
		return err
	}
	if request.RequirementsSession == nil {
		return domain.ErrRequirementsSessionNotReady
	}
	output, err := s.ai.AnalyzeRequirements(ctx, contract.RequirementsAnalysisInput{
		InitialUserPrompt: request.InitialUserPrompt,
		Session:           request.RequirementsSession.Clone(),
		PreviousAnalysis:  request.LatestAnalysis,
	})
	if err != nil {
		return fmt.Errorf("analyze requirements: %w", err)
	}
	analysisID, err := uuid.NewRandom()
	if err != nil {
		return fmt.Errorf("%w: generation analysis: %v", domain.ErrNewUUIDCreation, err)
	}
	now = s.now()
	version := 1
	if request.LatestAnalysis != nil {
		version = request.LatestAnalysis.Version + 1
	}
	analysis := domain.GenerationAnalysis{
		ID: analysisID, RequestID: request.ID, Version: version,
		BasedOnRequirementsVersion: request.RequirementsSession.Version,
		Decision:                   output.Decision, ProposedChanges: output.ProposedChanges,
		FieldsToClarify: output.FieldsToClarify, OutOfScopeReason: output.OutOfScopeReason,
		WarningMessage: output.WarningMessage, RawOutput: jsonutil.Clone(output.Raw),
		PromptVersion: output.PromptVersion, CompletedAt: now,
	}
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		locked, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, request.ID)
		if err != nil {
			return err
		}
		if locked.RequirementsSession == nil || locked.RequirementsSession.Version != analysis.BasedOnRequirementsVersion {
			return errGenerationSuperseded
		}
		if err := locked.ApplyRequirementsAnalysis(analysis, output.Update, output.Questionnaire, now); err != nil {
			if !isRequirementsCollectionExhaustion(err) {
				return err
			}
			if exhaustErr := locked.ExhaustRequirements(err, now); exhaustErr != nil {
				return exhaustErr
			}
		}
		_, err = repositories.GenerationRequests().UpdateGenerationRequest(ctx, locked)
		return err
	})
}

func (s *CourseGeneratorService) persistRequirementsExhaustion(
	ctx context.Context,
	requestID uuid.UUID,
	cause error,
	now time.Time,
) error {
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		request, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, requestID)
		if err != nil {
			return err
		}
		if request.RequirementsSession == nil || request.RequirementsSession.Status != domain.RequirementsCollecting {
			return nil
		}
		if err := request.ExhaustRequirements(cause, now); err != nil {
			return err
		}
		_, err = repositories.GenerationRequests().UpdateGenerationRequest(ctx, request)
		return err
	})
}

func isRequirementsCollectionExhaustion(err error) bool {
	return errors.Is(err, domain.ErrQuestionnaireLimitReached) || errors.Is(err, domain.ErrQuestionnaireTimeout)
}
