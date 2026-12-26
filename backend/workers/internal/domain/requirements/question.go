package requirements

import (
	"fmt"
	"slices"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type QuestionnaireQuestion struct {
	ID           string                    `json:"id"`
	TargetFields []brief.BriefFieldPath    `json:"targetFields"`
	Type         QuestionnaireQuestionType `json:"type"`
	Question     string                    `json:"question"`
	Required     bool                      `json:"required"`
	Priority     int                       `json:"priority"`
	Options      []QuestionnaireOption     `json:"options"`
	DependsOn    *QuestionCondition        `json:"dependsOn"`
	MaxAnswers   int                       `json:"maxAnswers"`
}

type QuestionnaireOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type QuestionnaireQuestionType string

const (
	QuestionnaireQuestionSingleChoice QuestionnaireQuestionType = "single_choice"
	QuestionnaireQuestionMultiChoice  QuestionnaireQuestionType = "multi_choice"
	QuestionnaireQuestionBoolean      QuestionnaireQuestionType = "boolean"
)

func (t QuestionnaireQuestionType) Validate() error {
	if slices.Contains(questionnaireQuestionTypeValues, t) {
		return nil
	}
	return fmt.Errorf("%w: question type", ErrInvalidQuestionnaire)
}

// QuestionCondition shows a question only for some answers of an earlier one.
// The answers of a boolean parent are written "true" and "false".
type QuestionCondition struct {
	QuestionID    string   `json:"questionId"`
	AllowedValues []string `json:"allowedValues"`
}

func (q QuestionnaireQuestion) Validate(policy QuestionnairePolicy) error {
	if err := domain.RequireNotBlank("question id", q.ID); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaire, err)
	}
	if err := domain.RequireNotBlank("question text", q.Question); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaire, err)
	}
	if len([]rune(q.Question)) > policy.MaxQuestionLength {
		return fmt.Errorf("%w: question length", ErrInvalidQuestionnaire)
	}
	if err := q.Type.Validate(); err != nil {
		return err
	}
	if q.Priority < 0 {
		return fmt.Errorf("%w: question priority", ErrInvalidQuestionnaire)
	}
	if q.DependsOn != nil && (textutil.CollapseWhitespace(q.DependsOn.QuestionID) == "" || len(textutil.Unique(q.DependsOn.AllowedValues)) == 0) {
		return fmt.Errorf("%w: condition of %s", ErrInvalidQuestionnaireDependency, q.ID)
	}
	if err := q.validateOptions(policy); err != nil {
		return err
	}
	return q.validateTarget()
}

func (q QuestionnaireQuestion) validateOptions(policy QuestionnairePolicy) error {
	if q.Type == QuestionnaireQuestionBoolean {
		if len(q.Options) != 0 || q.MaxAnswers != 0 {
			return fmt.Errorf("%w: a boolean question has no options", ErrInvalidQuestionnaire)
		}
		return nil
	}
	if len(q.Options) < 2 || len(q.Options) > policy.MaxOptionsPerQuestion {
		return fmt.Errorf("%w: %s must offer 2 to %d options", ErrInvalidQuestionnaire, q.ID, policy.MaxOptionsPerQuestion)
	}
	seen := make(map[string]struct{}, len(q.Options))
	for _, option := range q.Options {
		if option.Value == "" || option.Value != textutil.CollapseWhitespace(option.Value) || textutil.CollapseWhitespace(option.Label) == "" {
			return fmt.Errorf("%w: option of %s", ErrInvalidQuestionnaire, q.ID)
		}
		if len([]rune(option.Value)) > policy.MaxOptionLength || len([]rune(option.Label)) > policy.MaxOptionLength {
			return fmt.Errorf("%w: option length", ErrInvalidQuestionnaire)
		}
		if _, exists := seen[option.Value]; exists {
			return fmt.Errorf("%w: duplicate option %s", ErrInvalidQuestionnaire, option.Value)
		}
		seen[option.Value] = struct{}{}
	}
	if q.MaxAnswers < 0 || q.MaxAnswers > len(q.Options) || (q.Type == QuestionnaireQuestionSingleChoice && q.MaxAnswers > 1) {
		return fmt.Errorf("%w: max answers of %s", ErrInvalidQuestionnaire, q.ID)
	}
	return nil
}

// validateTarget ties a question to one field, asks it in the form that field
// accepts, and leaves the learner a way not to choose on an open subject.
func (q QuestionnaireQuestion) validateTarget() error {
	if len(q.TargetFields) != 1 {
		return fmt.Errorf("%w: %s must target exactly one field", ErrInvalidQuestionnaire, q.ID)
	}
	field := q.TargetFields[0]
	if err := field.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidQuestionnaire, err)
	}
	if !slices.Contains(questionTypesFor(field), q.Type) {
		return fmt.Errorf("%w: field %s does not accept a %s question", ErrInvalidQuestionnaire, field, q.Type)
	}
	if q.Type == QuestionnaireQuestionBoolean {
		return nil
	}
	if closed := brief.ClosedFieldValues(field); closed != nil {
		for _, option := range q.Options {
			if !IsNeutralOption(option.Value) && !slices.Contains(closed, option.Value) {
				return fmt.Errorf("%w: %s is not a value of %s", ErrInvalidQuestionnaire, option.Value, field)
			}
		}
		return nil
	}
	if !slices.ContainsFunc(q.Options, func(option QuestionnaireOption) bool { return IsNeutralOption(option.Value) }) {
		return fmt.Errorf("%w: %s needs a neutral option", ErrInvalidQuestionnaire, q.ID)
	}
	return nil
}

// questionTypesFor returns no type for the fields that the model writes itself.
func questionTypesFor(field brief.BriefFieldPath) []QuestionnaireQuestionType {
	switch field {
	case "title", "synopsis":
		return nil
	case "currentLevel", "targetLevel", "language", "scope.depth":
		return []QuestionnaireQuestionType{QuestionnaireQuestionSingleChoice}
	case "scope.requiredTechnologies", "scope.forbiddenTechnologies", "learner.setup":
		return []QuestionnaireQuestionType{QuestionnaireQuestionMultiChoice, QuestionnaireQuestionBoolean}
	default:
		return questionnaireQuestionTypeValues
	}
}

func (q QuestionnaireQuestion) EffectiveMaxAnswers() int {
	if q.Type == QuestionnaireQuestionSingleChoice {
		return 1
	}
	if q.MaxAnswers > 0 {
		return q.MaxAnswers
	}
	return len(q.Options)
}

// IsApplicable reports whether the question is shown for the accepted answers.
func (q QuestionnaireQuestion) IsApplicable(answers map[string]QuestionnaireAnswer) bool {
	if q.DependsOn == nil {
		return true
	}
	answer, exists := answers[q.DependsOn.QuestionID]
	return exists && slices.ContainsFunc(answer.Values(), func(value string) bool {
		return textutil.Contains(q.DependsOn.AllowedValues, value)
	})
}

func (q QuestionnaireQuestion) answerValues() []string {
	if q.Type == QuestionnaireQuestionBoolean {
		return []string{"true", "false"}
	}
	values := make([]string, 0, len(q.Options))
	for _, option := range q.Options {
		values = append(values, option.Value)
	}
	return values
}
