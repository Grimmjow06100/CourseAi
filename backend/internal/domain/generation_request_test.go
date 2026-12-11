package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNormalizeGenerationPrompt(t *testing.T) {
	t.Parallel()

	prompt := strings.Repeat("é", 4000)
	tests := []struct {
		name string
		raw  string
		want string
		err  error
	}{
		{name: "canonical form", raw: "  Apprendre\tGo\n en équipe  ", want: "Apprendre Go en équipe"},
		{name: "blank", raw: "  \t\n", err: ErrPromptRequired},
		{name: "limit counts characters", raw: " " + prompt + " ", want: prompt},
		{name: "validate before collapsing spaces", raw: "a" + strings.Repeat(" ", 4000) + "b", err: ErrPromptTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeGenerationPrompt(tt.raw)
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Fatalf("unexpected normalized result of %d bytes: error = %v, want %v", len(got), err, tt.err)
			}
		})
	}
}

func TestGenerationRequestConfirmsSessionDraftBeforeGeneration(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, time.October, 5, 9, 0, 0, 0, time.UTC)
	request, err := NewGenerationRequestAt("  create a Linux course  ", "user_test", createdAt)
	if err != nil {
		t.Fatalf("NewGenerationRequestAt() error = %v", err)
	}
	if err := request.MarkRunning("requirements_analysis", createdAt.Add(time.Minute)); err != nil {
		t.Fatalf("MarkRunning() error = %v", err)
	}

	analysisAt := createdAt.Add(2 * time.Minute)
	analysis := readyAnalysis(request, analysisAt)
	if err := request.ApplyRequirementsAnalysis(
		analysis,
		RequirementsUpdate{DraftBrief: completeBriefForTest()},
		nil,
		analysisAt,
	); err != nil {
		t.Fatalf("ApplyRequirementsAnalysis() error = %v", err)
	}
	if request.RequirementsSession.Status != RequirementsReadyForConfirmation {
		t.Fatalf("session status = %s", request.RequirementsSession.Status)
	}
	if err := request.ConfirmRequirements(request.RequirementsSession.Version-1, analysisAt); !errors.Is(err, ErrStaleRequirementsVersion) {
		t.Fatalf("stale confirmation error = %v", err)
	}
	if err := request.ConfirmRequirements(request.RequirementsSession.Version, analysisAt.Add(time.Minute)); err != nil {
		t.Fatalf("ConfirmRequirements() error = %v", err)
	}
	if request.ConfirmedBrief == nil || request.ConfirmedBrief.Title != "Go backend" {
		t.Fatalf("confirmed brief = %+v", request.ConfirmedBrief)
	}
	if request.RequirementsSession.Status != RequirementsCompleted || request.PipelineStatus != PipelineStatusQueued {
		t.Fatalf("unexpected confirmed state: %+v", request)
	}

	if err := request.MarkRunning("architecture", analysisAt.Add(2*time.Minute)); err != nil {
		t.Fatalf("MarkRunning(architecture) error = %v", err)
	}
	if err := request.MarkCompleted(analysisAt.Add(3 * time.Minute)); err != nil {
		t.Fatalf("MarkCompleted() error = %v", err)
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("completed request is invalid: %v", err)
	}
}

func TestGenerationRequestAdaptiveQuestionnaireLifecycle(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.October, 5, 10, 0, 0, 0, time.UTC)
	request, err := NewGenerationRequestAt("Je veux apprendre Go", "user_test", now)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if err := request.MarkRunning("requirements_analysis", now); err != nil {
		t.Fatalf("mark running: %v", err)
	}

	firstAnalysis := GenerationAnalysis{
		ID:                         uuid.New(),
		RequestID:                  request.ID,
		Version:                    1,
		BasedOnRequirementsVersion: request.RequirementsSession.Version,
		Decision:                   AnalysisDecisionAskQuestions,
		FieldsToClarify:            []BriefFieldPath{"currentLevel"},
		RawOutput:                  []byte(`{"decision":"ask_questions"}`),
		PromptVersion:              "requirements-v2",
		CompletedAt:                now.Add(time.Minute),
	}
	draft := completeBriefForTest()
	draft.CurrentLevel = LevelUnknown
	questionnaire := QuestionnaireDraft{
		Version: 1,
		Questions: []QuestionnaireQuestion{{
			ID:           "current-level",
			TargetFields: []BriefFieldPath{"currentLevel"},
			Type:         QuestionnaireQuestionSingleChoice,
			Question:     "Quel est votre niveau actuel ?",
			Required:     true,
			Options: []QuestionnaireOption{
				{Value: "beginner", Label: "Debutant"},
				{Value: "intermediate", Label: "Intermediaire"},
			},
		}},
		RawOutput:     []byte(`{"questions":[{"id":"current-level"}]}`),
		PromptVersion: "requirements-v2",
	}
	if err := request.ApplyRequirementsAnalysis(
		firstAnalysis,
		RequirementsUpdate{
			DraftBrief:            draft,
			MissingRequiredFields: []BriefFieldPath{"currentLevel"},
		},
		&questionnaire,
		now.Add(time.Minute),
	); err != nil {
		t.Fatalf("apply first analysis: %v", err)
	}
	if request.RequirementsSession.Status != RequirementsAwaitingAnswer ||
		request.RequirementsSession.CurrentRound.SourceAnalysisID != firstAnalysis.ID {
		t.Fatalf("unexpected questionnaire state: %+v", request.RequirementsSession)
	}

	roundID := request.RequirementsSession.CurrentRound.ID
	if err := request.SubmitRequirementsAnswers(roundID, []QuestionnaireAnswer{{
		QuestionID:     "current-level",
		SelectedValues: []string{"beginner"},
	}}, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("submit answers: %v", err)
	}
	if err := request.MarkRunning("requirements_analysis", now.Add(3*time.Minute)); err != nil {
		t.Fatalf("start follow-up analysis: %v", err)
	}

	secondAnalysis := readyAnalysis(request, now.Add(3*time.Minute))
	secondAnalysis.Version = 2
	if err := request.ApplyRequirementsAnalysis(
		secondAnalysis,
		RequirementsUpdate{DraftBrief: completeBriefForTest()},
		nil,
		now.Add(3*time.Minute),
	); err != nil {
		t.Fatalf("apply second analysis: %v", err)
	}
	if request.RequirementsSession.Status != RequirementsReadyForConfirmation ||
		len(request.RequirementsSession.Rounds) != 1 || len(request.RequirementsSession.Answers) != 1 {
		t.Fatalf("questionnaire history was not retained: %+v", request.RequirementsSession)
	}
	if err := request.ConfirmRequirements(request.RequirementsSession.Version, now.Add(4*time.Minute)); err != nil {
		t.Fatalf("confirm requirements: %v", err)
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("confirmed request is invalid: %v", err)
	}
}

func TestGenerationRequestOutOfScopeEndsDuringLaterAnalysis(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.October, 5, 11, 0, 0, 0, time.UTC)
	request, err := NewGenerationRequestAt("Formation", "user_test", now)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if err := request.MarkRunning("requirements_analysis", now); err != nil {
		t.Fatalf("mark running: %v", err)
	}

	reason := "La demande revele un objectif hors du perimetre IT."
	analysis := GenerationAnalysis{
		ID:                         uuid.New(),
		RequestID:                  request.ID,
		Version:                    1,
		BasedOnRequirementsVersion: request.RequirementsSession.Version,
		Decision:                   AnalysisDecisionOutOfScope,
		OutOfScopeReason:           &reason,
		RawOutput:                  []byte(`{"decision":"out_of_scope"}`),
		PromptVersion:              "requirements-v2",
		CompletedAt:                now.Add(time.Minute),
	}
	if err := request.ApplyRequirementsAnalysis(
		analysis,
		RequirementsUpdate{DraftBrief: TargetBrief{}},
		nil,
		now.Add(time.Minute),
	); err != nil {
		t.Fatalf("apply out-of-scope analysis: %v", err)
	}
	if request.PipelineStatus != PipelineStatusCompleted || request.CompletedAt == nil || !request.isOutOfScope() {
		t.Fatalf("unexpected out-of-scope state: %+v", request)
	}
}

func TestGenerationRequestFailureCanBeRestarted(t *testing.T) {
	t.Parallel()

	request, err := NewGenerationRequestAt("Linux", "user_test", time.Unix(1, 0))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	failedAt := time.Unix(60, 0)
	if err := request.MarkFailed(" provider timeout ", failedAt); err != nil {
		t.Fatalf("MarkFailed() error = %v", err)
	}
	restartedAt := time.Unix(120, 0)
	if err := request.RestartFromFailure(" architecture ", restartedAt); err != nil {
		t.Fatalf("RestartFromFailure() error = %v", err)
	}
	if request.PipelineStatus != PipelineStatusRunning || request.FailureMessage != nil || request.CompletedAt != nil {
		t.Fatalf("unexpected restarted state: %+v", request)
	}
}

func readyAnalysis(request GenerationRequest, completedAt time.Time) GenerationAnalysis {
	return GenerationAnalysis{
		ID:                         uuid.New(),
		RequestID:                  request.ID,
		Version:                    1,
		BasedOnRequirementsVersion: request.RequirementsSession.Version,
		Decision:                   AnalysisDecisionReadyForConfirmation,
		RawOutput:                  []byte(`{"decision":"ready_for_confirmation"}`),
		PromptVersion:              "requirements-v2",
		CompletedAt:                completedAt,
	}
}

func completeBriefForTest() TargetBrief {
	audience := "Developers"
	return TargetBrief{
		Title:          "Go backend",
		Synopsis:       "Construire un backend",
		Subject:        "Go",
		CurrentLevel:   LevelBeginner,
		TargetLevel:    LevelIntermediate,
		Goals:          []string{"Construire une API"},
		Language:       CourseLanguageFR,
		TargetAudience: &audience,
		Scope:          ScopeDefinition{Depth: ScopeDepthProfessional},
		Schedule: ScheduleConstraints{
			Mode: ScheduleModeFlexible,
			Pace: LearningPaceStandard,
		},
		Pedagogy: PedagogyPreferences{
			Format:       LearningFormatTheory,
			FeedbackMode: FeedbackOnDemand,
		},
		Assessment: AssessmentDefinition{
			Methods:         []AssessmentMethod{AssessmentSelfCheck},
			SuccessCriteria: []string{"API fonctionnelle"},
		},
	}
}

func TestReconciliationRepairsLegacyContentWithoutAuthorizingGeneration(t *testing.T) {
	now := time.Now()
	request, err := NewGenerationRequestAt("Legacy Linux course", "user_legacy", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := request.MarkRunning("content_generation", now); err != nil {
		t.Fatal(err)
	}
	if err := request.MarkCompleted(now); err != ErrGenerationBriefIncomplete {
		t.Fatalf("ordinary completion bypassed confirmation: %v", err)
	}
	if err := request.ReconcileCompletedCourse(false, now); err != ErrGenerationRequestNotReady {
		t.Fatalf("incomplete content accepted: %v", err)
	}
	if err := request.ReconcileCompletedCourse(true, now); err != nil {
		t.Fatal(err)
	}
	if request.PipelineStatus != PipelineStatusCompleted || request.ConfirmedBrief != nil {
		t.Fatal("legacy repair invented confirmation or did not complete")
	}
	if err := request.Validate(); err != nil {
		t.Fatal(err)
	}
}
