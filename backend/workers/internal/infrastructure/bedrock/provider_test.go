package bedrock

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/domaintest"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/mockllm"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/prompts"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/google/uuid"
)

func TestCourseGeneratorCallsBedrockWithFourStructuredSchemas(t *testing.T) {
	t.Parallel()

	const modelID = "us.test.model"
	promptStore, err := prompts.Load("../../../prompts")
	if err != nil {
		t.Fatal(err)
	}
	promptNames := map[string]string{
		courseai.AnalysisSchemaName: "analysis", courseai.ArchitectureSchemaName: "architecture",
		courseai.LessonPlanSchemaName: "lessons", courseai.LessonContentSchemaName: "lesson-content",
	}
	requests := map[string]int{}
	client := bedrockruntime.New(bedrockruntime.Options{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""),
		Retryer:     aws.NopRetryer{},
		HTTPClient: httpClientFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost || r.URL.Path != "/model/"+modelID+"/converse" {
				t.Fatalf("unexpected Bedrock request %s %s", r.Method, r.URL.Path)
			}
			var body struct {
				System   []struct{ Text string }
				Messages []struct {
					Role    string
					Content []struct{ Text string }
				}
				InferenceConfig struct{ MaxTokens int32 }
				OutputConfig    struct {
					TextFormat struct {
						Type      string
						Structure struct{ JSONSchema struct{ Name, Schema string } }
					}
				}
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			format := body.OutputConfig.TextFormat
			schema := format.Structure.JSONSchema
			prompt, ok := promptStore.Get(promptNames[schema.Name])
			if schema.Name == courseai.AnalysisSchemaName {
				prompt += "\n\n" + analysisNullInstructions
			}
			if !ok || len(body.System) != 1 || body.System[0].Text != prompt ||
				format.Type != "json_schema" || body.InferenceConfig.MaxTokens != 12000 {
				t.Fatalf("invalid Converse options for %q", schema.Name)
			}
			if len(body.Messages) != 1 || len(body.Messages[0].Content) != 1 || body.Messages[0].Role != "user" {
				t.Fatal("expected one user message with the serialized input")
			}
			input := json.RawMessage(body.Messages[0].Content[0].Text)
			if !json.Valid(input) {
				t.Fatal("expected JSON input")
			}
			var wireSchema map[string]any
			if err := json.Unmarshal([]byte(schema.Schema), &wireSchema); err != nil {
				t.Fatal(err)
			}
			if unions := checkWireSchema(t, wireSchema); unions > 16 {
				t.Errorf("schema %q has %d union-typed nodes", schema.Name, unions)
			}
			requests[schema.Name]++

			raw, err := (mockllm.Provider{}).GenerateStructured(r.Context(), courseai.StructuredRequest{SchemaName: schema.Name, Input: input})
			if err != nil {
				t.Fatal(err)
			}
			if schema.Name == courseai.AnalysisSchemaName {
				// Exercise the nullable encoding of real DTO fields using the course fixture.
				text := strings.Replace(string(raw), `"warningMessage":null`, `"warningMessage":""`, 1)
				raw = json.RawMessage(strings.Replace(text, `"deadline":null`, `"deadline":""`, 1))
			}
			result, err := json.Marshal(map[string]any{
				"output":     map[string]any{"message": map[string]any{"role": "assistant", "content": []map[string]string{{"text": string(raw)}}}},
				"stopReason": "end_turn", "usage": map[string]int{"inputTokens": 1, "outputTokens": 1, "totalTokens": 2},
				"metrics": map[string]int{"latencyMs": 1},
			})
			if err != nil {
				t.Fatal(err)
			}
			return jsonResponse(http.StatusOK, string(result)), nil
		}),
	})
	generator := courseai.NewGenerator(&Provider{client: client, modelID: modelID, maxOutputTokens: 12000}, promptStore)
	policy := domain.DefaultQuestionnairePolicy()
	policy.UnlimitedCollection = false
	session, err := domain.NewRequirementsSession(uuid.New(), uuid.New(), policy, time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	analysis, err := generator.AnalyzeRequirements(ctx, contract.RequirementsAnalysisInput{InitialUserPrompt: "Terminal Linux", Session: session})
	if err != nil || analysis.Decision != domain.AnalysisDecisionAskQuestions || analysis.Questionnaire == nil ||
		analysis.WarningMessage != nil || analysis.Update.DraftBrief.Schedule.Deadline != nil {
		t.Fatalf("unexpected analysis decision or nullable fields: %v", err)
	}
	brief := analysis.Update.DraftBrief
	brief.CurrentLevel = domain.LevelBeginner
	confirmed := domaintest.ConfirmedBrief()
	brief.ConfirmedAt, brief.Resolution.ConfirmedByUser = confirmed.ConfirmedAt, true
	architecture, err := generator.GenerateArchitecture(ctx, contract.ArchitectureInput{RequestID: session.RequestID, Brief: brief})
	if err != nil || len(architecture.Course.Modules) != 1 {
		t.Fatalf("expected one module: %v", err)
	}
	module := architecture.Course.Modules[0]
	module.ID = uuid.New()
	plan, err := generator.GenerateLessonPlan(ctx, contract.LessonPlanInput{Course: architecture.Course, Module: module})
	if err != nil || len(plan.Lessons) != 2 {
		t.Fatalf("expected two planned lessons: %v", err)
	}
	lesson := plan.Lessons[1]
	lesson.ID = uuid.New()
	content, err := generator.GenerateLessonContent(ctx, contract.LessonContentInput{Course: architecture.Course, Module: module, Lesson: lesson})
	if err != nil || len(content.Exercises) != 1 || len(content.Quizzes) != 1 {
		t.Fatalf("expected one exercise and one quiz: %v", err)
	}
	for name := range promptNames {
		if requests[name] != 1 {
			t.Errorf("schema %q sent %d times, want one", name, requests[name])
		}
	}
}

func TestNewUsesAWSRegionWithoutConfiguredEndpointOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_DEFAULT_PROFILE", "")
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "eu-west-1")
	t.Setenv("AWS_ENDPOINT_URL", "https://127.0.0.1:9297")
	t.Setenv("AWS_ENDPOINT_URL_BEDROCK_RUNTIME", "https://127.0.0.1:9298")

	provider, err := New(t.Context(), config.BedrockConfig{ModelID: "test-model", MaxOutputTokens: 12000})
	if err != nil {
		t.Fatal(err)
	}
	options := provider.client.Options()
	if options.Region != "eu-west-1" || options.BaseEndpoint != nil || options.Retryer.MaxAttempts() != 1 {
		t.Fatalf("unexpected AWS SDK settings: region=%q endpoint=%v attempts=%d", options.Region, options.BaseEndpoint, options.Retryer.MaxAttempts())
	}
}

func TestRestoreAnalysisEnforcesArrayBound(t *testing.T) {
	t.Parallel()

	schema := map[string]any{
		"properties": map[string]any{"targetFields": map[string]any{"type": "array", "minItems": 1, "maxItems": 1}},
	}
	wire := analysisWireSchema(schema)
	wireFields := wire["properties"].(map[string]any)["targetFields"].(map[string]any)
	originalFields := schema["properties"].(map[string]any)["targetFields"].(map[string]any)
	if _, hasMax := wireFields["maxItems"]; hasMax || wireFields["minItems"] != 1 || originalFields["maxItems"] != 1 {
		t.Fatal("wire schema should retain minItems without modifying the original bound")
	}
	_, err := restoreAnalysisJSON(schema, json.RawMessage(`{"targetFields":["currentLevel","targetLevel"]}`))
	if !errors.Is(err, courseai.ErrInvalidModelOutput) {
		t.Fatalf("restoreAnalysisJSON() error = %v, want invalid model output", err)
	}
}

type httpClientFunc func(*http.Request) (*http.Response, error)

func (f httpClientFunc) Do(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func checkWireSchema(t *testing.T, value any) int {
	t.Helper()
	unions := 0
	switch node := value.(type) {
	case map[string]any:
		if _, ok := node["maxItems"]; ok {
			t.Error("Bedrock schema contains maxItems")
		}
		if node["type"] == "object" {
			properties, _ := node["properties"].(map[string]any)
			required, _ := node["required"].([]any)
			if node["additionalProperties"] != false || len(required) != len(properties) {
				t.Error("Bedrock schema object must be closed and all fields required")
			}
		}
		_, typeArray := node["type"].([]any)
		if typeArray || node["anyOf"] != nil {
			unions++
		}
		for _, child := range node {
			unions += checkWireSchema(t, child)
		}
	case []any:
		for _, child := range node {
			unions += checkWireSchema(t, child)
		}
	}
	return unions
}
