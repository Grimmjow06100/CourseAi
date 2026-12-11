package services

import (
	"context"
	"errors"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

type budgetAnalysisAI struct {
	pipelineAIStub
	output contract.RequirementsAnalysisOutput
}

func (a *budgetAnalysisAI) AnalyzeRequirements(context.Context, contract.RequirementsAnalysisInput) (contract.RequirementsAnalysisOutput, error) {
	return a.output, nil
}

func TestOversizedAnalysisCanRetryWithoutExhaustingCollection(t *testing.T) {
	s, store, waiting := waitingRequirements(t, true)
	waiting.RequirementsSession.Policy.MaxRequiredQuestionsTotal = 1
	waiting.RequirementsSession.Policy.UnlimitedCollection = false
	store.requests[waiting.ID] = waiting
	queued, err := s.SubmitRequirementsAnswers(authenticatedTestContext(), contract.SubmitRequirementsAnswersParams{
		RequestID: waiting.ID, RequirementsVersion: waiting.RequirementsSession.Version, RoundID: waiting.RequirementsSession.CurrentRound.ID,
		Answers: []domain.QuestionnaireAnswer{{QuestionID: "current-level", SelectedValues: []string{"beginner"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	question := waiting.RequirementsSession.CurrentRound.Questions[0]
	question.ID = "followup-level"
	ai := &budgetAnalysisAI{output: contract.RequirementsAnalysisOutput{
		Decision: domain.AnalysisDecisionAskQuestions, FieldsToClarify: []domain.BriefFieldPath{"currentLevel"},
		Update:        domain.RequirementsUpdate{DraftBrief: waiting.RequirementsSession.DraftBrief.Clone(), MissingRequiredFields: []domain.BriefFieldPath{"currentLevel"}},
		Questionnaire: &domain.QuestionnaireDraft{Version: 1, Questions: []domain.QuestionnaireQuestion{question}, RawOutput: []byte(`{}`), PromptVersion: "test"},
		Raw:           []byte(`{}`), PromptVersion: "test",
	}}
	s.ai = ai
	job, err := s.GetGenerationJob(authenticatedTestContext(), queued.JobID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.runAnalysisJob(authenticatedTestContext(), job); !errors.Is(err, domain.ErrInvalidQuestionnaire) || isRequirementsCollectionExhaustion(err) {
		t.Fatalf("invalid proposal should reach retry policy, got %v", err)
	}
	request := store.requests[waiting.ID]
	if request.RequirementsSession.Status != domain.RequirementsCollecting || request.FailureMessage != nil || len(request.RequirementsSession.Answers) != 1 {
		t.Fatal("proposal exhausted collection or lost saved answers")
	}
	// A corrected optional follow-up fits the same session; no deadline or quota is reset.
	ai.output.Questionnaire.Questions[0].Required = false
	if err := s.runAnalysisJob(authenticatedTestContext(), job); err != nil {
		t.Fatal(err)
	}
	if store.requests[waiting.ID].RequirementsSession.Status != domain.RequirementsAwaitingAnswer {
		t.Fatal("corrected proposal did not resume the questionnaire")
	}
}
