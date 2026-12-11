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

type progressiveRequirementsAI struct{ consistencyAI }

func (progressiveRequirementsAI) AnalyzeRequirements(ctx context.Context, input contract.RequirementsAnalysisInput) (contract.RequirementsAnalysisOutput, error) {
	if len(input.Session.Answers) == 0 {
		return (separatedAnalysisAI{}).AnalyzeRequirements(ctx, input)
	}
	return contract.RequirementsAnalysisOutput{Decision: domain.AnalysisDecisionReadyForConfirmation,
		Update: domain.RequirementsUpdate{DraftBrief: integrationTargetBrief()}, Raw: json.RawMessage(`{"decision":"ready_for_confirmation"}`), PromptVersion: "test-requirements"}, nil
}

type requirementsClock struct{ now time.Time }

func (c requirementsClock) Now() time.Time { return c.now }

func TestProgressiveRequirementsAcrossRealClaims(t *testing.T) {
	for _, name := range []string{"acknowledged", "acknowledgement_lost", "acknowledgement_failed"} {
		t.Run(name, func(t *testing.T) {
			ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
			ctx = contract.ContextWithPrincipal(ctx, contract.Principal{UserID: "user_rounds_" + uuid.NewString()})
			uow := postgres.NewUnitOfWork(pool)
			api := services.NewGenerationRequestService(uow, consistencyClock{}, services.CourseGeneratorConfig{})
			executor := services.NewGenerationJobExecutor(services.NewCourseGeneratorService(progressiveRequirementsAI{}, uow, consistencyClock{}, services.CourseGeneratorConfig{}))
			queue := postgres.NewGenerationJobRepository(pool)
			started, err := api.StartFullCourseGeneration(ctx, contract.StartGenerationParams{Prompt: "Learn Linux", IdempotencyKey: uuid.NewString()})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if _, err := pool.Exec(context.Background(), "DELETE FROM generation_requests WHERE id=$1", started.RequestID); err != nil {
					t.Error(err)
				}
			})
			first, err := queue.ClaimNext(ctx, "round-worker", time.Now().Add(time.Minute))
			if err != nil || first.ID != started.JobID {
				t.Fatalf("first claim: %v", err)
			}
			if err := executor.Execute(ctx, first.GenerationJob); err != nil {
				t.Fatal(err)
			}
			claim, err := first.Claim()
			if err != nil {
				t.Fatal(err)
			}
			if name == "acknowledged" {
				if err := queue.Complete(ctx, claim, time.Now()); err != nil {
					t.Fatal(err)
				}
			}
			if name == "acknowledgement_failed" {
				if err := queue.Fail(ctx, claim, errors.New("acknowledgement exhausted"), time.Now()); err != nil {
					t.Fatal(err)
				}
				failed, err := queue.FindByID(ctx, first.ID)
				if err != nil {
					t.Fatal(err)
				}
				if err := executor.HandleTerminalFailure(ctx, failed, errors.New("late failure")); err != nil {
					t.Fatalf("persisted questionnaire poisoned by late failure: %v", err)
				}
			}
			waiting, err := api.GetGenerationStatus(ctx, started.RequestID)
			if err != nil {
				t.Fatal(err)
			}
			if name == "acknowledgement_failed" {
				tracking, err := api.GetGenerationTracking(ctx, started.RequestID)
				if err != nil || len(tracking.Operations) != 1 || tracking.Operations[0].Retryable {
					t.Fatalf("waiting questionnaire offered a retry: %+v %v", tracking, err)
				}
			}
			if name == "acknowledged" {
				blocker, err := api.StartFullCourseGeneration(ctx, contract.StartGenerationParams{Prompt: "Queue capacity blocker"})
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					_, err := pool.Exec(context.Background(), "DELETE FROM generation_requests WHERE id=$1", blocker.RequestID)
					if err != nil {
						t.Error(err)
					}
				})
				limited := services.NewGenerationRequestService(uow, consistencyClock{}, services.CourseGeneratorConfig{MaxPendingJobs: 1})
				_, err = limited.SubmitRequirementsAnswers(ctx, contract.SubmitRequirementsAnswersParams{RequestID: started.RequestID, RequirementsVersion: waiting.Requirements.Version, RoundID: waiting.Requirements.CurrentQuestionnaire.RoundID,
					Answers: []domain.QuestionnaireAnswer{{QuestionID: "current-level", SelectedValues: []string{"beginner"}}}})
				if !errors.Is(err, contract.ErrGenerationQueueSaturated) {
					t.Fatalf("capacity rejection: %v", err)
				}
				unchanged, err := api.GetGenerationStatus(ctx, started.RequestID)
				if err != nil || unchanged.PipelineStatus != domain.PipelineStatusAwaitingClarification || unchanged.Requirements.Version != waiting.Requirements.Version {
					t.Fatalf("capacity rejection consumed answers: %+v %v", unchanged, err)
				}
				previous, err := queue.FindByID(ctx, first.ID)
				if err != nil || !previous.IsCurrent {
					t.Fatalf("capacity rejection retired old analysis: %+v %v", previous, err)
				}
				if _, err := pool.Exec(ctx, "DELETE FROM generation_requests WHERE id=$1", blocker.RequestID); err != nil {
					t.Fatal(err)
				}
			}
			next, err := api.SubmitRequirementsAnswers(ctx, contract.SubmitRequirementsAnswersParams{
				RequestID: started.RequestID, RequirementsVersion: waiting.Requirements.Version, RoundID: waiting.Requirements.CurrentQuestionnaire.RoundID,
				Answers: []domain.QuestionnaireAnswer{{QuestionID: "current-level", SelectedValues: []string{"beginner"}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if next.JobID == first.ID {
				t.Fatal("answer submission returned the previous analysis job")
			}
			if name != "acknowledged" {
				if err := queue.LockClaim(ctx, claim); !errors.Is(err, contract.ErrGenerationJobClaimLost) {
					t.Fatalf("old worker is not fenced: %v", err)
				}
			}
			second, err := queue.ClaimNext(ctx, "round-worker", time.Now().Add(time.Minute))
			if err != nil || second.ID != next.JobID || second.OperationVersion != first.OperationVersion+1 {
				t.Fatalf("next round claim: %+v %v", second, err)
			}
			if err := executor.Execute(ctx, second.GenerationJob); err != nil {
				t.Fatal(err)
			}
			secondClaim, err := second.Claim()
			if err != nil {
				t.Fatal(err)
			}
			if err := queue.Complete(ctx, secondClaim, time.Now()); err != nil {
				t.Fatal(err)
			}
			ready, err := api.GetGenerationStatus(ctx, started.RequestID)
			if err != nil || ready.Requirements.Status != domain.RequirementsReadyForConfirmation {
				t.Fatalf("confirmation state: %+v %v", ready, err)
			}
			params := contract.ConfirmRequirementsParams{RequestID: started.RequestID, RequirementsVersion: ready.Requirements.Version}
			confirmed, err := api.ConfirmRequirements(ctx, params)
			if err != nil {
				t.Fatal(err)
			}
			replay, err := api.ConfirmRequirements(ctx, params)
			if err != nil || confirmed.JobID != replay.JobID {
				t.Fatalf("confirmation replay: %+v %v", replay, err)
			}
		})
	}
}

func TestGenerationRequestRoundTripPreservesInstant(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 20*time.Second)
	for _, offset := range []int{0, 2 * 3600, -5 * 3600} {
		// Rounding this value to milliseconds would put creation after the next update.
		now := time.Date(2026, 10, 14, 10, 0, 0, 999600000, time.FixedZone("test", offset))
		request, err := domain.NewGenerationRequestAt("Linux", "user_clock", now)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, err := pool.Exec(context.Background(), "DELETE FROM generation_requests WHERE id=$1", request.ID)
			if err != nil {
				t.Error(err)
			}
		})
		uow := postgres.NewUnitOfWork(pool)
		err = uow.WithinTx(ctx, func(ctx context.Context, r contract.TransactionalRepositories) error {
			_, err := r.GenerationRequests().SaveGenerationRequest(ctx, request)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := postgres.NewGenerationRequestRepository(pool).FindGenerationRequestByID(ctx, request.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !loaded.CreatedAt.Equal(now) {
			t.Fatalf("instant changed: %s -> %s", now, loaded.CreatedAt)
		}
		if err := loaded.MarkRunning("requirements_analysis", now.Add(100*time.Microsecond)); err != nil {
			t.Fatal(err)
		}
		if err := loaded.Validate(); err != nil {
			t.Fatalf("roundtrip invalidates immediate transition: %v", err)
		}
	}
}

func TestExpiredRequirementsActionCommitsTerminalState(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 20*time.Second)
	ctx = contract.ContextWithPrincipal(ctx, contract.Principal{UserID: "user_expiry_" + uuid.NewString()})
	uow := postgres.NewUnitOfWork(pool)
	policy := domain.DefaultQuestionnairePolicy()
	policy.UnlimitedCollection = false
	api := services.NewGenerationRequestService(uow, consistencyClock{}, services.CourseGeneratorConfig{QuestionnairePolicy: policy})
	started, err := api.StartFullCourseGeneration(ctx, contract.StartGenerationParams{Prompt: "Linux"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), "DELETE FROM generation_requests WHERE id=$1", started.RequestID)
		if err != nil {
			t.Error(err)
		}
	})
	queue := postgres.NewGenerationJobRepository(pool)
	first, err := queue.ClaimNext(ctx, "expiry-worker", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	executor := services.NewGenerationJobExecutor(services.NewCourseGeneratorService(progressiveRequirementsAI{}, uow, consistencyClock{}, services.CourseGeneratorConfig{}))
	if err := executor.Execute(ctx, first.GenerationJob); err != nil {
		t.Fatal(err)
	}
	request, err := postgres.NewGenerationRequestRepository(pool).FindGenerationRequestByID(ctx, started.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	session := request.RequirementsSession
	expired := services.NewGenerationRequestService(uow, requirementsClock{session.Usage.StartedAt.Add(session.Policy.MaxCollectionTime)}, services.CourseGeneratorConfig{})
	_, err = expired.SubmitRequirementsAnswers(ctx, contract.SubmitRequirementsAnswersParams{RequestID: request.ID, RequirementsVersion: session.Version, RoundID: session.CurrentRound.ID,
		Answers: []domain.QuestionnaireAnswer{{QuestionID: "current-level", SelectedValues: []string{"beginner"}}}})
	if !errors.Is(err, domain.ErrQuestionnaireTimeout) {
		t.Fatalf("expiry error: %v", err)
	}
	stopped, err := api.GetGenerationStatus(ctx, request.ID)
	if err != nil || stopped.PipelineStatus != domain.PipelineStatusFailed || stopped.Requirements.Status != domain.RequirementsExhausted || stopped.Requirements.CurrentQuestionnaire != nil {
		t.Fatalf("expiry was rolled back: %+v %v", stopped, err)
	}
	if stopped.Requirements.StopReason == nil || *stopped.Requirements.StopReason != domain.RequirementsStopTimeout {
		t.Fatalf("persisted expiry reason missing from status: %+v", stopped.Requirements)
	}
	jobs, err := queue.ListByRequestID(ctx, request.ID)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("expired action created work: %d %v", len(jobs), err)
	}
}
