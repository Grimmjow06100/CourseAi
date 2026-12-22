package dto

import (
	"encoding/json"
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

const RequirementsPromptVersion = "progressive-requirements-v3"

type RequirementsAnalysisResponse struct {
	Decision         domain.AnalysisDecision     `json:"decision"`
	ProposedChanges  []domain.BriefFieldProposal `json:"proposedChanges"`
	FieldsToClarify  []domain.BriefFieldPath     `json:"fieldsToClarify"`
	OutOfScopeReason *string                     `json:"outOfScopeReason"`
	WarningMessage   *string                     `json:"warningMessage"`
	Update           requirementsUpdateResponse  `json:"update"`
	Questionnaire    *questionnaireResponse      `json:"questionnaire"`
}

type requirementsUpdateResponse struct {
	DraftBrief            domain.TargetBrief       `json:"draftBrief"`
	MissingRequiredFields []domain.BriefFieldPath  `json:"missingRequiredFields"`
	Assumptions           []domain.BriefAssumption `json:"assumptions"`
	Conflicts             []domain.BriefConflict   `json:"conflicts"`
}

type questionnaireResponse struct {
	Version   int                            `json:"version"`
	Questions []domain.QuestionnaireQuestion `json:"questions"`
}

func (r RequirementsAnalysisResponse) ToContract(raw json.RawMessage) (contract.RequirementsAnalysisOutput, error) {
	questionnaireRaw := json.RawMessage(nil)
	var questionnaire *domain.QuestionnaireDraft
	if r.Questionnaire != nil {
		encoded, err := json.Marshal(r.Questionnaire)
		if err != nil {
			return contract.RequirementsAnalysisOutput{}, fmt.Errorf("marshal questionnaire output: %w", err)
		}
		questionnaireRaw = encoded
		questionnaire = &domain.QuestionnaireDraft{
			Version:       r.Questionnaire.Version,
			Questions:     r.Questionnaire.Questions,
			RawOutput:     questionnaireRaw,
			PromptVersion: RequirementsPromptVersion,
		}
	}
	return contract.RequirementsAnalysisOutput{
		Decision:         r.Decision,
		ProposedChanges:  r.ProposedChanges,
		FieldsToClarify:  r.FieldsToClarify,
		OutOfScopeReason: r.OutOfScopeReason,
		WarningMessage:   r.WarningMessage,
		Update: domain.RequirementsUpdate{
			DraftBrief:            r.Update.DraftBrief,
			MissingRequiredFields: r.missingRequiredFields(),
			Assumptions:           r.Update.Assumptions,
			Conflicts:             r.Update.Conflicts,
		},
		Questionnaire: questionnaire,
		Raw:           raw,
		PromptVersion: RequirementsPromptVersion,
	}, nil
}

func RequirementsPromptInput(input contract.RequirementsAnalysisInput) (map[string]any, error) {
	payload := struct {
		InitialUserPrompt            string                      `json:"initialUserPrompt"`
		Session                      domain.RequirementsSession  `json:"session"`
		PreviousAnalysis             *domain.GenerationAnalysis  `json:"previousAnalysis"`
		RemainingQuestionnaireBudget *domain.QuestionnaireBudget `json:"remainingQuestionnaireBudget"`
	}{
		InitialUserPrompt:            input.InitialUserPrompt,
		Session:                      input.Session,
		PreviousAnalysis:             input.PreviousAnalysis,
		RemainingQuestionnaireBudget: input.Session.RemainingQuestionnaireBudget(),
	}
	result, err := jsonObject(payload)
	if err != nil {
		return nil, err
	}
	if input.Session.Policy.UnlimitedCollection {
		// The persisted policy retains the opt-in quotas, but inactive numbers
		// must not encourage the model to compress its questions to fit them.
		policy := result["session"].(map[string]any)["policy"].(map[string]any)
		for _, key := range []string{"maxForms", "maxQuestionsPerForm", "maxQuestionsTotal", "maxRequiredQuestionsTotal", "maxOptionalQuestionsTotal", "maxAgentTurns", "maxCollectionTime"} {
			policy[key] = nil
		}
	}
	return result, nil
}

func jsonObject(value any) (map[string]any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal prompt input: %w", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("decode prompt input: %w", err)
	}
	return decoded, nil
}

// A field explicitly selected for clarification is unresolved, even when the
// provider omits it from its redundant missing-fields list. Preserve both the
// original evidence and all other missing fields; domain validation still checks
// canonical paths, questionnaire targets and confirmation prerequisites.
func (r RequirementsAnalysisResponse) missingRequiredFields() []domain.BriefFieldPath {
	fields := append([]domain.BriefFieldPath(nil), r.Update.MissingRequiredFields...)
	if r.Decision != domain.AnalysisDecisionAskQuestions {
		return fields
	}
	seen := make(map[domain.BriefFieldPath]bool, len(fields))
	for _, field := range fields {
		seen[field] = true
	}
	for _, field := range r.FieldsToClarify {
		if !seen[field] {
			fields = append(fields, field)
			seen[field] = true
		}
	}
	return fields
}
