//go:build integration

package postgresintegration_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/application/services"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/mockllm"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/postgres"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/prompts"
	"github.com/Grimmjow06100/course-ai/backend/tests/testkit"
	"github.com/google/uuid"
)

func TestMockLLMCompletesGenerationWithPersistedAnswers(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
	ctx = contract.ContextWithPrincipal(ctx, contract.Principal{UserID: "user_mock_llm_" + uuid.NewString()})
	promptStore, err := prompts.Load(filepath.Join("..", "..", "..", "prompts"))
	if err != nil {
		t.Fatal(err)
	}

	uow := postgres.NewUnitOfWork(pool)
	api := services.NewGenerationRequestService(uow, consistencyClock{}, services.CourseGeneratorConfig{})
	queue := postgres.NewGenerationJobRepository(pool)
	newExecutor := func() *services.GenerationJobExecutor {
		generator := courseai.NewGenerator(mockllm.Provider{}, promptStore)
		return services.NewGenerationJobExecutor(services.NewCourseGeneratorService(generator, uow, consistencyClock{}, services.CourseGeneratorConfig{}))
	}
	started, err := api.StartFullCourseGeneration(ctx, contract.StartGenerationParams{Prompt: "Découvrir le terminal Linux"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanup, "DELETE FROM generation_requests WHERE id=$1", started.RequestID); err != nil {
			t.Error(err)
		}
	})

	executor := newExecutor()
	executeNext := func() domain.GenerationJob {
		t.Helper()
		job, err := queue.ClaimNext(ctx, "mock-llm-worker", time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if job.RequestID != started.RequestID {
			t.Fatalf("claimed job for another request: %s", job.RequestID)
		}
		if err := executor.Execute(ctx, job.GenerationJob); err != nil {
			t.Fatalf("execute %s: %v", job.Kind, err)
		}
		claim, err := job.Claim()
		if err != nil {
			t.Fatal(err)
		}
		if err := queue.Complete(ctx, claim, time.Now()); err != nil {
			t.Fatalf("complete %s: %v", job.Kind, err)
		}
		return job.GenerationJob
	}
	readStatus := func() contract.GenerationStatus {
		t.Helper()
		status, err := api.GetGenerationStatus(ctx, started.RequestID)
		if err != nil {
			t.Fatal(err)
		}
		return status
	}
	if job := executeNext(); job.ID != started.JobID {
		t.Fatalf("first job = %s, want %s", job.ID, started.JobID)
	}
	waiting := readStatus().Requirements
	questionnaire := waiting.CurrentQuestionnaire
	if waiting.Status != domain.RequirementsAwaitingAnswer || questionnaire == nil || len(questionnaire.Questions) != 1 {
		t.Fatalf("expected a pending mock questionnaire: %+v", waiting)
	}
	answered, err := api.SubmitRequirementsAnswers(ctx, contract.SubmitRequirementsAnswersParams{
		RequestID: started.RequestID, RequirementsVersion: waiting.Version, RoundID: questionnaire.RoundID,
		Answers: []domain.QuestionnaireAnswer{{QuestionID: questionnaire.Questions[0].ID, SelectedValues: []string{"intermediate"}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	executor = newExecutor()
	if job := executeNext(); job.ID != answered.JobID {
		t.Fatalf("resumed job = %s, want %s", job.ID, answered.JobID)
	}
	ready := readStatus().Requirements
	if ready.Status != domain.RequirementsReadyForConfirmation || ready.DraftBrief.CurrentLevel != domain.LevelIntermediate {
		t.Fatalf("expected a brief reflecting the saved answer: %+v", ready)
	}
	confirmed, err := api.ConfirmRequirements(ctx, contract.ConfirmRequirementsParams{
		RequestID: started.RequestID, RequirementsVersion: ready.Version,
	})
	if err != nil {
		t.Fatal(err)
	}
	if job := executeNext(); job.ID != confirmed.JobID {
		t.Fatalf("architecture job = %s, want %s", job.ID, confirmed.JobID)
	}
	for range 8 {
		if readStatus().PipelineStatus == domain.PipelineStatusCompleted {
			break
		}
		executeNext()
	}

	result, err := api.GetGenerationResult(ctx, started.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	course := result.Course
	if course.Status != domain.CourseStatusCompleted || course.CurrentLevel != domain.LevelIntermediate ||
		len(course.Modules) != 1 || len(course.Modules[0].Lessons) != 2 {
		t.Fatalf("unexpected generated course: %+v", course)
	}
	lessons := course.Modules[0].Lessons
	if lessons[0].ContentMarkdown == nil || lessons[1].ContentMarkdown == nil ||
		len(lessons[1].Exercises) != 1 || len(lessons[1].Quizzes) != 1 {
		t.Fatalf("missing generated content or activities: %+v", lessons)
	}
}
