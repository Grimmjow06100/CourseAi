package requirements

import (
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// QuestionnaireAnswer holds the options the learner selected, or their yes or no.
type QuestionnaireAnswer struct {
	QuestionID     string   `json:"questionId"`
	SelectedValues []string `json:"selectedValues"`
	Boolean        *bool    `json:"boolean"`
}

// Values returns the answer in the vocabulary of QuestionCondition.AllowedValues.
func (a QuestionnaireAnswer) Values() []string {
	if a.Boolean != nil {
		return []string{fmt.Sprintf("%t", *a.Boolean)}
	}
	return textutil.NormalizeNonBlank(a.SelectedValues)
}

// IsNeutral reports whether the learner expressed no preference.
func (a QuestionnaireAnswer) IsNeutral() bool {
	return a.Boolean == nil && len(a.SelectedValues) == 1 && IsNeutralOption(a.SelectedValues[0])
}

func (a QuestionnaireAnswer) Validate(question QuestionnaireQuestion) error {
	if a.QuestionID != question.ID {
		return fmt.Errorf("%w: question id", ErrInvalidQuestionnaireAnswer)
	}
	if question.Type == QuestionnaireQuestionBoolean {
		if a.Boolean == nil || len(a.SelectedValues) > 0 {
			return fmt.Errorf("%w: %s expects a boolean", ErrInvalidQuestionnaireAnswer, question.ID)
		}
		return nil
	}
	values := textutil.Unique(a.SelectedValues)
	if a.Boolean != nil || len(values) == 0 || len(values) != len(a.SelectedValues) || len(values) > question.EffectiveMaxAnswers() {
		return fmt.Errorf("%w: %s selection", ErrInvalidQuestionnaireAnswer, question.ID)
	}
	for _, value := range values {
		if !textutil.Contains(question.answerValues(), value) {
			return fmt.Errorf("%w: %s does not offer %s", ErrInvalidQuestionnaireAnswer, question.ID, value)
		}
		if len(values) > 1 && IsNeutralOption(value) {
			return fmt.Errorf("%w: %s combines a neutral option with others", ErrInvalidQuestionnaireAnswer, question.ID)
		}
	}
	return nil
}
