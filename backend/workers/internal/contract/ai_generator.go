package contract

import (
	"context"
	"encoding/json"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/google/uuid"
)

// RequirementsAnalysisInput contains only the learner context needed for one
// analysis turn. Authentication and persistence metadata are deliberately
// excluded from the provider boundary.
type RequirementsAnalysisInput struct {
	InitialUserPrompt string                           `json:"initialUserPrompt"`
	Session           requirements.RequirementsSession `json:"session"`
	PreviousAnalysis  *requirements.GenerationAnalysis `json:"previousAnalysis"`
}

// RequirementsAnalysisOutput is a provider-neutral analysis draft. The
// application service assigns identity, sequence and timestamps before creating
// the immutable requirements.GenerationAnalysis.
type RequirementsAnalysisOutput struct {
	Decision         requirements.AnalysisDecision    `json:"decision"`
	ProposedChanges  []brief.BriefFieldProposal       `json:"proposedChanges"`
	FieldsToClarify  []brief.BriefFieldPath           `json:"fieldsToClarify"`
	OutOfScopeReason *string                          `json:"outOfScopeReason"`
	WarningMessage   *string                          `json:"warningMessage"`
	Update           requirements.RequirementsUpdate  `json:"update"`
	Questionnaire    *requirements.QuestionnaireDraft `json:"questionnaire"`
	Raw              json.RawMessage                  `json:"raw"`
	PromptVersion    string                           `json:"promptVersion"`
}

// ArchitectureInput requires a user-confirmed brief. The AI adapter must not
// rebuild requirements from the original prompt or provisional analysis.
type ArchitectureInput struct {
	RequestID uuid.UUID         `json:"requestId"`
	Brief     brief.TargetBrief `json:"brief"`
}

type ArchitectureOutput struct {
	Course course.Course   `json:"course"`
	Raw    json.RawMessage `json:"raw"`
}

type LessonPlanInput struct {
	Course course.Course `json:"course"`
	Module course.Module `json:"module"`
}

type LessonPlanOutput struct {
	Lessons []course.Lesson `json:"lessons"`
	Raw     json.RawMessage `json:"raw"`
}

type LessonContentInput struct {
	Course course.Course `json:"course"`
	Module course.Module `json:"module"`
	Lesson course.Lesson `json:"lesson"`
}

type LessonContentOutput struct {
	Lesson          course.Lesson     `json:"lesson"`
	ContentMarkdown string            `json:"contentMarkdown"`
	Exercises       []course.Exercise `json:"exercises"`
	Quizzes         []course.Quiz     `json:"quizzes"`
	Raw             json.RawMessage   `json:"raw"`
}

type CourseAIGenerator interface {
	AnalyzeRequirements(ctx context.Context, input RequirementsAnalysisInput) (RequirementsAnalysisOutput, error)
	GenerateArchitecture(ctx context.Context, input ArchitectureInput) (ArchitectureOutput, error)
	GenerateLessonPlan(ctx context.Context, input LessonPlanInput) (LessonPlanOutput, error)
	GenerateLessonContent(ctx context.Context, input LessonContentInput) (LessonContentOutput, error)
}
