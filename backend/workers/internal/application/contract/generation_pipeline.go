package contract

import (
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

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
