package mockllm

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
)

// Provider returns deterministic Linux training fixtures for local generation.
// The persisted prompt input determines the response on each call.
type Provider struct{}

var _ courseai.LLMProvider = Provider{}

//go:embed fixtures/brief.json
var briefJSON []byte

//go:embed fixtures/questions.json
var questionsJSON []byte

//go:embed fixtures/architecture.json
var architectureJSON []byte

//go:embed fixtures/lesson-plan.json
var lessonPlanJSON []byte

//go:embed fixtures/lesson-content.json
var lessonContentJSON []byte

//go:embed fixtures/lesson-content.mdx
var lessonContentMDX string

const (
	levelQuestionID   = "mock-current-level"
	contextQuestionID = "mock-work-context"
	// completePrompt in a request skips the questionnaire, like a precise prompt.
	completePrompt = "sans question"
)

func (Provider) GenerateStructured(ctx context.Context, request courseai.StructuredRequest) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch request.SchemaName {
	case courseai.BriefQuestionnaireSchemaName:
		return briefQuestionnaire(request.Input)
	case courseai.BriefFinalizeSchemaName:
		return briefFinalize(request.Input)
	case courseai.ArchitectureSchemaName:
		return architectureJSON, nil
	case courseai.LessonPlanSchemaName:
		return lessonPlanJSON, nil
	case courseai.LessonContentSchemaName:
		return lessonContent()
	case courseai.ModuleQuizSchemaName, courseai.CourseQuizSchemaName:
		return quiz(request.Input)
	default:
		return nil, fmt.Errorf("mock LLM does not provide schema %q", request.SchemaName)
	}
}

func fixture(content []byte) (map[string]any, error) {
	var value map[string]any
	if err := json.Unmarshal(content, &value); err != nil {
		return nil, fmt.Errorf("decode mock fixture: %w", err)
	}
	return value, nil
}

func briefResponse(decision requirements.AnalysisDecision, target map[string]any, deductions, assumptions []any) map[string]any {
	return map[string]any{"decision": decision, "outOfScopeReason": nil, "warningMessage": nil, "brief": target,
		"deductions": deductions, "assumptions": assumptions, "conflicts": []any{}}
}

func deduction(field string, source brief.BriefFieldSource) map[string]any {
	return map[string]any{"fieldPath": field, "source": source, "confidence": brief.BriefConfidenceHigh, "reason": "Réponse de démonstration."}
}

func briefQuestionnaire(input json.RawMessage) (json.RawMessage, error) {
	var request struct {
		InitialUserPrompt string `json:"initialUserPrompt"`
	}
	if err := json.Unmarshal(input, &request); err != nil {
		return nil, fmt.Errorf("decode mock brief input: %w", err)
	}
	target, err := fixture(briefJSON)
	if err != nil {
		return nil, err
	}
	decision, questions := requirements.AnalysisDecisionReadyForConfirmation, json.RawMessage("[]")
	if !strings.Contains(strings.ToLower(request.InitialUserPrompt), completePrompt) {
		target["currentLevel"] = brief.LevelUnknown
		decision, questions = requirements.AnalysisDecisionAskQuestions, questionsJSON
	}
	response := briefResponse(decision, target, []any{deduction("subject", brief.BriefFieldSourceExplicit),
		deduction("language", brief.BriefFieldSourceInferred)}, []any{})
	response["questions"] = questions
	return json.Marshal(response)
}

func briefFinalize(input json.RawMessage) (json.RawMessage, error) {
	var request struct {
		Answers []requirements.QuestionnaireAnswer `json:"answers"`
	}
	if err := json.Unmarshal(input, &request); err != nil {
		return nil, fmt.Errorf("decode mock answers: %w", err)
	}
	target, err := fixture(briefJSON)
	if err != nil {
		return nil, err
	}
	assumptions := []any{}
	for _, answer := range request.Answers {
		switch {
		case answer.QuestionID == levelQuestionID && answer.IsNeutral():
			assumptions = append(assumptions, map[string]any{"field": "currentLevel", "value": "Débutant",
				"reason": "Tu ne connais pas ton niveau : la formation part des bases."})
		case answer.QuestionID == levelQuestionID && len(answer.SelectedValues) == 1:
			target["currentLevel"] = answer.SelectedValues[0]
		case answer.QuestionID == contextQuestionID && answer.Boolean != nil && *answer.Boolean:
			target["learner"].(map[string]any)["context"] = "Usage professionnel du terminal"
		}
	}
	return json.Marshal(briefResponse(requirements.AnalysisDecisionReadyForConfirmation, target,
		[]any{deduction("subject", brief.BriefFieldSourceExplicit), deduction("language", brief.BriefFieldSourceInferred)}, assumptions))
}

func lessonContent() (json.RawMessage, error) {
	response, err := fixture(lessonContentJSON)
	if err != nil {
		return nil, err
	}
	response["contentMdx"] = lessonContentMDX
	return json.Marshal(response)
}

// quiz asks as many questions as required and spreads them over the lessons.
func quiz(input json.RawMessage) (json.RawMessage, error) {
	var request struct {
		Modules []struct {
			Lessons []struct {
				Ref   string `json:"ref"`
				Title string `json:"title"`
			} `json:"lessons"`
		} `json:"modules"`
		QuestionRange struct {
			Min int `json:"min"`
		} `json:"questionRange"`
	}
	if err := json.Unmarshal(input, &request); err != nil {
		return nil, fmt.Errorf("decode mock quiz input: %w", err)
	}
	questions := []any{}
	for turn := 1; len(questions) < request.QuestionRange.Min; turn++ {
		before := len(questions)
		for _, module := range request.Modules {
			for _, lesson := range module.Lessons {
				questions = append(questions, map[string]any{
					"sourceLesson": lesson.Ref, "type": "true_false",
					"question": fmt.Sprintf("Affirmation %d : la leçon « %s » (%s) utilise le terminal.", turn, lesson.Title, lesson.Ref),
					"options":  []any{map[string]string{"id": "true", "text": "Vrai"}, map[string]string{"id": "false", "text": "Faux"}},
					"answer":   []string{"true"}, "explanation": "Toutes les commandes de cette leçon se lancent dans le terminal.",
				})
			}
		}
		if len(questions) == before {
			return nil, fmt.Errorf("mock quiz has no lesson")
		}
	}
	return json.Marshal(map[string]any{"questions": questions[:request.QuestionRange.Min]})
}
