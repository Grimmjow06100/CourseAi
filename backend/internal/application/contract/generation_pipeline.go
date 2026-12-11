package contract

import (
	"context"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

type StartGenerationParams struct {
	Prompt         string
	IdempotencyKey string
}

// GenerateStructureParams identifies a request whose confirmed brief is the
// sole source of architecture requirements.
type GenerateStructureParams struct {
	RequestID uuid.UUID
}

type SubmitRequirementsAnswersParams struct {
	RequestID           uuid.UUID
	RoundID             uuid.UUID
	RequirementsVersion int
	Answers             []domain.QuestionnaireAnswer
}

type ConfirmRequirementsParams struct {
	RequestID           uuid.UUID
	RequirementsVersion int
}

type GenerationStarted struct {
	JobID     uuid.UUID
	RequestID uuid.UUID
	Status    domain.GenerationPipelineStatus
	JobStatus domain.GenerationJobStatus
}

// GenerationStatus is a sanitized application projection. Raw provider output
// remains available only through persistence and worker diagnostics.
type GenerationStatus struct {
	GenerationAttempt int
	ContentComplete   bool
	RequestID         uuid.UUID
	CourseID          *uuid.UUID
	PipelineStatus    domain.GenerationPipelineStatus
	CourseStatus      *domain.CourseGenerationStatus
	CurrentStep       *string
	FailureMessage    *string
	Analysis          *GenerationAnalysisStatus
	Requirements      RequirementsCollectionStatus
	ConfirmedBrief    *domain.TargetBrief
	ActionRequired    *GenerationActionRequired
}

type GenerationAnalysisStatus struct {
	Version          int
	Decision         domain.AnalysisDecision
	FieldsToClarify  []domain.BriefFieldPath
	OutOfScopeReason *string
	WarningMessage   *string
}

type RequirementsCollectionStatus struct {
	StopReason            *domain.RequirementsStopReason
	Version               int
	Status                domain.RequirementsSessionStatus
	DraftBrief            domain.TargetBrief
	MissingRequiredFields []domain.BriefFieldPath
	Assumptions           []domain.BriefAssumption
	Conflicts             []domain.BriefConflict
	CurrentQuestionnaire  *ActiveQuestionnaire
}

type ActiveQuestionnaire struct {
	RoundID   uuid.UUID
	Sequence  int
	Version   int
	Questions []domain.QuestionnaireQuestion
}

type GenerationAction string

const (
	GenerationActionSubmitAnswers GenerationAction = "submit_requirements_answers"
	GenerationActionConfirmBrief  GenerationAction = "confirm_requirements"
)

type GenerationActionRequired struct {
	Type                GenerationAction
	RequirementsVersion int
	RoundID             *uuid.UUID
}

type GenerationResult struct {
	Request domain.GenerationRequest
	Course  domain.Course
}

type GenerationCommandService interface {
	StartFullCourseGeneration(ctx context.Context, params StartGenerationParams) (GenerationStarted, error)
	SubmitRequirementsAnswers(ctx context.Context, params SubmitRequirementsAnswersParams) (GenerationStarted, error)
	ConfirmRequirements(ctx context.Context, params ConfirmRequirementsParams) (GenerationStarted, error)
	EnqueueCourseStructure(ctx context.Context, params GenerateStructureParams) (GenerationStarted, error)
	EnqueueStructureRetry(ctx context.Context, params GenerateStructureParams) (GenerationStarted, error)
	EnqueueLessonContentGeneration(ctx context.Context, lessonID uuid.UUID) (GenerationStarted, error)
	EnqueueModuleContentGeneration(ctx context.Context, moduleID uuid.UUID) (GenerationStarted, error)
	RetryFullCourseGeneration(ctx context.Context, requestID uuid.UUID) (GenerationStarted, error)
	DeleteGenerationRequest(ctx context.Context, requestID uuid.UUID) error
}

type GenerationQueryService interface {
	ListGenerationJobs(ctx context.Context, requestID uuid.UUID) ([]domain.GenerationJob, error)
	ListGenerationRequests(ctx context.Context, filters GenerationHistoryFilters) (Page[GenerationSummary], error)
	GetGenerationJob(ctx context.Context, jobID uuid.UUID) (domain.GenerationJob, error)
	GetGenerationStatus(ctx context.Context, requestID uuid.UUID) (GenerationStatus, error)
	GetGenerationResult(ctx context.Context, requestID uuid.UUID) (GenerationResult, error)
}
