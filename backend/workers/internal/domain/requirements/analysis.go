package requirements

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
)

type AnalysisDecision string

const (
	AnalysisDecisionAskQuestions         AnalysisDecision = "ask_questions"
	AnalysisDecisionReadyForConfirmation AnalysisDecision = "ready_for_confirmation"
	AnalysisDecisionOutOfScope           AnalysisDecision = "out_of_scope"
)

func (d AnalysisDecision) Validate() error {
	if slices.Contains(analysisDecisionValues, d) {
		return nil
	}
	return fmt.Errorf("%w: analysis decision", ErrInvalidGenerationAnalysis)
}

// GenerationAnalysis records one immutable interpretation of the current
// requirements state. The mutable draft and questionnaires belong to the
// RequirementsSession.
type GenerationAnalysis struct {
	ID                         uuid.UUID                  `json:"id"`
	RequestID                  uuid.UUID                  `json:"requestId"`
	Version                    int                        `json:"version"`
	BasedOnRequirementsVersion int                        `json:"basedOnRequirementsVersion"`
	Decision                   AnalysisDecision           `json:"decision"`
	ProposedChanges            []brief.BriefFieldProposal `json:"proposedChanges"`
	FieldsToClarify            []brief.BriefFieldPath     `json:"fieldsToClarify"`
	OutOfScopeReason           *string                    `json:"outOfScopeReason"`
	WarningMessage             *string                    `json:"warningMessage"`
	RawOutput                  json.RawMessage            `json:"rawOutput"`
	PromptVersion              string                     `json:"promptVersion"`
	CompletedAt                time.Time                  `json:"completedAt"`
}

// RequirementsUpdate is the mutable projection applied to the session after
// an immutable analysis has been validated.
type RequirementsUpdate struct {
	DraftBrief            brief.TargetBrief       `json:"draftBrief"`
	MissingRequiredFields []brief.BriefFieldPath  `json:"missingRequiredFields"`
	Assumptions           []brief.BriefAssumption `json:"assumptions"`
	Conflicts             []brief.BriefConflict   `json:"conflicts"`
}

func (u RequirementsUpdate) Validate(decision AnalysisDecision) error {
	if err := u.DraftBrief.ValidateDraft(); err != nil {
		return err
	}
	if len(u.DraftBrief.Resolution.Assumptions) > 0 || len(u.DraftBrief.Resolution.Conflicts) > 0 {
		return fmt.Errorf("%w: requirements update owns assumptions and conflicts", ErrInvalidRequirementsSession)
	}
	missingFields, err := brief.NormalizeFieldPaths(u.MissingRequiredFields)
	if err != nil {
		return err
	}
	if len(missingFields) != len(u.MissingRequiredFields) {
		return fmt.Errorf("%w: duplicate missing field", ErrInvalidRequirementsSession)
	}
	for _, assumption := range u.Assumptions {
		if err := assumption.Validate(); err != nil {
			return err
		}
	}
	for _, conflict := range u.Conflicts {
		if err := conflict.Validate(); err != nil {
			return err
		}
	}
	if decision == AnalysisDecisionReadyForConfirmation {
		if len(u.MissingRequiredFields) > 0 || hasUnresolvedBriefConflicts(u.Conflicts) {
			return brief.ErrGenerationBriefIncomplete
		}
		return u.DraftBrief.ValidateComplete()
	}
	return nil
}

func hasUnresolvedBriefConflicts(conflicts []brief.BriefConflict) bool {
	for _, conflict := range conflicts {
		if !conflict.Resolved {
			return true
		}
	}
	return false
}
