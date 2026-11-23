package openai

import (
	"context"
	"errors"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
	"github.com/google/uuid"
	"time"
)

func TestCourseAIGeneratorValidatesInputsAndDependencies(t *testing.T) {
	t.Parallel()

	generator := NewCourseAIGenerator(nil, nil, Config{Model: "test", MaxOutputTokens: 100})
	if generator.conf.Model != "test" || generator.conf.MaxOutputTokens != 100 {
		t.Fatalf("constructor did not preserve config: %+v", generator.conf)
	}
	if _, err := generator.AnalyzeRequirements(context.Background(), contract.RequirementsAnalysisInput{}); !errors.Is(err, ErrMissingPromptInput) {
		t.Fatalf("blank analysis error = %v", err)
	}
	session, err := domain.NewRequirementsSession(uuid.New(), uuid.New(), domain.DefaultQuestionnairePolicy(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := generator.AnalyzeRequirements(context.Background(), contract.RequirementsAnalysisInput{InitialUserPrompt: "Linux", Session: session}); !errors.Is(err, ErrMissingClient) {
		t.Fatalf("analysis dependency error = %v", err)
	}
	if _, err := generator.GenerateArchitecture(context.Background(), contract.ArchitectureInput{}); !errors.Is(err, ErrMissingClient) {
		t.Fatalf("architecture dependency error = %v", err)
	}
	if _, err := generator.GenerateLessonPlan(context.Background(), contract.LessonPlanInput{}); !errors.Is(err, ErrMissingClient) {
		t.Fatalf("lesson plan dependency error = %v", err)
	}
	if _, err := generator.GenerateLessonContent(context.Background(), contract.LessonContentInput{}); !errors.Is(err, ErrMissingClient) {
		t.Fatalf("lesson content dependency error = %v", err)
	}
}
