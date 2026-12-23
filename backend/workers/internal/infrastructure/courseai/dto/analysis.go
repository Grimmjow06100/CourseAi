package dto

import (
	"encoding/json"
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
)

const RequirementsPromptVersion = "progressive-requirements-v3"

type RequirementsAnalysisResponse struct {
	Decision         requirements.AnalysisDecision `json:"decision"`
	ProposedChanges  []brief.BriefFieldProposal    `json:"proposedChanges"`
	FieldsToClarify  []brief.BriefFieldPath        `json:"fieldsToClarify"`
	OutOfScopeReason *string                       `json:"outOfScopeReason"`
	WarningMessage   *string                       `json:"warningMessage"`
	Update           requirementsUpdateResponse    `json:"update"`
	Questionnaire    *questionnaireResponse        `json:"questionnaire"`
}

type requirementsUpdateResponse struct {
	DraftBrief            brief.TargetBrief       `json:"draftBrief"`
	MissingRequiredFields []brief.BriefFieldPath  `json:"missingRequiredFields"`
	Assumptions           []brief.BriefAssumption `json:"assumptions"`
	Conflicts             []brief.BriefConflict   `json:"conflicts"`
}

type questionnaireResponse struct {
	Version   int                                  `json:"version"`
	Questions []requirements.QuestionnaireQuestion `json:"questions"`
}

func (r RequirementsAnalysisResponse) ToContract(raw json.RawMessage) (contract.RequirementsAnalysisOutput, error) {
	questionnaireRaw := json.RawMessage(nil)
	var questionnaire *requirements.QuestionnaireDraft
	if r.Questionnaire != nil {
		encoded, err := json.Marshal(r.Questionnaire)
		if err != nil {
			return contract.RequirementsAnalysisOutput{}, fmt.Errorf("marshal questionnaire output: %w", err)
		}
		questionnaireRaw = encoded
		questionnaire = &requirements.QuestionnaireDraft{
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
		Update: requirements.RequirementsUpdate{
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
		InitialUserPrompt            string                            `json:"initialUserPrompt"`
		Session                      requirements.RequirementsSession  `json:"session"`
		PreviousAnalysis             *requirements.GenerationAnalysis  `json:"previousAnalysis"`
		RemainingQuestionnaireBudget *requirements.QuestionnaireBudget `json:"remainingQuestionnaireBudget"`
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
func (r RequirementsAnalysisResponse) missingRequiredFields() []brief.BriefFieldPath {
	fields := append([]brief.BriefFieldPath(nil), r.Update.MissingRequiredFields...)
	if r.Decision != requirements.AnalysisDecisionAskQuestions {
		return fields
	}
	seen := make(map[brief.BriefFieldPath]bool, len(fields))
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
