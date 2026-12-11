package dto

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

func TestGenerationStatusFromContractMapsRequirementsAction(t *testing.T) {
	roundID := uuid.New()
	status := contract.GenerationStatus{
		RequestID: uuid.New(), PipelineStatus: domain.PipelineStatusAwaitingClarification,
		Analysis: &contract.GenerationAnalysisStatus{
			Version: 1, Decision: domain.AnalysisDecisionAskQuestions,
			FieldsToClarify: []domain.BriefFieldPath{"currentLevel"},
		},
		Requirements: contract.RequirementsCollectionStatus{
			Version: 3, Status: domain.RequirementsAwaitingAnswer,
			DraftBrief: domain.TargetBrief{Title: "Linux"},
			CurrentQuestionnaire: &contract.ActiveQuestionnaire{
				RoundID: roundID, Sequence: 1, Version: 1,
				Questions: []domain.QuestionnaireQuestion{{
					ID: "current-level", TargetFields: []domain.BriefFieldPath{"currentLevel"},
					Type: domain.QuestionnaireQuestionSingleChoice, Question: "Votre niveau ?", Required: true,
				}},
			},
		},
		ActionRequired: &contract.GenerationActionRequired{
			Type:                contract.GenerationActionSubmitAnswers,
			RequirementsVersion: 3, RoundID: &roundID,
		},
	}
	response := GenerationStatusFromContract(status)
	if response.Analysis == nil || response.Analysis.Decision != "ask_questions" {
		t.Fatalf("analysis = %+v", response.Analysis)
	}
	if response.Requirements.CurrentQuestionnaire == nil || len(response.Requirements.CurrentQuestionnaire.Questions) != 1 {
		t.Fatalf("requirements = %+v", response.Requirements)
	}
	if response.ActionRequired == nil || response.ActionRequired.RequirementsVersion != 3 || response.ActionRequired.RoundID == nil {
		t.Fatalf("action = %+v", response.ActionRequired)
	}
	if got, want := response.ActionRequired.URL, "/api/generations/"+status.RequestID.String()+"/requirements/answers"; got != want {
		t.Errorf("answers URL = %q, want %q", got, want)
	}
	status.ActionRequired = &contract.GenerationActionRequired{Type: contract.GenerationActionConfirmBrief, RequirementsVersion: 3}
	response = GenerationStatusFromContract(status)
	if got, want := response.ActionRequired.URL, "/api/generations/"+status.RequestID.String()+"/requirements/confirm"; got != want {
		t.Errorf("confirmation URL = %q, want %q", got, want)
	}
}

func TestGenerationStatusExposesFunctionalStopReasonWithoutInternalFailure(t *testing.T) {
	reason := domain.RequirementsStopMaxQuestionsReached
	internal := "questionnaire limit reached: internal diagnostic"
	response := GenerationStatusFromContract(contract.GenerationStatus{
		PipelineStatus: domain.PipelineStatusFailed, FailureMessage: &internal,
		Requirements: contract.RequirementsCollectionStatus{Status: domain.RequirementsExhausted, StopReason: &reason},
	})
	if response.Requirements.StopReason == nil || *response.Requirements.StopReason != string(reason) {
		t.Fatal("missing public collection stop reason")
	}
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), internal) {
		t.Fatal("internal failure exposed")
	}
}

func TestSubmitRequirementsAnswersRequestToContract(t *testing.T) {
	roundID := uuid.New()
	requestID := uuid.New()
	text := "Je débute"
	request := SubmitRequirementsAnswersRequest{
		RoundID: roundID.String(), RequirementsVersion: 2,
		Answers: []QuestionnaireAnswerRequest{{QuestionID: "experience", Text: &text}},
	}
	params, err := request.ToContract(requestID)
	if err != nil {
		t.Fatal(err)
	}
	if params.RequestID != requestID || params.RoundID != roundID || len(params.Answers) != 1 || params.Answers[0].Text == nil {
		t.Fatalf("params = %+v", params)
	}
}

func TestGenerationSummaryOmitsPipelinePercentage(t *testing.T) {
	page := contract.Page[contract.GenerationSummary]{Items: []contract.GenerationSummary{{
		RequestID: uuid.New(), PipelineStatus: domain.PipelineStatusQueued,
		RequirementsStatus: domain.RequirementsCollecting, InitialUserPrompt: "Linux", Title: "Linux",
	}}}
	response := GenerationPageFromContract(page)
	if len(response.Items) != 1 || response.Items[0].RequirementsStatus != "collecting" {
		t.Fatalf("response = %+v", response)
	}
}

func TestTargetBriefResponseUsesStableLowerCamelContract(t *testing.T) {
	t.Parallel()

	response := targetBriefResponseValue(domain.TargetBrief{
		Title: "Linux", Scope: domain.ScopeDefinition{Depth: domain.ScopeDepthPractical},
	})
	payload, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal target brief response: %v", err)
	}
	encoded := string(payload)
	for _, field := range []string{`"currentLevel"`, `"requiredTechnologies":[]`, `"weeklyAvailabilityMinutes"`} {
		if !strings.Contains(encoded, field) {
			t.Fatalf("response %s does not contain %s", encoded, field)
		}
	}
	if strings.Contains(encoded, `"CurrentLevel"`) {
		t.Fatalf("domain field casing leaked into HTTP response: %s", encoded)
	}
}
