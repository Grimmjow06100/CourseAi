package brief

import (
	"fmt"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type BriefFieldEvidence struct {
	FieldPath  BriefFieldPath   `json:"fieldPath"`
	Source     BriefFieldSource `json:"source"`
	Confidence BriefConfidence  `json:"confidence"`
	Confirmed  bool             `json:"confirmed"`
	UpdatedAt  time.Time        `json:"updatedAt"`
}

func (e BriefFieldEvidence) Validate() error {
	if err := e.FieldPath.Validate(); err != nil {
		return err
	}
	if err := e.Source.Validate(); err != nil {
		return err
	}
	if err := e.Confidence.Validate(); err != nil {
		return err
	}
	if e.UpdatedAt.IsZero() {
		return fmt.Errorf("%w: brief evidence timestamp", ErrInvalidTargetBrief)
	}
	return nil
}

type BriefAssumption struct {
	Field          BriefFieldPath `json:"field"`
	Value          string         `json:"value"`
	Reason         string         `json:"reason"`
	AcceptedByUser bool           `json:"acceptedByUser"`
}

func (a BriefAssumption) Validate() error {
	if err := a.Field.Validate(); err != nil {
		return err
	}
	if textutil.CollapseWhitespace(a.Value) == "" || textutil.CollapseWhitespace(a.Reason) == "" {
		return fmt.Errorf("%w: brief assumption", ErrInvalidTargetBrief)
	}
	return nil
}

type BriefConflict struct {
	Fields   []BriefFieldPath `json:"fields"`
	Message  string           `json:"message"`
	Resolved bool             `json:"resolved"`
}

func (c BriefConflict) Validate() error {
	fields, err := NormalizeFieldPaths(c.Fields)
	if err != nil {
		return err
	}
	if len(fields) == 0 || textutil.CollapseWhitespace(c.Message) == "" {
		return fmt.Errorf("%w: brief conflict", ErrInvalidTargetBrief)
	}
	if len(fields) != len(c.Fields) {
		return fmt.Errorf("%w: duplicate conflict field", ErrInvalidTargetBrief)
	}
	return nil
}

type BriefResolution struct {
	ConfirmedByUser bool                 `json:"confirmedByUser"`
	NeedsDiagnostic bool                 `json:"needsDiagnostic"`
	Assumptions     []BriefAssumption    `json:"assumptions"`
	Conflicts       []BriefConflict      `json:"conflicts"`
	Evidence        []BriefFieldEvidence `json:"evidence"`
}

func (r BriefResolution) Validate() error {
	for _, assumption := range r.Assumptions {
		if err := assumption.Validate(); err != nil {
			return err
		}
	}
	for _, conflict := range r.Conflicts {
		if err := conflict.Validate(); err != nil {
			return err
		}
	}
	seenEvidence := make(map[BriefFieldPath]struct{}, len(r.Evidence))
	for _, evidence := range r.Evidence {
		if err := evidence.Validate(); err != nil {
			return err
		}
		if _, exists := seenEvidence[evidence.FieldPath]; exists {
			return fmt.Errorf("%w: duplicate evidence field %s", ErrInvalidTargetBrief, evidence.FieldPath)
		}
		seenEvidence[evidence.FieldPath] = struct{}{}
	}
	return nil
}
