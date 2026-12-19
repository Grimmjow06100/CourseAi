package courseai

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/domaintest"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/errtrace"
	"github.com/google/uuid"
)

func TestCourseAIGeneratorValidatesInputsAndDependencies(t *testing.T) {
	t.Parallel()

	generator := NewGenerator(nil, nil)
	if _, err := generator.AnalyzeRequirements(context.Background(), contract.RequirementsAnalysisInput{}); !errors.Is(err, ErrMissingPromptInput) {
		t.Fatalf("blank analysis error = %v", err)
	}
	session, err := domain.NewRequirementsSession(uuid.New(), uuid.New(), domain.DefaultQuestionnairePolicy(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := generator.AnalyzeRequirements(context.Background(), contract.RequirementsAnalysisInput{InitialUserPrompt: "Linux", Session: session}); !errors.Is(err, ErrMissingProvider) {
		t.Fatalf("analysis dependency error = %v", err)
	}
	if _, err := generator.GenerateArchitecture(context.Background(), contract.ArchitectureInput{Brief: domaintest.ConfirmedBrief()}); !errors.Is(err, ErrMissingProvider) {
		t.Fatalf("architecture dependency error = %v", err)
	}
	if _, err := generator.GenerateLessonPlan(context.Background(), contract.LessonPlanInput{}); !errors.Is(err, ErrMissingProvider) {
		t.Fatalf("lesson plan dependency error = %v", err)
	}
	if _, err := generator.GenerateLessonContent(context.Background(), contract.LessonContentInput{}); !errors.Is(err, ErrMissingProvider) {
		t.Fatalf("lesson content dependency error = %v", err)
	}
}

type testPrompts map[string]string

func (s testPrompts) Get(name string) (string, bool) {
	prompt, ok := s[name]
	return prompt, ok
}

type testProvider func(context.Context, StructuredRequest) (json.RawMessage, error)

func (f testProvider) GenerateStructured(ctx context.Context, request StructuredRequest) (json.RawMessage, error) {
	return f(ctx, request)
}

func TestGeneratorRequiresPromptBeforeInvokingProvider(t *testing.T) {
	t.Parallel()

	provider := testProvider(func(context.Context, StructuredRequest) (json.RawMessage, error) {
		t.Fatal("provider invoked with missing prompts")
		return nil, nil
	})
	for _, test := range []struct {
		prompts PromptSource
		want    error
	}{
		{nil, ErrMissingPromptStore},
		{testPrompts{"architecture": " "}, ErrPromptNotFound},
	} {
		generator := NewGenerator(provider, test.prompts)
		_, err := generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{Brief: domaintest.ConfirmedBrief()})
		if !errors.Is(err, test.want) || errtrace.Stack(err) == "" {
			t.Fatalf("prompt error = %v, want %v", err, test.want)
		}
	}
}

func TestGeneratorClassifiesInvalidModelJSONForWorkerRetry(t *testing.T) {
	t.Parallel()

	provider := testProvider(func(context.Context, StructuredRequest) (json.RawMessage, error) {
		return json.RawMessage(`{"modules":`), nil
	})
	generator := NewGenerator(provider, testPrompts{"architecture": "draft a course"})
	_, err := generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{Brief: domaintest.ConfirmedBrief()})
	var retryable interface {
		ErrorCode() string
		Retryable() bool
	}
	if !errors.Is(err, ErrInvalidModelOutput) || !errors.As(err, &retryable) ||
		!retryable.Retryable() || retryable.ErrorCode() != "invalid_model_output" {
		t.Fatalf("unexpected model error classification: %v", err)
	}
}
