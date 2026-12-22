package contract

import (
	"context"
	"encoding/json"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

// RequirementsAnalysisInput contains only the learner context needed for one
// analysis turn. Authentication and persistence metadata are deliberately
// excluded from the provider boundary.
type RequirementsAnalysisInput struct {
	InitialUserPrompt string                     `json:"initialUserPrompt"`
	Session           domain.RequirementsSession `json:"session"`
	PreviousAnalysis  *domain.GenerationAnalysis `json:"previousAnalysis"`
}

// RequirementsAnalysisOutput is a provider-neutral analysis draft. The
// application service assigns identity, sequence and timestamps before creating
// the immutable domain.GenerationAnalysis.
type RequirementsAnalysisOutput struct {
	Decision         domain.AnalysisDecision     `json:"decision"`
	ProposedChanges  []domain.BriefFieldProposal `json:"proposedChanges"`
	FieldsToClarify  []domain.BriefFieldPath     `json:"fieldsToClarify"`
	OutOfScopeReason *string                     `json:"outOfScopeReason"`
	WarningMessage   *string                     `json:"warningMessage"`
	Update           domain.RequirementsUpdate   `json:"update"`
	Questionnaire    *domain.QuestionnaireDraft  `json:"questionnaire"`
	Raw              json.RawMessage             `json:"raw"`
	PromptVersion    string                      `json:"promptVersion"`
}

// ArchitectureInput requires a user-confirmed brief. The AI adapter must not
// rebuild requirements from the original prompt or provisional analysis.
type ArchitectureInput struct {
	RequestID uuid.UUID          `json:"requestId"`
	Brief     domain.TargetBrief `json:"brief"`
}

type ArchitectureOutput struct {
	Course domain.Course   `json:"course"`
	Raw    json.RawMessage `json:"raw"`
}

type LessonPlanInput struct {
	Course domain.Course `json:"course"`
	Module domain.Module `json:"module"`
}

type LessonPlanOutput struct {
	Lessons []domain.Lesson `json:"lessons"`
	Raw     json.RawMessage `json:"raw"`
}

type LessonContentInput struct {
	Course domain.Course `json:"course"`
	Module domain.Module `json:"module"`
	Lesson domain.Lesson `json:"lesson"`
}

type LessonContentOutput struct {
	Lesson          domain.Lesson     `json:"lesson"`
	ContentMarkdown string            `json:"contentMarkdown"`
	Exercises       []domain.Exercise `json:"exercises"`
	Quizzes         []domain.Quiz     `json:"quizzes"`
	Raw             json.RawMessage   `json:"raw"`
}

type CourseAIGenerator interface {
	AnalyzeRequirements(ctx context.Context, input RequirementsAnalysisInput) (RequirementsAnalysisOutput, error)
	GenerateArchitecture(ctx context.Context, input ArchitectureInput) (ArchitectureOutput, error)
	GenerateLessonPlan(ctx context.Context, input LessonPlanInput) (LessonPlanOutput, error)
	GenerateLessonContent(ctx context.Context, input LessonContentInput) (LessonContentOutput, error)
}
