package requirements

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// VerifyAnswers checks that the final brief respects each closed answer. A
// neutral answer leaves the value to the model. When chained questions refine
// the same closed field, the last answer wins.
func (q Questionnaire) VerifyAnswers(final brief.TargetBrief, answers []QuestionnaireAnswer) error {
	byID := make(map[string]QuestionnaireAnswer, len(answers))
	for _, answer := range answers {
		byID[answer.QuestionID] = answer
	}
	closed := map[brief.BriefFieldPath]string{}
	for _, question := range q.Questions {
		answer, answered := byID[question.ID]
		if !answered || answer.IsNeutral() || len(question.TargetFields) == 0 {
			continue
		}
		switch field := question.TargetFields[0]; field {
		case "currentLevel", "targetLevel", "language", "scope.depth":
			if values := answer.Values(); len(values) > 0 {
				closed[field] = values[0]
			}
		case "scope.requiredTechnologies":
			names := make([]string, 0, len(final.Scope.RequiredTechnologies))
			for _, technology := range final.Scope.RequiredTechnologies {
				names = append(names, technology.Name)
			}
			if err := question.verifySelection(answer, names); err != nil {
				return err
			}
		case "scope.forbiddenTechnologies":
			if err := question.verifySelection(answer, final.Scope.ForbiddenTechnologies); err != nil {
				return err
			}
		case "assessment.certification":
			if answer.Boolean != nil && !*answer.Boolean && final.Assessment.Certification != nil {
				return fmt.Errorf("%w: the learner refused a certification", ErrAnswerIgnored)
			}
		}
	}
	for field, actual := range map[brief.BriefFieldPath]string{
		"currentLevel": string(final.CurrentLevel), "targetLevel": string(final.TargetLevel),
		"language": string(final.Language), "scope.depth": string(final.Scope.Depth),
	} {
		if expected, answered := closed[field]; answered && expected != actual {
			return fmt.Errorf("%w: %s is %s, the learner answered %s", ErrAnswerIgnored, field, actual, expected)
		}
	}
	return nil
}

func (q QuestionnaireQuestion) verifySelection(answer QuestionnaireAnswer, names []string) error {
	if q.Type != QuestionnaireQuestionMultiChoice {
		return nil
	}
	for _, option := range q.Options {
		if !textutil.Contains(answer.SelectedValues, option.Value) {
			continue
		}
		if !slices.ContainsFunc(names, func(name string) bool {
			name = textutil.CollapseWhitespace(name)
			return strings.EqualFold(name, option.Value) || strings.EqualFold(name, textutil.CollapseWhitespace(option.Label))
		}) {
			return fmt.Errorf("%w: %s misses %s", ErrAnswerIgnored, q.TargetFields[0], option.Value)
		}
	}
	return nil
}

// Deductions completes the deductions of the final brief with the answered
// fields: the answer is the origin of the value, a neutral one is a default.
func (q Questionnaire) Deductions(reported []brief.FieldDeduction, answers []QuestionnaireAnswer) []brief.FieldDeduction {
	byID := make(map[string]QuestionnaireAnswer, len(answers))
	for _, answer := range answers {
		byID[answer.QuestionID] = answer
	}
	answered := map[brief.BriefFieldPath]brief.BriefFieldSource{}
	order := []brief.BriefFieldPath{}
	for _, question := range q.Questions {
		answer, exists := byID[question.ID]
		if !exists || len(question.TargetFields) == 0 {
			continue
		}
		field := question.TargetFields[0]
		if _, seen := answered[field]; !seen {
			order = append(order, field)
			answered[field] = brief.BriefFieldSourceDefault
		}
		if !answer.IsNeutral() {
			answered[field] = brief.BriefFieldSourceClarification
		}
	}
	result := make([]brief.FieldDeduction, 0, len(reported)+len(order))
	for _, deduction := range reported {
		if _, replaced := answered[deduction.FieldPath]; !replaced {
			result = append(result, deduction)
		}
	}
	for _, field := range order {
		confidence := brief.BriefConfidenceHigh
		if answered[field] == brief.BriefFieldSourceDefault {
			confidence = brief.BriefConfidenceLow
		}
		result = append(result, brief.FieldDeduction{FieldPath: field, Source: answered[field], Confidence: confidence})
	}
	return result
}
