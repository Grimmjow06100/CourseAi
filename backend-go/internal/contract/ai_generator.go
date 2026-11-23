package contract

import (
	"context"
	"encoding/json"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
	"github.com/google/uuid"
)

// RequirementsAnalysisInput contains only the learner context needed for one
// analysis turn. Authentication and persistence metadata are deliberately
// excluded from the provider boundary.
type RequirementsAnalysisInput struct {
	InitialUserPrompt string
	Session           domain.RequirementsSession
	PreviousAnalysis  *domain.GenerationAnalysis
}

// RequirementsAnalysisOutput is a provider-neutral analysis draft. The
// application service assigns identity, sequence and timestamps before creating
// the immutable domain.GenerationAnalysis.
type RequirementsAnalysisOutput struct {
	Decision         domain.AnalysisDecision
	ProposedChanges  []domain.BriefFieldProposal
	FieldsToClarify  []domain.BriefFieldPath
	OutOfScopeReason *string
	WarningMessage   *string
	Update           domain.RequirementsUpdate
	Questionnaire    *domain.QuestionnaireDraft
	Raw              json.RawMessage
	PromptVersion    string
}

// ArchitectureInput requires a user-confirmed brief. The AI adapter must not
// rebuild requirements from the original prompt or provisional analysis.
type ArchitectureInput struct {
	RequestID uuid.UUID
	Brief     domain.TargetBrief
}

type ArchitectureOutput struct {
	Course domain.Course
	Raw    json.RawMessage
}

type LessonPlanInput struct {
	Course domain.Course
	Module domain.Module
}

type LessonPlanOutput struct {
	Lessons []domain.Lesson
	Raw     json.RawMessage
}

type LessonContentInput struct {
	Course domain.Course
	Module domain.Module
	Lesson domain.Lesson
}

type LessonContentOutput struct {
	Lesson          domain.Lesson
	ContentMarkdown string
	Exercises       []domain.Exercise
	Quizzes         []domain.Quiz
	Raw             json.RawMessage
}

type CourseAIGenerator interface {
	AnalyzeRequirements(ctx context.Context, input RequirementsAnalysisInput) (RequirementsAnalysisOutput, error)
	GenerateArchitecture(ctx context.Context, input ArchitectureInput) (ArchitectureOutput, error)
	GenerateLessonPlan(ctx context.Context, input LessonPlanInput) (LessonPlanOutput, error)
	GenerateLessonContent(ctx context.Context, input LessonContentInput) (LessonContentOutput, error)
}
