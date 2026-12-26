package brief

import (
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// AssessmentDefinition says what the quizzes must verify. The passing score is a
// server constant, so it never belongs to the brief.
type AssessmentDefinition struct {
	SuccessCriteria []string             `json:"successCriteria"`
	Certification   *CertificationTarget `json:"certification"`
}

func (a AssessmentDefinition) Validate() error {
	if len(textutil.NormalizeNonBlank(a.SuccessCriteria)) == 0 {
		return fmt.Errorf("%w: success criteria", ErrInvalidTargetBrief)
	}
	if a.Certification != nil && textutil.CollapseWhitespace(a.Certification.Name) == "" {
		return fmt.Errorf("%w: certification name", ErrInvalidTargetBrief)
	}
	return nil
}

type CertificationTarget struct {
	Name         string  `json:"name"`
	Version      *string `json:"version"`
	ReferenceURL *string `json:"referenceUrl"`
}
