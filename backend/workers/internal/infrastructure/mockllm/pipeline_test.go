package mockllm

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief/brieftest"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/prompts"
)

// The fixtures and the real prompt files go through every step of the pipeline.
func TestMockGeneratesAWholeCourse(t *testing.T) {
	store, err := prompts.Load("../../../prompts")
	if err != nil {
		t.Fatal(err)
	}
	generator := courseai.NewGenerator(Provider{}, store)
	policy := requirements.QuestionnairePolicy{MaxRootQuestions: 8, MaxQuestions: 16, MaxDependencyDepth: 2,
		MaxOptionsPerQuestion: 5, MaxQuestionLength: 300, MaxOptionLength: 150}

	direct, err := generator.ProposeBriefQuestionnaire(t.Context(), contract.BriefQuestionnaireInput{InitialUserPrompt: "Linux, sans question", Policy: policy})
	if err != nil || direct.Decision != requirements.AnalysisDecisionReadyForConfirmation {
		t.Fatalf("direct brief = %+v, %v", direct, err)
	}
	draft, err := generator.ProposeBriefQuestionnaire(t.Context(), contract.BriefQuestionnaireInput{InitialUserPrompt: "Linux", Policy: policy})
	if err != nil || draft.Questionnaire == nil {
		t.Fatalf("questionnaire = %+v, %v", draft, err)
	}
	yes, no := true, false
	for _, answers := range [][]requirements.QuestionnaireAnswer{
		{{QuestionID: levelQuestionID, SelectedValues: []string{"intermediate"}}, {QuestionID: contextQuestionID, Boolean: &yes},
			{QuestionID: "mock-work-usage", SelectedValues: []string{"servers", "scripts"}}},
		{{QuestionID: levelQuestionID, SelectedValues: []string{"unknown"}}, {QuestionID: contextQuestionID, Boolean: &no}},
	} {
		if _, err := generator.FinalizeBrief(t.Context(), contract.BriefFinalizeInput{InitialUserPrompt: "Linux",
			DraftBrief: draft.DraftBrief, Questionnaire: *draft.Questionnaire, Answers: answers}); err != nil {
			t.Fatal(err)
		}
	}

	architecture, err := generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{RequestID: uuid.New(), Brief: brieftest.ConfirmedBrief()})
	if err != nil {
		t.Fatal(err)
	}
	module := architecture.Course.Modules[0]
	plan, err := generator.GenerateLessonPlan(t.Context(), contract.LessonPlanInput{Module: module})
	if err != nil {
		t.Fatal(err)
	}
	rawCatalog, err := os.ReadFile("../../domain/course/testdata/mdx/catalog.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog course.MDXCatalog
	if err := json.Unmarshal(rawCatalog, &catalog); err != nil {
		t.Fatal(err)
	}
	quizModule := contract.QuizModule{Order: module.Order, Title: module.Title}
	for _, lesson := range plan.Lessons {
		content, err := generator.GenerateLessonContent(t.Context(), contract.LessonContentInput{Module: module, Lesson: lesson,
			Catalog: catalog, QuestionRange: course.QuestionRange{Min: 3, Max: 5}})
		if err != nil {
			t.Fatal(err)
		}
		quizModule.Lessons = append(quizModule.Lessons, contract.QuizLesson{ID: uuid.New(), Order: lesson.Order, Title: lesson.Title, KeyTakeaways: content.KeyTakeaways})
	}
	for _, questions := range []int{8, 20} {
		output, err := generator.GenerateModuleQuiz(t.Context(), contract.QuizInput{Modules: []contract.QuizModule{quizModule},
			QuestionRange: course.QuestionRange{Min: questions, Max: questions + 4}})
		if err != nil || len(output.Quiz.Questions) != questions {
			t.Fatalf("quiz = %d questions, %v", len(output.Quiz.Questions), err)
		}
	}
}

func TestPromptFilesMatchTheGenerator(t *testing.T) {
	store, err := prompts.Load("../../../prompts")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"architecture", "brief-finalize", "brief-questionnaire", "course-quiz", "lesson-content", "lessons", "module-quiz"}
	if got := store.Names(); !slices.Equal(got, want) {
		t.Fatalf("prompt files = %v, want %v", got, want)
	}
}
