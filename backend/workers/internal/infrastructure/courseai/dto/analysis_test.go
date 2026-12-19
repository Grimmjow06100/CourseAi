package dto

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

func TestRequirementsAnalysisResponseToContract(t *testing.T) {
	response := RequirementsAnalysisResponse{
		Decision:        domain.AnalysisDecisionAskQuestions,
		FieldsToClarify: []domain.BriefFieldPath{"currentLevel"},
		Update: requirementsUpdateResponse{
			DraftBrief:            domain.TargetBrief{Title: "Linux", CurrentLevel: domain.LevelUnknown},
			MissingRequiredFields: []domain.BriefFieldPath{"currentLevel"},
		},
		Questionnaire: &questionnaireResponse{Version: 1, Questions: []domain.QuestionnaireQuestion{{
			ID: "current-level", TargetFields: []domain.BriefFieldPath{"currentLevel"},
			Type: domain.QuestionnaireQuestionSingleChoice, Question: "Votre niveau ?", Required: true,
			Options: []domain.QuestionnaireOption{{Value: "beginner", Label: "Débutant"}, {Value: "advanced", Label: "Avancé"}},
		}}},
	}
	raw := json.RawMessage(`{"decision":"ask_questions"}`)
	output, err := response.ToContract(raw)
	if err != nil {
		t.Fatalf("ToContract() error = %v", err)
	}
	if output.Decision != domain.AnalysisDecisionAskQuestions || output.Questionnaire == nil {
		t.Fatalf("unexpected output: %+v", output)
	}
	if output.PromptVersion != RequirementsPromptVersion || len(output.Questionnaire.RawOutput) == 0 {
		t.Fatalf("prompt metadata missing: %+v", output.Questionnaire)
	}
}

func TestRequirementsPromptInputUsesLowerCamelKeys(t *testing.T) {
	now := time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC)
	session, err := domain.NewRequirementsSession(uuid.New(), uuid.New(), domain.DefaultQuestionnairePolicy(), now)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := RequirementsPromptInput(contract.RequirementsAnalysisInput{InitialUserPrompt: "Linux", Session: session})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["initialUserPrompt"]; !ok {
		t.Fatalf("payload = %+v", payload)
	}
	sessionValue, ok := payload["session"].(map[string]any)
	if !ok {
		t.Fatalf("session = %#v", payload["session"])
	}
	if _, ok := sessionValue["draftBrief"]; !ok {
		t.Fatalf("session keys = %+v", sessionValue)
	}
	if payload["remainingQuestionnaireBudget"] != nil || sessionValue["policy"].(map[string]any)["unlimitedCollection"] != true {
		t.Fatal("prompt must explicitly distinguish unlimited collection from exhausted budget")
	}
	policyPayload := sessionValue["policy"].(map[string]any)
	for _, key := range []string{"maxForms", "maxQuestionsPerForm", "maxQuestionsTotal", "maxRequiredQuestionsTotal", "maxOptionalQuestionsTotal", "maxAgentTurns", "maxCollectionTime"} {
		if policyPayload[key] != nil {
			t.Fatalf("inactive cap %s leaked into the prompt", key)
		}
	}
	if session.Policy.MaxForms != 3 {
		t.Fatal("prompt projection mutated the persisted policy")
	}
	session.Usage.FormsGenerated = 2
	session.Policy.UnlimitedCollection = false
	session.Usage.QuestionsGenerated = 7
	session.Usage.RequiredGenerated = 7
	payload, err = RequirementsPromptInput(contract.RequirementsAnalysisInput{InitialUserPrompt: "Linux", Session: session})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"forms": float64(1), "questionsPerRound": float64(3), "questionsTotal": float64(3), "requiredQuestions": float64(1), "optionalQuestions": float64(2)}
	if !reflect.DeepEqual(payload["remainingQuestionnaireBudget"], want) {
		t.Fatalf("remaining budget = %#v", payload["remainingQuestionnaireBudget"])
	}
}

func TestAnalysisMissingClarificationFieldStillProducesValidQuestionnaire(t *testing.T) {
	now := time.Now()
	request, err := domain.NewGenerationRequestAt("Apprendre le cloud", "user_test", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := request.MarkRunning("requirements_analysis", now); err != nil {
		t.Fatal(err)
	}
	response := RequirementsAnalysisResponse{
		Decision:        domain.AnalysisDecisionAskQuestions,
		FieldsToClarify: []domain.BriefFieldPath{"useCase", "currentLevel"},
		Update:          requirementsUpdateResponse{DraftBrief: domain.TargetBrief{}, MissingRequiredFields: []domain.BriefFieldPath{"currentLevel", "primaryGoal"}},
		Questionnaire: &questionnaireResponse{Version: 1, Questions: []domain.QuestionnaireQuestion{{
			ID: "use-case", TargetFields: []domain.BriefFieldPath{"useCase"}, Type: domain.QuestionnaireQuestionFreeText, Question: "Quel usage du cloud visez-vous ?", Required: true, MaxLength: 500,
		}}},
	}
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	output, err := response.ToContract(raw)
	if err != nil {
		t.Fatal(err)
	}
	analysis := domain.GenerationAnalysis{ID: uuid.New(), RequestID: request.ID, Version: 1, BasedOnRequirementsVersion: request.RequirementsSession.Version,
		Decision: output.Decision, FieldsToClarify: output.FieldsToClarify, RawOutput: output.Raw, PromptVersion: output.PromptVersion, CompletedAt: now}
	if err := request.ApplyRequirementsAnalysis(analysis, output.Update, output.Questionnaire, now); err != nil {
		t.Fatalf("provider list omission rejected usable questionnaire: %v", err)
	}
	if request.PipelineStatus != domain.PipelineStatusAwaitingClarification || request.RequirementsSession.CurrentRound == nil {
		t.Fatal("questionnaire was not made available")
	}
	if !reflect.DeepEqual(output.Update.MissingRequiredFields, []domain.BriefFieldPath{"currentLevel", "primaryGoal", "useCase"}) {
		t.Fatalf("missing fields: %v", output.Update.MissingRequiredFields)
	}
	if !reflect.DeepEqual(response.Update.MissingRequiredFields, []domain.BriefFieldPath{"currentLevel", "primaryGoal"}) || string(output.Raw) != string(raw) {
		t.Fatal("provider evidence was mutated")
	}
}

func TestAnalysisNormalizationDoesNotHideInvalidFieldsOrConfirmIncompleteBrief(t *testing.T) {
	response := RequirementsAnalysisResponse{Decision: domain.AnalysisDecisionAskQuestions, FieldsToClarify: []domain.BriefFieldPath{"unknown.field"}}
	output, err := response.ToContract(json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := output.Update.Validate(output.Decision); !errors.Is(err, domain.ErrInvalidQuestionnaire) {
		t.Fatalf("unknown field was accepted: %v", err)
	}
	response.Decision = domain.AnalysisDecisionReadyForConfirmation
	response.FieldsToClarify = nil
	response.Update.MissingRequiredFields = []domain.BriefFieldPath{"useCase"}
	output, err = response.ToContract(json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := output.Update.Validate(output.Decision); !errors.Is(err, domain.ErrGenerationBriefIncomplete) {
		t.Fatalf("incomplete confirmation was accepted: %v", err)
	}
}
