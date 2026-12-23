package courseai

import (
	"encoding/json"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements/requirementstest"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
)

func TestStructuredOutputSchemasAreStrictJSONObjects(t *testing.T) {
	t.Parallel()

	schemas := map[string]map[string]any{
		"analysis":       analysisSchema(),
		"architecture":   architectureSchema(),
		"lessons":        lessonsSchema(),
		"lesson content": lessonContentSchema(),
	}
	for name, schema := range schemas {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if schema["type"] != "object" || schema["additionalProperties"] != false {
				t.Fatalf("schema is not a strict object: %#v", schema)
			}
			if _, ok := schema["required"].([]string); !ok {
				t.Fatalf("schema required field has unexpected type: %T", schema["required"])
			}
			if _, err := json.Marshal(schema); err != nil {
				t.Fatalf("schema is not JSON serializable: %v", err)
			}
		})
	}
}

func TestAnalysisSchemaLimitsQuestionsToRemainingSessionBudget(t *testing.T) {
	for _, tc := range []struct {
		name  string
		usage requirements.QuestionnaireUsage
		want  int
	}{
		{"first round", requirements.QuestionnaireUsage{}, 4},
		{"seven required questions", requirements.QuestionnaireUsage{FormsGenerated: 2, QuestionsGenerated: 7, RequiredGenerated: 7}, 3},
		{"no forms", requirements.QuestionnaireUsage{FormsGenerated: 3}, 0},
		{"question types exhausted", requirements.QuestionnaireUsage{RequiredGenerated: 8, OptionalGenerated: 2}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := requirementstest.Policy()
			policy.UnlimitedCollection = false
			schema := analysisSchemaForSession(requirements.RequirementsSession{Policy: policy, Usage: tc.usage})
			questionnaire := schema["properties"].(map[string]any)["questionnaire"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
			questions := questionnaire["properties"].(map[string]any)["questions"].(map[string]any)
			if questions["maxItems"] != tc.want {
				t.Fatalf("maxItems = %v, want %d", questions["maxItems"], tc.want)
			}
		})
	}
}

func TestSchemaHelpers(t *testing.T) {
	t.Parallel()

	if arraySchema(stringSchema())["type"] != "array" || boolSchema()["type"] != "boolean" || integerSchema()["type"] != "integer" {
		t.Fatal("primitive schema helper returned the wrong type")
	}
	if nullableStringSchema()["type"] == nil || difficultySchema()["enum"] == nil || enumSchema([]string{"a"})["type"] != "string" {
		t.Fatal("nullable or enum schema helper is malformed")
	}
}

func TestUnlimitedAnalysisSchemaStillRequiresAtomicQuestions(t *testing.T) {
	schema := analysisSchemaForSession(requirements.RequirementsSession{Policy: requirementstest.Policy()})
	questionnaire := schema["properties"].(map[string]any)["questionnaire"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	questions := questionnaire["properties"].(map[string]any)["questions"].(map[string]any)
	if _, bounded := questions["maxItems"]; bounded {
		t.Fatal("unlimited session still has a question count cap")
	}
	fields := questions["items"].(map[string]any)["properties"].(map[string]any)["targetFields"].(map[string]any)
	if fields["minItems"] != 1 || fields["maxItems"] != 1 {
		t.Fatal("generated questions must target exactly one field")
	}
}
