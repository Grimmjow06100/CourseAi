package brief

import (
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

// FieldDeduction explains where the value of one brief field comes from. The
// value itself is only in the brief.
type FieldDeduction struct {
	FieldPath  BriefFieldPath   `json:"fieldPath"`
	Source     BriefFieldSource `json:"source"`
	Confidence BriefConfidence  `json:"confidence"`
	Reason     string           `json:"reason"`
}

func (d FieldDeduction) Validate() error {
	if err := d.FieldPath.Validate(); err != nil {
		return err
	}
	if err := d.Source.Validate(); err != nil {
		return err
	}
	return d.Confidence.Validate()
}

type BriefFieldSource string

const (
	BriefFieldSourceExplicit      BriefFieldSource = "explicit"
	BriefFieldSourceClarification BriefFieldSource = "clarification"
	BriefFieldSourceInferred      BriefFieldSource = "inferred"
	BriefFieldSourceDefault       BriefFieldSource = "default"
	BriefFieldSourceUserEdit      BriefFieldSource = "user_edit"
)

func (s BriefFieldSource) Validate() error {
	if slices.Contains(briefFieldSourceValues, s) {
		return nil
	}
	return fmt.Errorf("%w: brief field source", ErrInvalidFieldDeduction)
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
	return fmt.Errorf("%w: brief confidence", ErrInvalidFieldDeduction)
}
