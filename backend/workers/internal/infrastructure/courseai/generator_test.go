package courseai

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief/brieftest"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/errtrace"
)

type testPrompts map[string]string

func (s testPrompts) Get(name string) (string, bool) {
	prompt, ok := s[name]
	return prompt, ok
}

type testProvider func(context.Context, StructuredRequest) (json.RawMessage, error)

func (f testProvider) GenerateStructured(ctx context.Context, request StructuredRequest) (json.RawMessage, error) {
	return f(ctx, request)
}

var allPrompts = testPrompts{
	"brief-questionnaire": vocabularySection + policySection, "brief-finalize": vocabularySection, "architecture": "a",
	"lessons": "l", "lesson-content": componentsSection, "module-quiz": "m", "course-quiz": "c",
}

// scripted answers each call with the next response and keeps the requests.
func scripted(t *testing.T, responses ...any) (*Generator, *[]StructuredRequest) {
	t.Helper()
	requests := &[]StructuredRequest{}
	return NewGenerator(testProvider(func(_ context.Context, request StructuredRequest) (json.RawMessage, error) {
		*requests = append(*requests, request)
		if len(*requests) > len(responses) {
			t.Fatalf("unexpected call %d", len(*requests))
		}
		if err, failed := responses[len(*requests)-1].(error); failed {
			return nil, err
		}
		raw, err := json.Marshal(responses[len(*requests)-1])
		return raw, err
	}), allPrompts), requests
}

func policy() requirements.QuestionnairePolicy {
	return requirements.QuestionnairePolicy{MaxRootQuestions: 8, MaxQuestions: 16, MaxDependencyDepth: 2,
		MaxOptionsPerQuestion: 5, MaxQuestionLength: 300, MaxOptionLength: 150}
}

func levelQuestion() requirements.QuestionnaireQuestion {
	return requirements.QuestionnaireQuestion{ID: "level", TargetFields: []brief.BriefFieldPath{"currentLevel"},
		Type: requirements.QuestionnaireQuestionSingleChoice, Question: "Quel est ton niveau ?", Required: true, Priority: 1, MaxAnswers: 1,
		Options: []requirements.QuestionnaireOption{{Value: "beginner", Label: "Débutant"}, {Value: "intermediate", Label: "Intermédiaire"}}}
}

func briefFields() map[string]any {
	target := brieftest.ConfirmedBrief()
	return map[string]any{"title": target.Title, "synopsis": target.Synopsis, "subject": target.Subject, "language": target.Language,
		"currentLevel": target.CurrentLevel, "targetLevel": target.TargetLevel, "needsDiagnostic": false, "goals": target.Goals,
		"learner": target.Learner, "prerequisites": []string{}, "scope": target.Scope, "assessment": target.Assessment}
}

func briefResponse(decision requirements.AnalysisDecision, fields map[string]any, questions ...requirements.QuestionnaireQuestion) map[string]any {
	return map[string]any{"decision": decision, "brief": fields, "deductions": []any{}, "assumptions": []any{},
		"conflicts": []any{}, "questions": slices.Concat([]requirements.QuestionnaireQuestion{}, questions)}
}

func TestGeneratorRequiresPromptBeforeInvokingProvider(t *testing.T) {
	provider := testProvider(func(context.Context, StructuredRequest) (json.RawMessage, error) {
		t.Fatal("provider invoked with missing prompts")
		return nil, nil
	})
	for _, test := range []struct {
		generator *Generator
		want      error
	}{
		{NewGenerator(nil, allPrompts), ErrMissingProvider},
		{NewGenerator(provider, nil), ErrMissingPromptStore},
		{NewGenerator(provider, testPrompts{"architecture": " "}), ErrPromptNotFound},
	} {
		_, err := test.generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{Brief: brieftest.ConfirmedBrief()})
		if !errors.Is(err, test.want) || errtrace.Stack(err) == "" {
			t.Fatalf("error = %v, want %v", err, test.want)
		}
	}
}

func TestGeneratorRefusesInvalidInputsWithoutCallingTheModel(t *testing.T) {
	generator, requests := scripted(t)
	if _, err := generator.ProposeBriefQuestionnaire(t.Context(), contract.BriefQuestionnaireInput{Policy: policy()}); !errors.Is(err, ErrMissingPromptInput) {
		t.Fatalf("blank prompt error = %v", err)
	}
	unconfirmed := brieftest.ConfirmedBrief()
	unconfirmed.ConfirmedAt = nil
	if _, err := generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{Brief: unconfirmed}); !errors.Is(err, brief.ErrGenerationBriefIncomplete) {
		t.Fatalf("unconfirmed brief error = %v", err)
	}
	if _, err := generator.FinalizeBrief(t.Context(), contract.BriefFinalizeInput{InitialUserPrompt: "Linux",
		Questionnaire: requirements.Questionnaire{Questions: []requirements.QuestionnaireQuestion{levelQuestion()}}}); !errors.Is(err, requirements.ErrQuestionnaireAnswerMissing) {
		t.Fatalf("missing answer error = %v", err)
	}
	if _, err := generator.GenerateLessonContent(t.Context(), contract.LessonContentInput{}); !errors.Is(err, course.ErrInvalidMDXCatalog) {
		t.Fatalf("missing catalog error = %v", err)
	}
	if _, err := generator.GenerateModuleQuiz(t.Context(), contract.QuizInput{QuestionRange: course.QuestionRange{Min: 1, Max: 2}}); !errors.Is(err, ErrMissingPromptInput) {
		t.Fatalf("quiz without lesson error = %v", err)
	}
	if len(*requests) != 0 {
		t.Fatalf("model called %d times", len(*requests))
	}
}

func TestInvalidModelJSONIsRetryable(t *testing.T) {
	generator := NewGenerator(testProvider(func(context.Context, StructuredRequest) (json.RawMessage, error) {
		return json.RawMessage(`{"modules":`), nil
	}), allPrompts)
	_, err := generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{Brief: brieftest.ConfirmedBrief()})
	assertInvalidOutput(t, err, true)
}

func assertInvalidOutput(t *testing.T, err error, retryable bool) {
	t.Helper()
	var classified interface {
		ErrorCode() string
		Retryable() bool
	}
	if !errors.Is(err, ErrInvalidModelOutput) || !errors.As(err, &classified) ||
		classified.Retryable() != retryable || classified.ErrorCode() != "invalid_model_output" {
		t.Fatalf("error = %v, want invalid_model_output with retryable=%t", err, retryable)
	}
}

func TestBriefQuestionnaireDecisions(t *testing.T) {
	incomplete := briefFields()
	incomplete["currentLevel"], incomplete["goals"] = "unknown", []string{}
	outOfScope := briefResponse(requirements.AnalysisDecisionOutOfScope, incomplete)
	outOfScope["outOfScopeReason"] = "La cuisine n'est pas une formation informatique."
	openQuestion := levelQuestion()
	openQuestion.Type = "open"
	for _, test := range []struct {
		name     string
		response map[string]any
		valid    bool
	}{
		{"questions with a draft", briefResponse(requirements.AnalysisDecisionAskQuestions, incomplete, levelQuestion()), true},
		{"complete brief", briefResponse(requirements.AnalysisDecisionReadyForConfirmation, briefFields()), true},
		{"out of scope", outOfScope, true},
		{"incomplete brief without question", briefResponse(requirements.AnalysisDecisionReadyForConfirmation, incomplete), false},
		{"complete brief with a question", briefResponse(requirements.AnalysisDecisionReadyForConfirmation, briefFields(), levelQuestion()), false},
		{"no question", briefResponse(requirements.AnalysisDecisionAskQuestions, incomplete), false},
		{"open question", briefResponse(requirements.AnalysisDecisionAskQuestions, incomplete, openQuestion), false},
		{"out of scope without reason", briefResponse(requirements.AnalysisDecisionOutOfScope, incomplete), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			generator, _ := scripted(t, test.response)
			output, err := generator.ProposeBriefQuestionnaire(t.Context(), contract.BriefQuestionnaireInput{InitialUserPrompt: "Linux", Policy: policy()})
			if !test.valid {
				assertInvalidOutput(t, err, true)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if (output.Questionnaire != nil) != (output.Decision == requirements.AnalysisDecisionAskQuestions) {
				t.Fatalf("output = %+v", output)
			}
		})
	}
}

func TestFinalizeBriefAppliesTheAnswers(t *testing.T) {
	input := contract.BriefFinalizeInput{InitialUserPrompt: "Linux",
		Questionnaire: requirements.Questionnaire{Questions: []requirements.QuestionnaireQuestion{levelQuestion()}},
		Answers:       []requirements.QuestionnaireAnswer{{QuestionID: "level", SelectedValues: []string{"beginner"}}}}
	generator, _ := scripted(t, briefResponse(requirements.AnalysisDecisionReadyForConfirmation, briefFields()))
	output, err := generator.FinalizeBrief(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(output.Deductions, func(d brief.FieldDeduction) bool {
		return d.FieldPath == "currentLevel" && d.Source == brief.BriefFieldSourceClarification
	}) {
		t.Fatalf("deductions = %+v, want the answer as origin of the level", output.Deductions)
	}

	ignored := briefFields()
	ignored["currentLevel"] = "intermediate"
	generator, _ = scripted(t, briefResponse(requirements.AnalysisDecisionReadyForConfirmation, ignored))
	_, err = generator.FinalizeBrief(t.Context(), input)
	assertInvalidOutput(t, err, true)

	generator, _ = scripted(t, briefResponse(requirements.AnalysisDecisionAskQuestions, briefFields()))
	_, err = generator.FinalizeBrief(t.Context(), input)
	assertInvalidOutput(t, err, true)
}

func quizInput(modules ...int) contract.QuizInput {
	input := contract.QuizInput{QuestionRange: course.QuestionRange{Min: 2, Max: 3}}
	for index, lessons := range modules {
		module := contract.QuizModule{Order: index + 1, Title: "Module"}
		for lesson := range lessons {
			module.Lessons = append(module.Lessons, contract.QuizLesson{ID: uuid.New(), Order: lesson + 1, Title: "Leçon"})
		}
		input.Modules = append(input.Modules, module)
	}
	return input
}

func sourcedQuestions(refs ...string) map[string]any {
	questions := []any{}
	for _, ref := range refs {
		questions = append(questions, map[string]any{"sourceLesson": ref, "type": "true_false", "question": "Question " + ref + strings.Repeat("?", len(questions)),
			"options": []any{map[string]any{"id": "a", "text": "Vrai"}, map[string]any{"id": "b", "text": "Faux"}},
			"answer":  []string{"a"}, "explanation": "Parce que."})
	}
	return map[string]any{"questions": questions}
}

func TestQuizQuestionsReferToTheLessonsOfTheCourse(t *testing.T) {
	input := quizInput(1, 2)
	generator, requests := scripted(t, sourcedQuestions("M2L2", "M1L1"))
	output, err := generator.GenerateCourseQuiz(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if got := *output.Quiz.Questions[0].SourceLessonID; got != input.Modules[1].Lessons[1].ID {
		t.Fatalf("source lesson = %s", got)
	}
	if strings.Contains(string((*requests)[0].Input), input.Modules[0].Lessons[0].ID.String()) {
		t.Fatal("the model received a lesson identifier")
	}

	generator, _ = scripted(t, sourcedQuestions("M2L1", "M2L2"))
	_, err = generator.GenerateCourseQuiz(t.Context(), input)
	assertInvalidOutput(t, err, true) // the first module has no question

	generator, _ = scripted(t, sourcedQuestions("M1L1", "M9L9"))
	_, err = generator.GenerateCourseQuiz(t.Context(), input)
	assertInvalidOutput(t, err, true)

	generator, _ = scripted(t, sourcedQuestions("M1L1", "M1L1"))
	_, err = generator.GenerateModuleQuiz(t.Context(), quizInput(2))
	assertInvalidOutput(t, err, true) // the second lesson has no question
}

func TestSchemasAreStrictAndBounded(t *testing.T) {
	schemas := map[string]map[string]any{
		"questionnaire": briefQuestionnaireSchema(policy()), "finalize": briefFinalizeSchema(), "architecture": architectureSchema(),
		"lessons": lessonPlanSchema(), "content": lessonContentSchema(course.QuestionRange{Min: 3, Max: 5}),
		"quiz": quizSchema(course.QuestionRange{Min: 8, Max: 12}, []string{"M1L1"}),
	}
	for name, schema := range schemas {
		assertStrict(t, name, schema)
		if _, err := json.Marshal(schema); err != nil {
			t.Fatal(err)
		}
	}
	questions := property(schemas["questionnaire"], "questions")
	question := questions["items"].(map[string]any)
	if questions["maxItems"] != 16 || property(question, "options")["maxItems"] != 5 || property(question, "targetFields")["maxItems"] != 1 {
		t.Fatalf("questionnaire bounds are missing: %v", questions)
	}
	if _, exists := schemas["finalize"]["properties"].(map[string]any)["questions"]; exists {
		t.Fatal("the finalization can ask questions")
	}
	lesson := property(property(schemas["content"], "quiz"), "questions")
	if lesson["minItems"] != 3 || lesson["maxItems"] != 5 {
		t.Fatalf("lesson quiz bounds = %v", lesson)
	}
	source := property(property(schemas["quiz"], "questions")["items"].(map[string]any), "sourceLesson")
	if !slices.Equal(source["enum"].([]string), []string{"M1L1"}) {
		t.Fatalf("source lesson = %v", source)
	}
}

// assertStrict checks that every object lists all its properties and that every
// property has a name, as strict structured outputs require.
func assertStrict(t *testing.T, path string, schema map[string]any) {
	t.Helper()
	if properties, isObject := schema["properties"].(map[string]any); isObject {
		required := schema["required"].([]string)
		if schema["additionalProperties"] != false || len(required) != len(properties) {
			t.Fatalf("%s is not strict", path)
		}
		for name, child := range properties {
			if name == "" || name == "-" || !slices.Contains(required, name) {
				t.Fatalf("%s has an unexpected property %q", path, name)
			}
			assertStrict(t, path+"."+name, child.(map[string]any))
		}
	}
	if items, isArray := schema["items"].(map[string]any); isArray {
		assertStrict(t, path+"[]", items)
	}
	for _, option := range slices.Concat([]any{}, anySlice(schema["anyOf"])) {
		assertStrict(t, path+"?", option.(map[string]any))
	}
}

func anySlice(value any) []any {
	items, _ := value.([]any)
	return items
}
