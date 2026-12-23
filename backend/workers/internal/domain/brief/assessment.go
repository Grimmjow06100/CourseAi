package brief

import (
	"fmt"
	"slices"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type AssessmentMethod string

const (
	AssessmentQuiz      AssessmentMethod = "quiz"
	AssessmentExercise  AssessmentMethod = "exercise"
	AssessmentProject   AssessmentMethod = "project"
	AssessmentSelfCheck AssessmentMethod = "self_check"
	AssessmentInterview AssessmentMethod = "interview"
)

func (m AssessmentMethod) Validate() error {
	if slices.Contains(assessmentMethodValues, m) {
		return nil
	}
	return fmt.Errorf("%w: assessment method", ErrInvalidTargetBrief)
}

type AssessmentDefinition struct {
	Methods                 []AssessmentMethod   `json:"methods"`
	SuccessCriteria         []string             `json:"successCriteria"`
	PassingCriteria         []string             `json:"passingCriteria"`
	FinalAssessmentRequired bool                 `json:"finalAssessmentRequired"`
	Certification           *CertificationTarget `json:"certification"`
}

func (a AssessmentDefinition) Validate() error {
	if len(uniqueAssessmentMethods(a.Methods)) != len(a.Methods) {
		return fmt.Errorf("%w: duplicate assessment method", ErrInvalidTargetBrief)
	}
	for _, method := range a.Methods {
		if err := method.Validate(); err != nil {
			return err
		}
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

type FinalProjectBrief struct {
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Deliverables   []string `json:"deliverables"`
	Constraints    []string `json:"constraints"`
	RequiredSkills []string `json:"requiredSkills"`
}

func (p FinalProjectBrief) Validate() error {
	if err := domain.RequireNotBlank("final project title", p.Title); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
	}
	if err := domain.RequireNotBlank("final project description", p.Description); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
	}
	if len(textutil.NormalizeNonBlank(p.Deliverables)) == 0 {
		return fmt.Errorf("%w: final project deliverables", ErrInvalidTargetBrief)
	}
	return nil
}

func uniqueAssessmentMethods(values []AssessmentMethod) []AssessmentMethod {
	seen := make(map[AssessmentMethod]struct{}, len(values))
	result := make([]AssessmentMethod, 0, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
