package contract

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
)

// BriefQuestionnaireInput contains only the prompt of the learner and the bounds
// of the questionnaire. Authentication and persistence metadata are deliberately
// excluded from the provider boundary.
type BriefQuestionnaireInput struct {
	InitialUserPrompt string                           `json:"initialUserPrompt"`
	Policy            requirements.QuestionnairePolicy `json:"policy"`
}

// BriefFinalizeInput adds the draft of the first computation and the answers of
// the learner to its questionnaire.
type BriefFinalizeInput struct {
	InitialUserPrompt string                             `json:"initialUserPrompt"`
	DraftBrief        brief.TargetBrief                  `json:"draftBrief"`
	Questionnaire     requirements.Questionnaire         `json:"questionnaire"`
	Answers           []requirements.QuestionnaireAnswer `json:"answers"`
}

// BriefOutput is the result of both brief computations. Questionnaire is only
// set when the first one asks questions.
type BriefOutput struct {
	Decision         requirements.AnalysisDecision `json:"decision"`
	DraftBrief       brief.TargetBrief             `json:"draftBrief"`
	Deductions       []brief.FieldDeduction        `json:"deductions"`
	Assumptions      []brief.BriefAssumption       `json:"assumptions"`
	Conflicts        []brief.BriefConflict         `json:"conflicts"`
	Questionnaire    *requirements.Questionnaire   `json:"questionnaire"`
	OutOfScopeReason *string                       `json:"outOfScopeReason"`
	WarningMessage   *string                       `json:"warningMessage"`
	Raw              json.RawMessage               `json:"raw"`
	PromptVersion    string                        `json:"promptVersion"`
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

// CourseContext is the part of the architecture and of the confirmed brief that
// every later step needs to adapt its content.
type CourseContext struct {
	Title           string                `json:"title"`
	Synopsis        string                `json:"synopsis"`
	Language        brief.CourseLanguage  `json:"language"`
	CurrentLevel    brief.Level           `json:"currentLevel"`
	TargetLevel     brief.Level           `json:"targetLevel"`
	Prerequisites   []string              `json:"prerequisites"`
	Goals           []string              `json:"goals"`
	AcquiredSkills  []string              `json:"acquiredSkills"`
	Learner         brief.LearnerProfile  `json:"learner"`
	Scope           brief.ScopeDefinition `json:"scope"`
	SuccessCriteria []string              `json:"successCriteria"`
}

// OutlineEntry names a neighbour of the generated part, to avoid repetitions.
type OutlineEntry struct {
	Order int    `json:"order"`
	Title string `json:"title"`
}

type LessonPlanInput struct {
	Course  CourseContext  `json:"course"`
	Module  course.Module  `json:"module"`
	Modules []OutlineEntry `json:"modules"`
}

type LessonPlanOutput struct {
	Lessons []course.Lesson `json:"lessons"`
	Raw     json.RawMessage `json:"raw"`
}

type LessonContentInput struct {
	Course  CourseContext  `json:"course"`
	Module  course.Module  `json:"module"`
	Lessons []OutlineEntry `json:"lessons"`
	Lesson  course.Lesson  `json:"lesson"`
	// Catalog is the version frozen when the learner confirmed the brief.
	Catalog       course.MDXCatalog    `json:"catalog"`
	QuestionRange course.QuestionRange `json:"questionRange"`
}

type LessonContentOutput struct {
	ContentMDX       string          `json:"contentMdx"`
	EstimatedMinutes int             `json:"estimatedMinutes"`
	KeyTakeaways     []string        `json:"keyTakeaways"`
	Quiz             course.Quiz     `json:"quiz"`
	Raw              json.RawMessage `json:"raw"`
}

// QuizLesson is a lesson that a module or course quiz can question.
type QuizLesson struct {
	ID           uuid.UUID `json:"id"`
	Order        int       `json:"order"`
	Title        string    `json:"title"`
	LearningGoal string    `json:"learningGoal"`
	KeyTakeaways []string  `json:"keyTakeaways"`
}

type QuizModule struct {
	Order   int          `json:"order"`
	Title   string       `json:"title"`
	Lessons []QuizLesson `json:"lessons"`
}

// QuizInput holds one module for a module quiz and every module for a course quiz.
type QuizInput struct {
	Course        CourseContext        `json:"course"`
	Modules       []QuizModule         `json:"modules"`
	QuestionRange course.QuestionRange `json:"questionRange"`
}

type QuizOutput struct {
	Quiz course.Quiz     `json:"quiz"`
	Raw  json.RawMessage `json:"raw"`
}

type CourseAIGenerator interface {
	ProposeBriefQuestionnaire(ctx context.Context, input BriefQuestionnaireInput) (BriefOutput, error)
	FinalizeBrief(ctx context.Context, input BriefFinalizeInput) (BriefOutput, error)
	GenerateArchitecture(ctx context.Context, input ArchitectureInput) (ArchitectureOutput, error)
	GenerateLessonPlan(ctx context.Context, input LessonPlanInput) (LessonPlanOutput, error)
	GenerateLessonContent(ctx context.Context, input LessonContentInput) (LessonContentOutput, error)
	GenerateModuleQuiz(ctx context.Context, input QuizInput) (QuizOutput, error)
	GenerateCourseQuiz(ctx context.Context, input QuizInput) (QuizOutput, error)
}
