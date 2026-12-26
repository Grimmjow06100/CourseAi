package course

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// Quiz is the same document for a lesson, a module and a whole course. The API
// adds its scope, title and identity, and keeps the answers on the server.
type Quiz struct {
	Questions []QuizQuestion `json:"questions"`
}

type QuizQuestion struct {
	Order    int              `json:"order"`
	Type     QuizQuestionType `json:"type"`
	Question string           `json:"question"`
	Options  []QuizOption     `json:"options"`
	// Answer lists the identifiers of the right options.
	Answer      []string `json:"answer"`
	Explanation string   `json:"explanation"`
	// SourceLessonID is the lesson to review after a mistake in a module or course quiz.
	SourceLessonID *uuid.UUID `json:"sourceLessonId"`
}

type QuizOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type QuizQuestionType string

const (
	QuizQuestionTypeSingleChoice   QuizQuestionType = "single_choice"
	QuizQuestionTypeMultipleChoice QuizQuestionType = "multiple_choice"
	QuizQuestionTypeTrueFalse      QuizQuestionType = "true_false"
)

// QuizQuestionTypes returns the accepted question types.
func QuizQuestionTypes() []QuizQuestionType {
	return []QuizQuestionType{QuizQuestionTypeSingleChoice, QuizQuestionTypeMultipleChoice, QuizQuestionTypeTrueFalse}
}

const maxQuizOptions = 5

// QuestionRange is the number of questions the API expects from one quiz.
type QuestionRange struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

func (r QuestionRange) Validate() error {
	if r.Min < 1 || r.Max < r.Min {
		return fmt.Errorf("%w: question range %d to %d", ErrInvalidQuiz, r.Min, r.Max)
	}
	return nil
}

func (q Quiz) Validate(count QuestionRange) error {
	if err := count.Validate(); err != nil {
		return err
	}
	if len(q.Questions) < count.Min || len(q.Questions) > count.Max {
		return fmt.Errorf("%w: %d questions, want %d to %d", ErrInvalidQuiz, len(q.Questions), count.Min, count.Max)
	}
	statements := make(map[string]struct{}, len(q.Questions))
	for index, question := range q.Questions {
		if question.Order != index+1 {
			return fmt.Errorf("%w: question %d has order %d", ErrInvalidQuiz, index+1, question.Order)
		}
		if err := question.Validate(); err != nil {
			return fmt.Errorf("question %d: %w", index+1, err)
		}
		statement := comparableText(question.Question)
		if _, repeated := statements[statement]; repeated {
			return fmt.Errorf("%w: question %d is repeated", ErrInvalidQuiz, index+1)
		}
		statements[statement] = struct{}{}
	}
	return nil
}

func (q QuizQuestion) Validate() error {
	if !slices.Contains(QuizQuestionTypes(), q.Type) {
		return fmt.Errorf("%w: type %q", ErrInvalidQuiz, q.Type)
	}
	if textutil.CollapseWhitespace(q.Question) == "" || textutil.CollapseWhitespace(q.Explanation) == "" {
		return fmt.Errorf("%w: blank question or explanation", ErrInvalidQuiz)
	}
	if len(q.Options) < 2 || len(q.Options) > maxQuizOptions || (q.Type == QuizQuestionTypeTrueFalse && len(q.Options) != 2) {
		return fmt.Errorf("%w: %d options", ErrInvalidQuiz, len(q.Options))
	}
	ids, texts := make(map[string]struct{}, len(q.Options)), make(map[string]struct{}, len(q.Options))
	for _, option := range q.Options {
		text := comparableText(option.Text)
		if option.ID == "" || option.ID != strings.TrimSpace(option.ID) || text == "" {
			return fmt.Errorf("%w: blank option", ErrInvalidQuiz)
		}
		ids[option.ID], texts[text] = struct{}{}, struct{}{}
	}
	if len(ids) != len(q.Options) || len(texts) != len(q.Options) {
		return fmt.Errorf("%w: duplicate option", ErrInvalidQuiz)
	}
	if len(q.Answer) == 0 || (q.Type != QuizQuestionTypeMultipleChoice && len(q.Answer) != 1) {
		return fmt.Errorf("%w: %d answers for %s", ErrInvalidQuiz, len(q.Answer), q.Type)
	}
	answers := make(map[string]struct{}, len(q.Answer))
	for _, answer := range q.Answer {
		if _, exists := ids[answer]; !exists {
			return fmt.Errorf("%w: answer %q is not an option", ErrInvalidQuiz, answer)
		}
		answers[answer] = struct{}{}
	}
	if len(answers) != len(q.Answer) {
		return fmt.Errorf("%w: duplicate answer", ErrInvalidQuiz)
	}
	return nil
}

// ValidateNotIn refuses a lesson body that gives a question or its explanation.
func (q Quiz) ValidateNotIn(content string) error {
	content = comparableText(content)
	for _, question := range q.Questions {
		if strings.Contains(content, comparableText(question.Question)) || strings.Contains(content, comparableText(question.Explanation)) {
			return fmt.Errorf("%w: the lesson gives question %d", ErrInvalidQuiz, question.Order)
		}
	}
	return nil
}

// ValidateSources checks that each question names a known lesson and that the
// questions are spread: groups are lessons for a module quiz, modules for a
// course quiz. Every group is covered when there are enough questions.
func (q Quiz) ValidateSources(groups [][]uuid.UUID) error {
	groupOf := map[uuid.UUID]int{}
	for index, lessons := range groups {
		for _, lesson := range lessons {
			groupOf[lesson] = index
		}
	}
	covered := make(map[int]int, len(groups))
	for _, question := range q.Questions {
		if question.SourceLessonID == nil {
			return fmt.Errorf("%w: question %d has no source lesson", ErrInvalidQuiz, question.Order)
		}
		group, known := groupOf[*question.SourceLessonID]
		if !known {
			return fmt.Errorf("%w: question %d has an unknown source lesson", ErrInvalidQuiz, question.Order)
		}
		covered[group]++
	}
	if want := min(len(groups), len(q.Questions)); len(covered) < want {
		return fmt.Errorf("%w: questions cover %d of %d parts", ErrInvalidQuiz, len(covered), want)
	}
	return nil
}

func comparableText(text string) string {
	return strings.ToLower(textutil.CollapseWhitespace(text))
}
