package mockllm

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai/dto"
)

// Provider returns deterministic Linux training fixtures for local generation.
// The persisted prompt input determines the response on each call.
type Provider struct{}

var _ courseai.LLMProvider = Provider{}

//go:embed fixtures/brief.json
var briefJSON string

//go:embed fixtures/architecture.json
var architectureJSON string

//go:embed fixtures/lesson-plan.json
var lessonPlanJSON string

//go:embed fixtures/lesson-content.json
var lessonContentJSON string

const levelQuestionID = "mock-current-level"

const levelQuestionnaireJSON = `{
	"version": 1,
	"questions": [{
		"id": "mock-current-level",
		"targetFields": ["currentLevel"],
		"type": "single_choice",
		"question": "Quel est ton niveau avec le terminal Linux ?",
		"required": true,
		"priority": 1,
		"options": [
			{"value": "beginner", "label": "Je débute"},
			{"value": "intermediate", "label": "J’ai déjà les bases"}
		],
		"dependsOn": null,
		"maxAnswers": 1,
		"maxLength": 0
	}]
}`

func (Provider) GenerateStructured(ctx context.Context, request courseai.StructuredRequest) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch request.SchemaName {
	case courseai.AnalysisSchemaName:
		return analysis(request.Input)
	case courseai.ArchitectureSchemaName:
		return json.RawMessage(architectureJSON), nil
	case courseai.LessonPlanSchemaName:
		return json.RawMessage(lessonPlanJSON), nil
	case courseai.LessonContentSchemaName:
		return lessonContent(request.Input)
	default:
		return nil, fmt.Errorf("mock LLM does not provide schema %q", request.SchemaName)
	}
}

func analysis(input json.RawMessage) (json.RawMessage, error) {
	var request struct {
		Session struct {
			Answers          []requirements.QuestionnaireAnswer
			AskedQuestionIDs []string
		}
	}
	if err := json.Unmarshal(input, &request); err != nil {
		return nil, fmt.Errorf("decode mock analysis input: %w", err)
	}

	level := brief.LevelBeginner
	for _, answer := range request.Session.Answers {
		if answer.QuestionID == levelQuestionID && slices.Contains(answer.SelectedValues, string(brief.LevelIntermediate)) {
			level = brief.LevelIntermediate
		}
	}
	decision := requirements.AnalysisDecisionReadyForConfirmation
	fields := []string{}
	var questionnaire json.RawMessage
	if len(request.Session.Answers) == 0 && !slices.Contains(request.Session.AskedQuestionIDs, levelQuestionID) {
		level = brief.LevelUnknown
		decision = requirements.AnalysisDecisionAskQuestions
		fields = []string{"currentLevel"}
		questionnaire = json.RawMessage(levelQuestionnaireJSON)
	}
	brief := strings.Replace(briefJSON, "{{currentLevel}}", string(level), 1)
	return json.Marshal(map[string]any{
		"decision": decision, "proposedChanges": []any{}, "fieldsToClarify": fields,
		"outOfScopeReason": nil, "warningMessage": nil, "questionnaire": questionnaire,
		"update": map[string]any{
			"draftBrief": json.RawMessage(brief), "missingRequiredFields": fields,
			"assumptions": []any{}, "conflicts": []any{},
		},
	})
}

func lessonContent(input json.RawMessage) (json.RawMessage, error) {
	var request struct {
		Lesson struct{ Type course.LessonType }
	}
	if err := json.Unmarshal(input, &request); err != nil {
		return nil, fmt.Errorf("decode mock lesson input: %w", err)
	}
	lessonType := request.Lesson.Type
	if err := lessonType.Validate(); err != nil {
		return nil, err
	}

	var response dto.LessonContentResponse
	if err := json.Unmarshal([]byte(lessonContentJSON), &response); err != nil {
		return nil, fmt.Errorf("decode mock lesson fixture: %w", err)
	}
	if lessonType != course.LessonTypePractice && lessonType != course.LessonTypeMixed {
		response.Exercises = []dto.ExerciseResponse{}
	}
	if lessonType != course.LessonTypeQuiz && lessonType != course.LessonTypeMixed {
		response.Quizzes = []dto.QuizResponse{}
	}
	return json.Marshal(response)
}
