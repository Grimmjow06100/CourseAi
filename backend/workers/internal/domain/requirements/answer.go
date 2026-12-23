package requirements

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type QuestionnaireAnswer struct {
	RoundID         uuid.UUID `json:"roundId"`
	QuestionID      string    `json:"questionId"`
	SelectedValues  []string  `json:"selectedValues"`
	Text            *string   `json:"text"`
	Number          *int64    `json:"number"`
	DurationMinutes *int      `json:"durationMinutes"`
	Boolean         *bool     `json:"boolean"`
}

func (a QuestionnaireAnswer) Values() []string {
	values := textutil.NormalizeNonBlank(a.SelectedValues)
	if a.Boolean != nil {
		values = append(values, fmt.Sprintf("%t", *a.Boolean))
	}
	return values
}

func (a QuestionnaireAnswer) Validate(question QuestionnaireQuestion) error {
	if textutil.CollapseWhitespace(a.QuestionID) != textutil.CollapseWhitespace(question.ID) {
		return fmt.Errorf("%w: question id", ErrInvalidQuestionnaireAnswer)
	}
	if err := a.validateShape(question.Type); err != nil {
		return err
	}
	switch question.Type {
	case QuestionnaireQuestionSingleChoice:
		if len(a.SelectedValues) != 1 || !textutil.Contains(question.optionValues(), a.SelectedValues[0]) {
			return fmt.Errorf("%w: single choice", ErrInvalidQuestionnaireAnswer)
		}
	case QuestionnaireQuestionMultiChoice:
		values := textutil.NormalizeNonBlank(a.SelectedValues)
		if len(values) == 0 || len(values) > question.EffectiveMaxAnswers() {
			return fmt.Errorf("%w: multiple choice count", ErrInvalidQuestionnaireAnswer)
		}
		if len(textutil.Unique(values)) != len(values) {
			return fmt.Errorf("%w: duplicate answer", ErrInvalidQuestionnaireAnswer)
		}
		for _, value := range values {
			if !textutil.Contains(question.optionValues(), value) {
				return fmt.Errorf("%w: option not allowed", ErrInvalidQuestionnaireAnswer)
			}
		}
	case QuestionnaireQuestionFreeText:
		if a.Text == nil || textutil.CollapseWhitespace(*a.Text) == "" {
			return fmt.Errorf("%w: text", ErrInvalidQuestionnaireAnswer)
		}
		if question.MaxLength > 0 && len([]rune(*a.Text)) > question.MaxLength {
			return fmt.Errorf("%w: text length", ErrInvalidQuestionnaireAnswer)
		}
	case QuestionnaireQuestionDuration:
		if a.DurationMinutes == nil || *a.DurationMinutes <= 0 {
			return fmt.Errorf("%w: duration", ErrInvalidQuestionnaireAnswer)
		}
	case QuestionnaireQuestionNumber:
		if a.Number == nil {
			return fmt.Errorf("%w: number", ErrInvalidQuestionnaireAnswer)
		}
	case QuestionnaireQuestionBoolean:
		if a.Boolean == nil {
			return fmt.Errorf("%w: boolean", ErrInvalidQuestionnaireAnswer)
		}
	}
	return nil
}

func (a QuestionnaireAnswer) validateShape(questionType QuestionnaireQuestionType) error {
	if questionType != QuestionnaireQuestionSingleChoice && questionType != QuestionnaireQuestionMultiChoice && len(a.SelectedValues) > 0 {
		return fmt.Errorf("%w: selected values are not allowed", ErrInvalidQuestionnaireAnswer)
	}
	if questionType != QuestionnaireQuestionFreeText && a.Text != nil {
		return fmt.Errorf("%w: text is not allowed", ErrInvalidQuestionnaireAnswer)
	}
	if questionType != QuestionnaireQuestionDuration && a.DurationMinutes != nil {
		return fmt.Errorf("%w: duration is not allowed", ErrInvalidQuestionnaireAnswer)
	}
	if questionType != QuestionnaireQuestionNumber && a.Number != nil {
		return fmt.Errorf("%w: number is not allowed", ErrInvalidQuestionnaireAnswer)
	}
	if questionType != QuestionnaireQuestionBoolean && a.Boolean != nil {
		return fmt.Errorf("%w: boolean is not allowed", ErrInvalidQuestionnaireAnswer)
	}
	return nil
}
