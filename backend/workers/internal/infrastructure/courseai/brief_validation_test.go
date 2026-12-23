package courseai

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements/requirementstest"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief/brieftest"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
)

func readyOutput(draft brief.TargetBrief) contract.RequirementsAnalysisOutput {
	draft.ConfirmedAt = nil
	draft.Resolution = brief.BriefResolution{}
	return contract.RequirementsAnalysisOutput{
		Decision: requirements.AnalysisDecisionReadyForConfirmation,
		Update:   requirements.RequirementsUpdate{DraftBrief: draft},
	}
}

func TestAnalysisOutputMustProposeACompleteBriefForConfirmation(t *testing.T) {
	if err := validateAnalysisOutput(readyOutput(brieftest.ConfirmedBrief())); err != nil {
		t.Fatalf("complete brief rejected: %v", err)
	}
	incomplete := brieftest.ConfirmedBrief()
	incomplete.TargetAudience = nil
	if err := validateAnalysisOutput(readyOutput(incomplete)); !errors.Is(err, brief.ErrInvalidTargetBrief) {
		t.Fatalf("incomplete brief error = %v", err)
	}
	regressing := brieftest.ConfirmedBrief()
	regressing.CurrentLevel, regressing.TargetLevel = brief.LevelAdvanced, brief.LevelBeginner
	if err := validateAnalysisOutput(readyOutput(regressing)); !errors.Is(err, brief.ErrInvalidTargetBrief) {
		t.Fatalf("regressing levels error = %v", err)
	}
	withAssumptions := readyOutput(brieftest.ConfirmedBrief())
	withAssumptions.Update.DraftBrief.Resolution.Assumptions = []brief.BriefAssumption{{Field: "title", Value: "x", Reason: "y"}}
	if err := validateAnalysisOutput(withAssumptions); err == nil {
		t.Fatal("draft resolution assumptions accepted")
	}
	draft := contract.RequirementsAnalysisOutput{
		Decision:        requirements.AnalysisDecisionAskQuestions,
		FieldsToClarify: []brief.BriefFieldPath{"currentLevel"},
		Questionnaire:   &requirements.QuestionnaireDraft{},
		Update: requirements.RequirementsUpdate{
			DraftBrief:            brief.TargetBrief{CurrentLevel: brief.LevelUnknown},
			MissingRequiredFields: []brief.BriefFieldPath{"currentLevel"},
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
	confirmed := brieftest.ConfirmedBrief()
	confirmed.Subject = ""
	output := readyOutput(confirmed)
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
	session := requirementstest.Session(*brieftest.ConfirmedBrief().ConfirmedAt)
	generator := NewGenerator(provider, testPrompts{"analysis": "analyse"})
	_, err = generator.AnalyzeRequirements(t.Context(), contract.RequirementsAnalysisInput{InitialUserPrompt: "Linux", Session: session})
	var retryable interface{ Retryable() bool }
	if !errors.Is(err, ErrInvalidModelOutput) || !errors.Is(err, brief.ErrInvalidTargetBrief) ||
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
	unconfirmed := brieftest.ConfirmedBrief()
	unconfirmed.Resolution.ConfirmedByUser = false
	incomplete := brieftest.ConfirmedBrief()
	incomplete.Assessment.Methods = nil
	for _, candidate := range []brief.TargetBrief{unconfirmed, incomplete} {
		if _, err := generator.GenerateArchitecture(t.Context(), contract.ArchitectureInput{Brief: candidate}); err == nil {
			t.Fatalf("architecture accepted brief %+v", candidate)
		}
	}
}
