//go:build integration

package postgresintegration_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/postgres"
	"github.com/Grimmjow06100/course-ai/backend-go/tests/testkit"
	"github.com/google/uuid"
)

func TestGenerationHistoryIsScopedAndPaginated(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
	tx := testkit.BeginRollback(t, ctx, pool)
	repository := postgres.NewGenerationRequestRepository(tx)
	now := time.Now().UTC().Truncate(time.Millisecond)

	for index, owner := range []string{"user_history", "user_other_history", "user_history"} {
		request, err := domain.NewGenerationRequestAt("Build course", owner, now.Add(time.Duration(index)*time.Minute))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		if _, err := repository.SaveGenerationRequest(ctx, request); err != nil {
			t.Fatalf("save request: %v", err)
		}
	}

	page, err := repository.ListGenerationRequests(ctx, contract.GenerationHistoryFilters{
		ClerkUserID: "user_history",
		Pagination:  contract.Pagination{Page: 1, PageSize: 1},
	})
	if err != nil {
		t.Fatalf("list generation history: %v", err)
	}
	if len(page.Items) != 1 || page.TotalItems != 2 || page.TotalPages != 2 || !page.HasNext {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestGenerationRequestRequirementsRoundTrip(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
	tx := testkit.BeginRollback(t, ctx, pool)
	repository := postgres.NewGenerationRequestRepository(tx)
	now := time.Now().UTC().Truncate(time.Millisecond)

	request, err := domain.NewGenerationRequestAt("Build a Linux course", "user_test", now)
	if err != nil {
		t.Fatalf("new generation request: %v", err)
	}
	if err := request.MarkRunning("analysis", now); err != nil {
		t.Fatalf("mark analysis running: %v", err)
	}
	draft := integrationTargetBrief()
	draft.CurrentLevel = domain.LevelUnknown
	firstAnalysis := domain.GenerationAnalysis{
		ID: uuid.New(), RequestID: request.ID, Version: 1,
		BasedOnRequirementsVersion: request.RequirementsSession.Version,
		Decision:                   domain.AnalysisDecisionAskQuestions, FieldsToClarify: []domain.BriefFieldPath{"currentLevel"},
		RawOutput: json.RawMessage(`{"decision":"ask_questions"}`), PromptVersion: "requirements-v2", CompletedAt: now,
	}
	questionnaire := domain.QuestionnaireDraft{
		Version: 1,
		Questions: []domain.QuestionnaireQuestion{{
			ID: "current-level", TargetFields: []domain.BriefFieldPath{"currentLevel"},
			Type: domain.QuestionnaireQuestionSingleChoice, Question: "What is your current Linux level?", Required: true,
			Options: []domain.QuestionnaireOption{{Value: "beginner", Label: "Beginner"}, {Value: "intermediate", Label: "Intermediate"}},
		}},
		RawOutput: json.RawMessage(`{"questions":[{"id":"current-level"}]}`), PromptVersion: "requirements-v2",
	}
	if err := request.ApplyRequirementsAnalysis(firstAnalysis, domain.RequirementsUpdate{
		DraftBrief: draft, MissingRequiredFields: []domain.BriefFieldPath{"currentLevel"},
	}, &questionnaire, now); err != nil {
		t.Fatalf("apply requirements analysis: %v", err)
	}
	if _, err := repository.SaveGenerationRequest(ctx, request); err != nil {
		t.Fatalf("save awaiting request: %v", err)
	}

	locked, err := repository.FindGenerationRequestForUpdate(ctx, request.ID)
	if err != nil {
		t.Fatalf("lock awaiting request: %v", err)
	}
	if locked.PipelineStatus != domain.PipelineStatusAwaitingClarification || locked.RequirementsSession == nil ||
		locked.RequirementsSession.CurrentRound == nil || len(locked.RequirementsSession.CurrentRound.Questions) != 1 {
		t.Fatalf("unexpected awaiting request: %+v", locked)
	}
	roundID := locked.RequirementsSession.CurrentRound.ID
	if err := locked.SubmitRequirementsAnswers(roundID, []domain.QuestionnaireAnswer{{
		QuestionID:     "current-level",
		SelectedValues: []string{"beginner"},
	}}, now.Add(time.Second)); err != nil {
		t.Fatalf("submit requirements answers: %v", err)
	}
	if _, err := repository.UpdateGenerationRequest(ctx, locked); err != nil {
		t.Fatalf("persist requirements answers: %v", err)
	}

	answered, err := repository.FindGenerationRequestByID(ctx, request.ID)
	if err != nil {
		t.Fatalf("reload answered request: %v", err)
	}
	if answered.PipelineStatus != domain.PipelineStatusQueued || answered.ConfirmedBrief != nil ||
		answered.RequirementsSession.Status != domain.RequirementsCollecting || len(answered.RequirementsSession.Answers) != 1 {
		t.Fatalf("answered request was not resumed: %+v", answered)
	}
	if err := answered.MarkRunning("analysis", now.Add(2*time.Second)); err != nil {
		t.Fatalf("mark follow-up analysis running: %v", err)
	}
	secondAnalysis := domain.GenerationAnalysis{
		ID: uuid.New(), RequestID: answered.ID, Version: 2,
		BasedOnRequirementsVersion: answered.RequirementsSession.Version,
		Decision:                   domain.AnalysisDecisionReadyForConfirmation,
		RawOutput:                  json.RawMessage(`{"decision":"ready_for_confirmation"}`), PromptVersion: "requirements-v2",
		CompletedAt: now.Add(2 * time.Second),
	}
	completeBrief := integrationTargetBrief()
	if err := answered.ApplyRequirementsAnalysis(secondAnalysis, domain.RequirementsUpdate{DraftBrief: completeBrief}, nil, now.Add(2*time.Second)); err != nil {
		t.Fatalf("apply final requirements analysis: %v", err)
	}
	if err := answered.ConfirmRequirements(answered.RequirementsSession.Version, now.Add(3*time.Second)); err != nil {
		t.Fatalf("confirm requirements: %v", err)
	}
	if _, err := repository.UpdateGenerationRequest(ctx, answered); err != nil {
		t.Fatalf("persist confirmed requirements: %v", err)
	}

	persisted, err := repository.FindGenerationRequestByID(ctx, request.ID)
	if err != nil {
		t.Fatalf("reload confirmed request: %v", err)
	}
	if persisted.PipelineStatus != domain.PipelineStatusQueued || persisted.ConfirmedBrief == nil ||
		persisted.RequirementsSession.Status != domain.RequirementsCompleted || persisted.LatestAnalysis.Version != 2 {
		t.Fatalf("confirmed requirements were not persisted: %+v", persisted)
	}

	status, err := repository.FindGenerationStatusByID(ctx, request.ID)
	if err != nil {
		t.Fatalf("read generation status: %v", err)
	}
	if status.PipelineStatus != domain.PipelineStatusQueued || status.Requirements.Status != domain.RequirementsCompleted ||
		status.ConfirmedBrief == nil || status.Analysis == nil || status.Analysis.Decision != domain.AnalysisDecisionReadyForConfirmation {
		t.Fatalf("unexpected generation status: %+v", status)
	}
}

func integrationTargetBrief() domain.TargetBrief {
	audience := "System administrators"
	return domain.TargetBrief{
		Title: "Linux administration", Synopsis: "Learn to administer Linux in production", Subject: "Linux",
		CurrentLevel: domain.LevelBeginner, TargetLevel: domain.LevelAdvanced,
		Goals: []string{"Administer Linux systems"}, Language: domain.CourseLanguageEN, TargetAudience: &audience,
		Scope:    domain.ScopeDefinition{Depth: domain.ScopeDepthProfessional},
		Schedule: domain.ScheduleConstraints{Mode: domain.ScheduleModeFlexible, Pace: domain.LearningPaceStandard},
		Pedagogy: domain.PedagogyPreferences{Format: domain.LearningFormatTheory, FeedbackMode: domain.FeedbackOnDemand},
		Assessment: domain.AssessmentDefinition{
			Methods: []domain.AssessmentMethod{domain.AssessmentSelfCheck}, SuccessCriteria: []string{"Administer a Linux host"},
		},
	}
}
