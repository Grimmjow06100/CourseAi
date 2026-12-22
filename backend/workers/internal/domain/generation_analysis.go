package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
)

// BriefFieldPath identifies one field of the canonical target brief.
type BriefFieldPath string

func (p BriefFieldPath) Validate() error {
	normalized := normalizeText(string(p))
	if normalized == "" || normalized != string(p) {
		return fmt.Errorf("%w: non-canonical target field %q", ErrInvalidGenerationAnalysis, p)
	}
	return ValidateTargetBriefField(normalized)
}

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

type BriefFieldAssessmentStatus string

const (
	BriefFieldKnown       BriefFieldAssessmentStatus = "known"
	BriefFieldMissing     BriefFieldAssessmentStatus = "missing"
	BriefFieldAmbiguous   BriefFieldAssessmentStatus = "ambiguous"
	BriefFieldConflicting BriefFieldAssessmentStatus = "conflicting"
)

func (s BriefFieldAssessmentStatus) Validate() error {
	if slices.Contains(briefFieldAssessmentStatusValues, s) {
		return nil
	}
	return fmt.Errorf("%w: field assessment status", ErrInvalidGenerationAnalysis)
}

// BriefFieldProposal is an immutable observation produced by one analysis.
// The value is a delta, not another owner of the session draft.
type BriefFieldProposal struct {
	FieldPath  BriefFieldPath             `json:"fieldPath"`
	Value      json.RawMessage            `json:"value"`
	Source     BriefFieldSource           `json:"source"`
	Confidence BriefConfidence            `json:"confidence"`
	Status     BriefFieldAssessmentStatus `json:"status"`
	Reason     *string                    `json:"reason"`
}

func (p BriefFieldProposal) Validate() error {
	if err := p.FieldPath.Validate(); err != nil {
		return err
	}
	if err := p.Source.Validate(); err != nil {
		return err
	}
	if err := p.Confidence.Validate(); err != nil {
		return err
	}
	if err := p.Status.Validate(); err != nil {
		return err
	}
	if p.Status == BriefFieldKnown {
		if len(p.Value) == 0 || !json.Valid(p.Value) || string(p.Value) == "null" {
			return fmt.Errorf("%w: known field value", ErrInvalidGenerationAnalysis)
		}
	} else if len(p.Value) > 0 && !json.Valid(p.Value) {
		return fmt.Errorf("%w: field value", ErrInvalidGenerationAnalysis)
	}
	return nil
}

// GenerationAnalysis records one immutable interpretation of the current
// requirements state. The mutable draft and questionnaires belong to the
// RequirementsSession.
type GenerationAnalysis struct {
	ID                         uuid.UUID            `json:"id"`
	RequestID                  uuid.UUID            `json:"requestId"`
	Version                    int                  `json:"version"`
	BasedOnRequirementsVersion int                  `json:"basedOnRequirementsVersion"`
	Decision                   AnalysisDecision     `json:"decision"`
	ProposedChanges            []BriefFieldProposal `json:"proposedChanges"`
	FieldsToClarify            []BriefFieldPath     `json:"fieldsToClarify"`
	OutOfScopeReason           *string              `json:"outOfScopeReason"`
	WarningMessage             *string              `json:"warningMessage"`
	RawOutput                  json.RawMessage      `json:"rawOutput"`
	PromptVersion              string               `json:"promptVersion"`
	CompletedAt                time.Time            `json:"completedAt"`
}

func (a GenerationAnalysis) Validate() error {
	if a.ID == uuid.Nil || a.RequestID == uuid.Nil {
		return fmt.Errorf("%w: analysis identity", ErrInvalidGenerationAnalysis)
	}
	if a.Version <= 0 || a.BasedOnRequirementsVersion <= 0 {
		return fmt.Errorf("%w: analysis version", ErrInvalidGenerationAnalysis)
	}
	if err := a.Decision.Validate(); err != nil {
		return err
	}
	if err := requireNotBlank("analysis prompt version", a.PromptVersion); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidGenerationAnalysis, err)
	}
	if a.CompletedAt.IsZero() {
		return fmt.Errorf("%w: analysis completion time", ErrInvalidGenerationAnalysis)
	}
	if len(a.RawOutput) == 0 || !json.Valid(a.RawOutput) {
		return fmt.Errorf("%w: raw analysis output", ErrInvalidGenerationAnalysis)
	}

	proposalPaths := make(map[BriefFieldPath]struct{}, len(a.ProposedChanges))
	for _, proposal := range a.ProposedChanges {
		if err := proposal.Validate(); err != nil {
			return err
		}
		if _, exists := proposalPaths[proposal.FieldPath]; exists {
			return fmt.Errorf("%w: duplicate field proposal %s", ErrInvalidGenerationAnalysis, proposal.FieldPath)
		}
		proposalPaths[proposal.FieldPath] = struct{}{}
	}

	fieldsToClarify, err := normalizeBriefFieldPaths(a.FieldsToClarify)
	if err != nil {
		return err
	}
	if len(fieldsToClarify) != len(a.FieldsToClarify) {
		return fmt.Errorf("%w: duplicate field to clarify", ErrInvalidGenerationAnalysis)
	}

	switch a.Decision {
	case AnalysisDecisionAskQuestions:
		if len(fieldsToClarify) == 0 {
			return fmt.Errorf("%w: fields to clarify", ErrInvalidGenerationAnalysis)
		}
		if a.OutOfScopeReason != nil {
			return fmt.Errorf("%w: out-of-scope reason", ErrInvalidGenerationAnalysis)
		}
	case AnalysisDecisionReadyForConfirmation:
		if len(fieldsToClarify) > 0 || a.OutOfScopeReason != nil {
			return fmt.Errorf("%w: ready analysis state", ErrInvalidGenerationAnalysis)
		}
	case AnalysisDecisionOutOfScope:
		if a.OutOfScopeReason == nil || normalizeText(*a.OutOfScopeReason) == "" {
			return fmt.Errorf("%w: out-of-scope reason", ErrInvalidGenerationAnalysis)
		}
		if len(fieldsToClarify) > 0 {
			return fmt.Errorf("%w: out-of-scope clarification", ErrInvalidGenerationAnalysis)
		}
	}
	return nil
}

func (a GenerationAnalysis) AllowsQuestionFor(field BriefFieldPath) bool {
	for _, allowed := range a.FieldsToClarify {
		if allowed == field {
			return true
		}
	}
	return false
}

func (a GenerationAnalysis) Clone() GenerationAnalysis {
	clone := a
	clone.ProposedChanges = make([]BriefFieldProposal, 0, len(a.ProposedChanges))
	for _, proposal := range a.ProposedChanges {
		proposalClone := proposal
		proposalClone.Value = append(json.RawMessage(nil), proposal.Value...)
		proposalClone.Reason = cloneStringPointer(proposal.Reason)
		clone.ProposedChanges = append(clone.ProposedChanges, proposalClone)
	}
	clone.FieldsToClarify = append([]BriefFieldPath(nil), a.FieldsToClarify...)
	clone.OutOfScopeReason = cloneStringPointer(a.OutOfScopeReason)
	clone.WarningMessage = cloneStringPointer(a.WarningMessage)
	clone.RawOutput = append(json.RawMessage(nil), a.RawOutput...)
	return clone
}

// RequirementsUpdate is the mutable projection applied to the session after
// an immutable analysis has been validated.
type RequirementsUpdate struct {
	DraftBrief            TargetBrief       `json:"draftBrief"`
	MissingRequiredFields []BriefFieldPath  `json:"missingRequiredFields"`
	Assumptions           []BriefAssumption `json:"assumptions"`
	Conflicts             []BriefConflict   `json:"conflicts"`
}

func (u RequirementsUpdate) Validate(decision AnalysisDecision) error {
	if err := u.DraftBrief.ValidateDraft(); err != nil {
		return err
	}
	if len(u.DraftBrief.Resolution.Assumptions) > 0 || len(u.DraftBrief.Resolution.Conflicts) > 0 {
		return fmt.Errorf("%w: requirements update owns assumptions and conflicts", ErrInvalidRequirementsSession)
	}
	missingFields, err := normalizeBriefFieldPaths(u.MissingRequiredFields)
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
			return ErrGenerationBriefIncomplete
		}
		return u.DraftBrief.ValidateComplete()
	}
	return nil
}

func (u RequirementsUpdate) Clone() RequirementsUpdate {
	clone := u
	clone.DraftBrief = u.DraftBrief.Clone()
	clone.MissingRequiredFields = append([]BriefFieldPath(nil), u.MissingRequiredFields...)
	clone.Assumptions = append([]BriefAssumption(nil), u.Assumptions...)
	clone.Conflicts = cloneBriefConflicts(u.Conflicts)
	return clone
}

func hasUnresolvedBriefConflicts(conflicts []BriefConflict) bool {
	for _, conflict := range conflicts {
		if !conflict.Resolved {
			return true
		}
	}
	return false
}
