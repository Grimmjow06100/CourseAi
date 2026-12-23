package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements/requirementstest"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief/brieftest"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/errtrace"
	"github.com/google/uuid"
	openaisdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func TestCourseAIGeneratorCallsStructuredResponsesAPI(t *testing.T) {
	t.Parallel()

	outputs := map[string]string{
		"analysis prompt":     `{"decision":"out_of_scope","proposedChanges":[],"fieldsToClarify":[],"outOfScopeReason":"test","warningMessage":null,"update":{"draftBrief":{},"missingRequiredFields":[],"assumptions":[],"conflicts":[]},"questionnaire":null}`,
		"architecture prompt": `{"title":"Linux","synopsis":"Course","targetAudience":"Developers","prerequisites":[],"goals":["Administer"],"acquiredSkills":["Shell"],"modules":[{"order":1,"title":"Basics","description":"Commands","keyLearningPoints":["shell"]}],"finalProject":{"title":"Server","description":"Deploy","constraints":[]}}`,
		"lessons prompt":      `{"moduleOrder":1,"moduleTitle":"Basics","lessons":[{"order":1,"title":"Filesystem","type":"theory","estimatedDuration":20,"learningGoal":"Navigate","requiresDiagram":false,"technicalKeywords":["ls"]}]}`,
		"content prompt":      `{"contentMarkdown":"# Filesystem","exercises":[],"quizzes":[]}`,
	}
	schemas := map[string]string{
		"analysis prompt": courseai.AnalysisSchemaName, "architecture prompt": courseai.ArchitectureSchemaName,
		"lessons prompt": courseai.LessonPlanSchemaName, "content prompt": courseai.LessonContentSchemaName,
	}
	var mutex sync.Mutex
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/responses") {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body struct {
			Instructions    string `json:"instructions"`
			Input           string `json:"input"`
			Model           string `json:"model"`
			Store           *bool  `json:"store"`
			MaxOutputTokens int64  `json:"max_output_tokens"`
			PromptCacheKey  string `json:"prompt_cache_key"`
			Text            struct {
				Format struct {
					Type   string `json:"type"`
					Strict bool   `json:"strict"`
					Name   string `json:"name"`
				} `json:"format"`
			} `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		output, ok := outputs[body.Instructions]
		if !ok {
			t.Errorf("unknown instructions: %q", body.Instructions)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Store == nil || *body.Store || body.Text.Format.Type != "json_schema" || !body.Text.Format.Strict || body.Text.Format.Name != schemas[body.Instructions] {
			t.Errorf("unexpected structured output options: %+v", body.Text.Format)
		}
		if body.Model != "test-model" || body.MaxOutputTokens != 500 || !json.Valid([]byte(body.Input)) ||
			!strings.HasPrefix(body.PromptCacheKey, "course-ai:test-model:") || !strings.HasSuffix(body.PromptCacheKey, ":v1") {
			t.Error("model, token budget, JSON input or cache key changed")
		}
		mutex.Lock()
		requests++
		mutex.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "resp_test", "object": "response", "created_at": 1, "status": "completed", "model": "test-model",
			"output": []any{map[string]any{
				"id": "msg_test", "type": "message", "status": "completed", "role": "assistant",
				"content": []any{map[string]any{"type": "output_text", "text": output, "annotations": []any{}}},
			}},
		})
	}))
	defer server.Close()

	client := openaisdk.NewClient(
		option.WithAPIKey("test-key"), option.WithBaseURL(server.URL), option.WithMaxRetries(0),
	)
	prompts := testPromptStore{values: map[string]string{
		"analysis": "analysis prompt", "architecture": "architecture prompt",
		"lessons": "lessons prompt", "lesson-content": "content prompt",
	}}
	provider := NewProvider(&client, Config{Model: "test-model", MaxOutputTokens: 500})
	generator := courseai.NewGenerator(provider, prompts)
	ctx := context.Background()

	session := requirementstest.Session(time.Now())
	analysis, err := generator.AnalyzeRequirements(ctx, contract.RequirementsAnalysisInput{InitialUserPrompt: "Linux", Session: session})
	if err != nil || analysis.Decision != requirements.AnalysisDecisionOutOfScope {
		t.Fatalf("AnalyzeRequirements() = %+v, %v", analysis, err)
	}
	architecture, err := generator.GenerateArchitecture(ctx, contract.ArchitectureInput{RequestID: uuid.New(), Brief: confirmedLinuxBrief()})
	if err != nil || len(architecture.Course.Modules) != 1 {
		t.Fatalf("GenerateArchitecture() = %+v, %v", architecture, err)
	}
	module := architecture.Course.Modules[0]
	module.ID = uuid.New()
	lessons, err := generator.GenerateLessonPlan(ctx, contract.LessonPlanInput{Course: architecture.Course, Module: module})
	if err != nil || len(lessons.Lessons) != 1 {
		t.Fatalf("GenerateLessonPlan() = %+v, %v", lessons, err)
	}
	lesson := lessons.Lessons[0]
	lesson.ID = uuid.New()
	lesson.ModuleID = module.ID
	content, err := generator.GenerateLessonContent(ctx, contract.LessonContentInput{Course: architecture.Course, Module: module, Lesson: lesson})
	if err != nil || content.ContentMarkdown != "# Filesystem" || content.Lesson.ContentMarkdown == nil {
		t.Fatalf("GenerateLessonContent() = %+v, %v", content, err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if requests != 4 {
		t.Fatalf("OpenAI requests = %d, want 4", requests)
	}
}

func TestProviderRequiresClient(t *testing.T) {
	t.Parallel()

	provider := NewProvider(nil, Config{})
	if _, err := provider.GenerateStructured(t.Context(), courseai.StructuredRequest{}); !errors.Is(err, ErrMissingClient) || errtrace.Stack(err) == "" {
		t.Fatalf("missing client error = %v", err)
	}
}

type testPromptStore struct{ values map[string]string }

func (s testPromptStore) Get(name string) (string, bool) {
	value, ok := s.values[name]
	return value, ok
}

func confirmedLinuxBrief() brief.TargetBrief {
	confirmed := brieftest.ConfirmedBrief()
	confirmed.Title, confirmed.Synopsis, confirmed.Language = "Linux", "Course", brief.CourseLanguageEN
	confirmed.TargetLevel, confirmed.Goals = brief.LevelAdvanced, []string{"Administer"}
	return confirmed
}
