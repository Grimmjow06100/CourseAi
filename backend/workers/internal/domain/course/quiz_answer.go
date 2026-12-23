package course

import (
	"fmt"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type QuizAnswer struct {
	Answer  *string  `json:"answer"`
	Answers []string `json:"answers"`
}

func (a QuizAnswer) ValidateForQuestion(questionType QuizQuestionType, options []QuizOption) error {
	switch questionType {
	case QuizQuestionTypeSingleChoice:
		if len(options) < 2 {
			return fmt.Errorf("%w: single choice question must have at least two options", domain.ErrInvalidCollection)
		}
		return validateSingleAnswer(a, options, "single choice answer")
	case QuizQuestionTypeTrueFalse:
		if len(options) != 2 {
			return fmt.Errorf("%w: true false question must have exactly two options", domain.ErrInvalidCollection)
		}
		return validateSingleAnswer(a, options, "true false answer")
	case QuizQuestionTypeShortAnswer:
		if len(options) > 0 {
			return fmt.Errorf("%w: short answer question cannot have options", domain.ErrInvalidCollection)
		}
		if len(textutil.NormalizeNonBlank(a.Answers)) > 0 {
			return fmt.Errorf("%w: short answer must use answer, not answers", ErrInvalidQuizAnswer)
		}
		return domain.RequireNotBlank("short answer", optionalAnswerValue(a.Answer))
	case QuizQuestionTypeMultipleChoice:
		if a.Answer != nil && strings.TrimSpace(*a.Answer) != "" {
			return fmt.Errorf("%w: multiple choice must use answers, not answer", ErrInvalidQuizAnswer)
		}
		answers := textutil.NormalizeNonBlank(a.Answers)
		if len(answers) == 0 {
			return fmt.Errorf("%w: multiple choice answers", ErrInvalidQuizAnswer)
		}
		if len(options) < 3 {
			return fmt.Errorf("%w: multiple choice question must have at least three options", domain.ErrInvalidCollection)
		}
		if err := validateUniqueQuizAnswers(answers); err != nil {
			return err
		}
		for _, answer := range answers {
			if !quizAnswerMatchesOption(answer, options) {
				return fmt.Errorf("%w: answer does not match an option", ErrInvalidQuizAnswer)
			}
		}
		return nil
	default:
		return questionType.Validate()
	}
}

func validateSingleAnswer(answer QuizAnswer, options []QuizOption, fieldName string) error {
	if len(textutil.NormalizeNonBlank(answer.Answers)) > 0 {
		return fmt.Errorf("%w: %s must use answer, not answers", ErrInvalidQuizAnswer, fieldName)
	}
	value := optionalAnswerValue(answer.Answer)
	if err := domain.RequireNotBlank(fieldName, value); err != nil {
		return err
	}
	if len(options) == 0 {
		return fmt.Errorf("%w: %s options", domain.ErrInvalidCollection, fieldName)
	}
	if !quizAnswerMatchesOption(value, options) {
		return fmt.Errorf("%w: answer does not match an option", ErrInvalidQuizAnswer)
	}
	return nil
}

func optionalAnswerValue(value *string) string {
	if value == nil {
		return ""
	}
	return textutil.CollapseWhitespace(*value)
}

func quizAnswerMatchesOption(answer string, options []QuizOption) bool {
	normalizedAnswer := textutil.CollapseWhitespace(answer)
	for _, option := range options {
		if strings.EqualFold(normalizedAnswer, textutil.CollapseWhitespace(option.Text)) {
			return true
		}
	}
	return false
}

func normalizeQuizAnswer(answer QuizAnswer) QuizAnswer {
	answer.Answer = trimOptionalString(answer.Answer)
	answer.Answers = textutil.NormalizeNonBlank(answer.Answers)
	return answer
}

func trimOptionalString(value *string) *string {
	if value == nil {
		return nil
	}

	normalized := textutil.CollapseWhitespace(*value)
	if normalized == "" {
		return nil
	}
	return &normalized
}

func validateUniqueQuizAnswers(answers []string) error {
	seen := make(map[string]struct{}, len(answers))
	for _, answer := range answers {
		normalizedAnswer := strings.ToLower(textutil.CollapseWhitespace(answer))
		if normalizedAnswer == "" {
			continue
		}
		if _, ok := seen[normalizedAnswer]; ok {
			return fmt.Errorf("%w: duplicate multiple choice answer", ErrInvalidQuizAnswer)
		}
		seen[normalizedAnswer] = struct{}{}
	}
	return nil
}
