package courseai

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/domaintest"
	"github.com/google/uuid"
)

func readyOutput(brief domain.TargetBrief) contract.RequirementsAnalysisOutput {
	brief.ConfirmedAt = nil
	brief.Resolution = domain.BriefResolution{}
	return contract.RequirementsAnalysisOutput{
		Decision: domain.AnalysisDecisionReadyForConfirmation,
		Update:   domain.RequirementsUpdate{DraftBrief: brief},
	}
}

func TestAnalysisOutputMustProposeACompleteBriefForConfirmation(t *testing.T) {
	if err := validateAnalysisOutput(readyOutput(domaintest.ConfirmedBrief())); err != nil {
		t.Fatalf("complete brief rejected: %v", err)
	}
	incomplete := domaintest.ConfirmedBrief()
	incomplete.TargetAudience = nil
	if err := validateAnalysisOutput(readyOutput(incomplete)); !errors.Is(err, domain.ErrInvalidTargetBrief) {
		t.Fatalf("incomplete brief error = %v", err)
	}
	regressing := domaintest.ConfirmedBrief()
	regressing.CurrentLevel, regressing.TargetLevel = domain.LevelAdvanced, domain.LevelBeginner
	if err := validateAnalysisOutput(readyOutput(regressing)); !errors.Is(err, domain.ErrInvalidTargetBrief) {
		t.Fatalf("regressing levels error = %v", err)
	}
	withAssumptions := readyOutput(domaintest.ConfirmedBrief())
	withAssumptions.Update.DraftBrief.Resolution.Assumptions = []domain.BriefAssumption{{Field: "title", Value: "x", Reason: "y"}}
	if err := validateAnalysisOutput(withAssumptions); err == nil {
		t.Fatal("draft resolution assumptions accepted")
	}
	draft := contract.RequirementsAnalysisOutput{
		Decision:        domain.AnalysisDecisionAskQuestions,
		FieldsToClarify: []domain.BriefFieldPath{"currentLevel"},
		Questionnaire:   &domain.QuestionnaireDraft{},
		Update: domain.RequirementsUpdate{
			DraftBrief:            domain.TargetBrief{CurrentLevel: domain.LevelUnknown},
			MissingRequiredFields: []domain.BriefFieldPath{"currentLevel"},
		},
	}
	if err := validateAnalysisOutput(draft); err != nil {
		t.Fatalf("partial draft rejected: %v", err)
	}
	draft.Update.DraftBrief.Language = "de"
	if err := validateAnalysisOutput(draft); err == nil {
		t.Fatal("draft with an unknown language accepted")
	}
}

func TestGeneratorRetriesAnIncompleteBriefProposedForConfirmation(t *testing.T) {
	brief := domaintest.ConfirmedBrief()
	brief.Subject = ""
	output := readyOutput(brief)
	encodedBrief, err := json.Marshal(output.Update.DraftBrief)
	if err != nil {
		t.Fatal(err)
	}
	provider := testProvider(func(context.Context, StructuredRequest) (json.RawMessage, error) {
		return json.Marshal(map[string]any{
			"decision": "ready_for_confirmation", "proposedChanges": []any{}, "fieldsToClarify": []any{},
			"outOfScopeReason": nil, "warningMessage": nil, "questionnaire": nil,
			"update": map[string]any{"draftBrief": json.RawMessage(encodedBrief), "missingRequiredFields": []any{},
				"assumptions": []any{}, "conflicts": []any{}},
		})
	})
	session, err := domain.NewRequirementsSession(uuid.New(), uuid.New(), domain.DefaultQuestionnairePolicy(), *domaintest.ConfirmedBrief().ConfirmedAt)
	if err != nil {
		t.Fatal(err)
	}
	generator := NewGenerator(provider, testPrompts{"analysis": "analyse"})
	_, err = generator.AnalyzeRequirements(t.Context(), contract.RequirementsAnalysisInput{InitialUserPrompt: "Linux", Session: session})
	var retryable interface{ Retryable() bool }
	if !errors.Is(err, ErrInvalidModelOutput) || !errors.Is(err, domain.ErrInvalidTargetBrief) ||
		!errors.As(err, &retryable) || !retryable.Retryable() {
		t.Fatalf("incomplete ready brief error = %v", err)
	}
}

func TestArchitectureRequiresAConfirmedCompleteBrief(t *testing.T) {
	provider := testProvider(func(context.Context, StructuredRequest) (json.RawMessage, error) {
		t.Fatal("provider invoked for an unconfirmed brief")
		return nil, nil
	})
	generator := NewGenerator(provider, testPrompts{"architecture": "architecture"})
	unconfirmed := domaintest.ConfirmedBrief()
	unconfirmed.Resolution.ConfirmedByUser = false
	incomplete := domaintest.ConfirmedBrief()
	incomplete.Assessment.Methods = nil
	for _, brief := range []domain.TargetBrief{unconfirmed, incomplete} {
		if _, err := generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{Brief: brief}); err == nil {
			t.Fatalf("architecture accepted brief %+v", brief)
		}
	}
}
