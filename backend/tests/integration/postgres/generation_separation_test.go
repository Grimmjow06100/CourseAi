//go:build integration

package postgresintegration_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/application/services"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/postgres"
	"github.com/Grimmjow06100/course-ai/backend/tests/testkit"
	"github.com/google/uuid"
)

type separatedAnalysisAI struct{ consistencyAI }

func (separatedAnalysisAI) AnalyzeRequirements(context.Context, contract.RequirementsAnalysisInput) (contract.RequirementsAnalysisOutput, error) {
	draft := integrationTargetBrief()
	draft.CurrentLevel = domain.LevelUnknown
	return contract.RequirementsAnalysisOutput{
		Decision: domain.AnalysisDecisionAskQuestions, FieldsToClarify: []domain.BriefFieldPath{"currentLevel"},
		Update: domain.RequirementsUpdate{DraftBrief: draft, MissingRequiredFields: []domain.BriefFieldPath{"currentLevel"}},
		Questionnaire: &domain.QuestionnaireDraft{
			Version: 1,
			Questions: []domain.QuestionnaireQuestion{{
				ID: "current-level", TargetFields: []domain.BriefFieldPath{"currentLevel"},
				Type: domain.QuestionnaireQuestionSingleChoice, Question: "What is your Linux level?", Required: true,
				Options: []domain.QuestionnaireOption{{Value: "beginner", Label: "Beginner"}, {Value: "intermediate", Label: "Intermediate"}},
			}},
			RawOutput: json.RawMessage(`{"questions":[{"id":"current-level"}]}`), PromptVersion: "requirements-v2",
		},
		Raw: json.RawMessage(`{"decision":"ask_questions"}`), PromptVersion: "requirements-v2",
	}, nil
}

func TestSeparateAPIAndWorkerPoolsShareDurableJobs(t *testing.T) {
	ctx, apiPool := testkit.OpenPostgres(t, 30*time.Second)
	workerCtx, workerPool := testkit.OpenPostgres(t, 30*time.Second)
	api := services.NewGenerationRequestService(postgres.NewUnitOfWork(apiPool), consistencyClock{}, services.CourseGeneratorConfig{})
	owner := contract.Principal{UserID: "user_separation_" + uuid.NewString()}
	requestCtx, cancelRequest := context.WithCancel(contract.ContextWithPrincipal(ctx, owner))
	defer cancelRequest()
	params := contract.StartGenerationParams{Prompt: "Teach me Linux", IdempotencyKey: uuid.NewString()}
	started, err := api.StartFullCourseGeneration(requestCtx, params)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := workerPool.Exec(context.Background(), `DELETE FROM generation_requests WHERE id=$1`, started.RequestID); err != nil {
			t.Error(err)
		}
	})
	duplicate, err := api.StartFullCourseGeneration(requestCtx, params)
	if err != nil || duplicate.JobID != started.JobID {
		t.Fatalf("duplicate enqueue: %v", err)
	}
	// The originating HTTP context and API connection pool can disappear before execution.
	cancelRequest()
	apiPool.Close()
	queue := postgres.NewGenerationJobRepository(workerPool)
	job, err := queue.ClaimNext(workerCtx, "separate-worker", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if job.ID != started.JobID {
		t.Fatalf("claimed another job: %s", job.ID)
	}
	generator := services.NewCourseGeneratorService(separatedAnalysisAI{}, postgres.NewUnitOfWork(workerPool), consistencyClock{}, services.CourseGeneratorConfig{})
	if err := services.NewGenerationJobExecutor(generator).Execute(workerCtx, job.GenerationJob); err != nil {
		t.Fatal(err)
	}
	claim, err := job.Claim()
	if err != nil {
		t.Fatal(err)
	}
	if err := queue.Complete(workerCtx, claim, time.Now()); err != nil {
		t.Fatal(err)
	}
	// A restarted API observes the worker's writes without sharing process memory.
	restartCtx, restartedPool := testkit.OpenPostgres(t, 30*time.Second)
	restarted := services.NewGenerationRequestService(postgres.NewUnitOfWork(restartedPool), consistencyClock{}, services.CourseGeneratorConfig{})
	status, err := restarted.GetGenerationStatus(contract.ContextWithPrincipal(restartCtx, owner), started.RequestID)
	if err != nil || status.PipelineStatus != domain.PipelineStatusAwaitingClarification {
		t.Fatalf("persisted status: %+v, %v", status, err)
	}
	other := contract.ContextWithPrincipal(restartCtx, contract.Principal{UserID: "user_someone_else"})
	if _, err := restarted.GetGenerationStatus(other, started.RequestID); !errors.Is(err, contract.ErrGenerationRequestNotFound) {
		t.Fatalf("ownership: %v", err)
	}
	completed, err := queue.FindByID(workerCtx, job.ID)
	if err != nil || completed.Status != domain.GenerationJobStatusCompleted {
		t.Fatalf("completion: %+v, %v", completed, err)
	}
}
