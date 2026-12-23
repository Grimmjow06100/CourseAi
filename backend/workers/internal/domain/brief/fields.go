package brief

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// BriefFieldPath identifies one field of the canonical target brief.
type BriefFieldPath string

// Validate rejects fields that are not part of the canonical brief. The model
// must not be able to invent paths that the API cannot persist.
func (p BriefFieldPath) Validate() error {
	normalized := textutil.CollapseWhitespace(string(p))
	if normalized == "" || normalized != string(p) {
		return fmt.Errorf("%w: non-canonical target field %q", ErrInvalidFieldPath, p)
	}
	if !slices.Contains(targetBriefFieldPaths, p) {
		return fmt.Errorf("%w: unsupported target field %s", ErrInvalidFieldPath, p)
	}
	return nil
}

func NormalizeFieldPaths(values []BriefFieldPath) ([]BriefFieldPath, error) {
	seen := make(map[BriefFieldPath]struct{}, len(values))
	result := make([]BriefFieldPath, 0, len(values))
	for _, value := range values {
		normalized := BriefFieldPath(textutil.CollapseWhitespace(string(value)))
		if err := normalized.Validate(); err != nil {
			return nil, err
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	return result, nil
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
			return fmt.Errorf("%w: known field value", ErrInvalidFieldProposal)
		}
	} else if len(p.Value) > 0 && !json.Valid(p.Value) {
		return fmt.Errorf("%w: field value", ErrInvalidFieldProposal)
	}
	return nil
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
	return fmt.Errorf("%w: field assessment status", ErrInvalidFieldProposal)
}

type BriefFieldSource string

const (
	BriefFieldSourceExplicit      BriefFieldSource = "explicit"
	BriefFieldSourceClarification BriefFieldSource = "clarification"
	BriefFieldSourceInferred      BriefFieldSource = "inferred"
	BriefFieldSourceDefault       BriefFieldSource = "default"
)

func (s BriefFieldSource) Validate() error {
	if slices.Contains(briefFieldSourceValues, s) {
		return nil
	}
	return fmt.Errorf("%w: brief field source", ErrInvalidFieldProposal)
}

type BriefConfidence string

const (
	BriefConfidenceLow    BriefConfidence = "low"
	BriefConfidenceMedium BriefConfidence = "medium"
	BriefConfidenceHigh   BriefConfidence = "high"
)

func (c BriefConfidence) Validate() error {
	if slices.Contains(briefConfidenceValues, c) {
		return nil
	}
	return fmt.Errorf("%w: brief confidence", ErrInvalidFieldProposal)
}
