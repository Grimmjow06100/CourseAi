package domain

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

type QuestionnaireQuestionType string

const (
	QuestionnaireQuestionSingleChoice QuestionnaireQuestionType = "single_choice"
	QuestionnaireQuestionMultiChoice  QuestionnaireQuestionType = "multi_choice"
	QuestionnaireQuestionFreeText     QuestionnaireQuestionType = "free_text"
	QuestionnaireQuestionDuration     QuestionnaireQuestionType = "duration"
	QuestionnaireQuestionNumber       QuestionnaireQuestionType = "number"
	QuestionnaireQuestionBoolean      QuestionnaireQuestionType = "boolean"
)

func (t QuestionnaireQuestionType) Validate() error {
	if slices.Contains(questionnaireQuestionTypeValues, t) {
		return nil
	}
	return fmt.Errorf("%w: question type", ErrInvalidQuestionnaire)
}

type QuestionCondition struct {
	QuestionID    string   `json:"questionId"`
	AllowedValues []string `json:"allowedValues"`
}

func (c QuestionCondition) Validate() error {
	if err := requireNotBlank("condition question id", c.QuestionID); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaireDependency, err)
	}
	if len(uniqueStrings(c.AllowedValues)) == 0 {
		return fmt.Errorf("%w: condition values", ErrInvalidQuestionnaireDependency)
	}
	return nil
}

type QuestionnaireOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type QuestionnaireQuestion struct {
	ID           string                    `json:"id"`
	TargetFields []BriefFieldPath          `json:"targetFields"`
	Type         QuestionnaireQuestionType `json:"type"`
	Question     string                    `json:"question"`
	Required     bool                      `json:"required"`
	Priority     int                       `json:"priority"`
	Options      []QuestionnaireOption     `json:"options"`
	DependsOn    *QuestionCondition        `json:"dependsOn"`
	MaxAnswers   int                       `json:"maxAnswers"`
	MaxLength    int                       `json:"maxLength"`
}

// QuestionnaireDraft is an AI-produced set of questions that has not yet
// been assigned a persisted round identity.
type QuestionnaireDraft struct {
	Version       int                     `json:"version"`
	Questions     []QuestionnaireQuestion `json:"questions"`
	RawOutput     []byte                  `json:"rawOutput"`
	PromptVersion string                  `json:"promptVersion"`
}

func (d QuestionnaireDraft) Validate(policy QuestionnairePolicy, previouslyAsked []string) error {
	if d.Version <= 0 {
		return fmt.Errorf("%w: questionnaire draft version", ErrInvalidQuestionnaire)
	}
	if normalizeText(d.PromptVersion) == "" || len(d.RawOutput) == 0 || !json.Valid(d.RawOutput) {
		return fmt.Errorf("%w: questionnaire draft metadata", ErrInvalidQuestionnaire)
	}
	return (QuestionnaireRound{Questions: d.Questions}).ValidatePayload(policy, previouslyAsked)
}

func (d QuestionnaireDraft) Clone() QuestionnaireDraft {
	clone := d
	clone.Questions = make([]QuestionnaireQuestion, 0, len(d.Questions))
	for _, question := range d.Questions {
		questionClone := question
		questionClone.TargetFields = append([]BriefFieldPath(nil), question.TargetFields...)
		questionClone.Options = append([]QuestionnaireOption(nil), question.Options...)
		questionClone.DependsOn = cloneQuestionCondition(question.DependsOn)
		clone.Questions = append(clone.Questions, questionClone)
	}
	clone.RawOutput = append([]byte(nil), d.RawOutput...)
	return clone
}

// ValidateTargetBriefField rejects fields that are not part of the canonical
// brief. The model must not be able to invent arbitrary paths that the
// application cannot persist or use to build a course.
func ValidateTargetBriefField(field string) error {
	if slices.Contains(targetBriefFieldPaths, BriefFieldPath(normalizeText(field))) {
		return nil
	}
	return fmt.Errorf("%w: unsupported target field %s", ErrInvalidQuestionnaire, field)
}

func (q QuestionnaireQuestion) Validate(policy QuestionnairePolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	if err := requireNotBlank("question id", q.ID); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaire, err)
	}
	if err := requireNotBlank("question text", q.Question); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaire, err)
	}
	if len([]rune(q.Question)) > policy.MaxQuestionLength {
		return fmt.Errorf("%w: question length", ErrInvalidQuestionnaire)
	}
	targetFields, err := normalizeBriefFieldPaths(q.TargetFields)
	if err != nil {
		return err
	}
	if len(targetFields) == 0 {
		return fmt.Errorf("%w: target fields", ErrInvalidQuestionnaire)
	}
	if len(targetFields) != len(q.TargetFields) {
		return fmt.Errorf("%w: duplicate target field", ErrInvalidQuestionnaire)
	}
	for _, field := range targetFields {
		if err := field.Validate(); err != nil {
			return err
		}
	}
	if err := q.Type.Validate(); err != nil {
		return err
	}
	if q.Priority < 0 {
		return fmt.Errorf("%w: question priority", ErrInvalidQuestionnaire)
	}
	if q.MaxLength < 0 || q.MaxLength > policy.MaxAnswerLength {
		return fmt.Errorf("%w: answer length", ErrInvalidQuestionnaire)
	}
	switch q.Type {
	case QuestionnaireQuestionSingleChoice, QuestionnaireQuestionMultiChoice:
		if len(q.Options) < 2 || len(q.Options) > policy.MaxOptionsPerQuestion {
			return fmt.Errorf("%w: question options", ErrInvalidQuestionnaire)
		}
		seen := make(map[string]struct{}, len(q.Options))
		for _, option := range q.Options {
			value := normalizeText(option.Value)
			label := normalizeText(option.Label)
			if value == "" || label == "" {
				return fmt.Errorf("%w: question option", ErrInvalidQuestionnaire)
			}
			if len([]rune(value)) > policy.MaxOptionLength || len([]rune(label)) > policy.MaxOptionLength {
				return fmt.Errorf("%w: option length", ErrInvalidQuestionnaire)
			}
			if _, exists := seen[value]; exists {
				return fmt.Errorf("%w: duplicate question option %s", ErrInvalidQuestionnaire, value)
			}
			seen[value] = struct{}{}
		}
		if q.Type == QuestionnaireQuestionSingleChoice && q.MaxAnswers > 1 {
			return fmt.Errorf("%w: single choice max answers", ErrInvalidQuestionnaire)
		}
		if q.MaxAnswers < 0 || q.MaxAnswers > len(q.Options) {
			return fmt.Errorf("%w: max answers", ErrInvalidQuestionnaire)
		}
	default:
		if len(q.Options) != 0 || q.MaxAnswers != 0 {
			return fmt.Errorf("%w: options not allowed", ErrInvalidQuestionnaire)
		}
	}
	if q.DependsOn != nil {
		return q.DependsOn.Validate()
	}
	return nil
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

func (q QuestionnaireQuestion) IsApplicable(answers map[string]QuestionnaireAnswer) bool {
	if q.DependsOn == nil {
		return true
	}
	answer, exists := answers[q.DependsOn.QuestionID]
	if !exists {
		return false
	}
	for _, value := range answer.Values() {
		if containsString(q.DependsOn.AllowedValues, value) {
			return true
		}
	}
	return false
}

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
	values := normalizeStringSlice(a.SelectedValues)
	if a.Boolean != nil {
		values = append(values, fmt.Sprintf("%t", *a.Boolean))
	}
	return values
}

func (a QuestionnaireAnswer) Validate(question QuestionnaireQuestion) error {
	if normalizeText(a.QuestionID) != normalizeText(question.ID) {
		return fmt.Errorf("%w: question id", ErrInvalidQuestionnaireAnswer)
	}
	if err := a.validateShape(question.Type); err != nil {
		return err
	}
	switch question.Type {
	case QuestionnaireQuestionSingleChoice:
		if len(a.SelectedValues) != 1 || !containsString(question.optionValues(), a.SelectedValues[0]) {
			return fmt.Errorf("%w: single choice", ErrInvalidQuestionnaireAnswer)
		}
	case QuestionnaireQuestionMultiChoice:
		values := normalizeStringSlice(a.SelectedValues)
		if len(values) == 0 || len(values) > question.EffectiveMaxAnswers() {
			return fmt.Errorf("%w: multiple choice count", ErrInvalidQuestionnaireAnswer)
		}
		if len(uniqueStrings(values)) != len(values) {
			return fmt.Errorf("%w: duplicate answer", ErrInvalidQuestionnaireAnswer)
		}
		for _, value := range values {
			if !containsString(question.optionValues(), value) {
				return fmt.Errorf("%w: option not allowed", ErrInvalidQuestionnaireAnswer)
			}
		}
	case QuestionnaireQuestionFreeText:
		if a.Text == nil || normalizeText(*a.Text) == "" {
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
