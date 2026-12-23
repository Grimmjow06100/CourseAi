package course

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
	"github.com/google/uuid"
)

type Quiz struct {
	ID          uuid.UUID       `json:"id"`
	LessonID    uuid.UUID       `json:"lessonId"`
	Type        QuizType        `json:"type"`
	Difficulty  Difficulty      `json:"difficulty"`
	Title       string          `json:"title"`
	Objective   string          `json:"objective"`
	Questions   []QuizQuestion  `json:"questions"`
	RawAIOutput json.RawMessage `json:"rawAiOutput"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

func (q Quiz) Validate() error {
	if q.ID == uuid.Nil {
		return fmt.Errorf("%w: quiz id", domain.ErrBlankField)
	}
	if q.LessonID == uuid.Nil {
		return fmt.Errorf("%w: lesson id", domain.ErrBlankField)
	}
	if err := q.Type.Validate(); err != nil {
		return err
	}
	if err := q.Difficulty.Validate(); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("quiz title", q.Title); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("quiz objective", q.Objective); err != nil {
		return err
	}
	if len(q.Questions) == 0 {
		return fmt.Errorf("%w: quiz questions", domain.ErrInvalidCollection)
	}
	if err := validateContiguousQuizQuestionOrders(q.Questions); err != nil {
		return err
	}
	for _, question := range q.Questions {
		if err := question.Validate(); err != nil {
			return err
		}
		if err := q.validateQuestionMatchesQuizType(question); err != nil {
			return err
		}
	}
	return nil
}

func (q Quiz) validateQuestionMatchesQuizType(question QuizQuestion) error {
	if q.Type == QuizTypeMixed {
		return nil
	}
	if string(q.Type) != string(question.Type) {
		return fmt.Errorf("%w: quiz type %s does not accept question type %s", ErrInvalidQuizQuestionType, q.Type, question.Type)
	}
	return nil
}

type QuizType string

const (
	QuizTypeSingleChoice   QuizType = "single_choice"
	QuizTypeMultipleChoice QuizType = "multiple_choice"
	QuizTypeTrueFalse      QuizType = "true_false"
	QuizTypeShortAnswer    QuizType = "short_answer"
	QuizTypeMixed          QuizType = "mixed"
)

func (t QuizType) Validate() error {
	switch t {
	case QuizTypeSingleChoice, QuizTypeMultipleChoice, QuizTypeTrueFalse, QuizTypeShortAnswer, QuizTypeMixed:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidQuizType, t)
	}
}

type QuizQuestion struct {
	Order      int              `json:"order"`
	Type       QuizQuestionType `json:"type"`
	Question   string           `json:"question"`
	Options    []QuizOption     `json:"options"`
	Answer     QuizAnswer       `json:"answer"`
	Correction string           `json:"correction"`
}

func (q QuizQuestion) Validate() error {
	if err := domain.ValidatePositiveInt("quiz question order", q.Order); err != nil {
		return err
	}
	if err := q.Type.Validate(); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("quiz question", q.Question); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("quiz correction", q.Correction); err != nil {
		return err
	}
	if err := validateContiguousQuizOptionOrders(q.Options); err != nil {
		return err
	}
	for _, option := range q.Options {
		if err := option.Validate(); err != nil {
			return err
		}
	}
	return q.Answer.ValidateForQuestion(q.Type, q.Options)
}

type QuizQuestionType string

const (
	QuizQuestionTypeSingleChoice   QuizQuestionType = "single_choice"
	QuizQuestionTypeMultipleChoice QuizQuestionType = "multiple_choice"
	QuizQuestionTypeTrueFalse      QuizQuestionType = "true_false"
	QuizQuestionTypeShortAnswer    QuizQuestionType = "short_answer"
)

func (t QuizQuestionType) Validate() error {
	switch t {
	case QuizQuestionTypeSingleChoice,
		QuizQuestionTypeMultipleChoice,
		QuizQuestionTypeTrueFalse,
		QuizQuestionTypeShortAnswer:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidQuizQuestionType, t)
	}
}

type QuizOption struct {
	Order int    `json:"order"`
	Text  string `json:"text"`
}

func (o QuizOption) Validate() error {
	if err := domain.ValidatePositiveInt("quiz option order", o.Order); err != nil {
		return err
	}
	return domain.RequireNotBlank("quiz option text", o.Text)
}

type NewQuizParams struct {
	LessonID   uuid.UUID
	Type       QuizType
	Difficulty Difficulty
	Title      string
	Objective  string
	Questions  []QuizQuestion
}

func NewQuiz(params NewQuizParams) (Quiz, error) {
	return NewQuizAt(params, time.Now())
}

func NewQuizAt(params NewQuizParams, now time.Time) (Quiz, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return Quiz{}, fmt.Errorf("%w: %v", domain.ErrNewUUIDCreation, err)
	}

	quiz := Quiz{
		ID:         id,
		LessonID:   params.LessonID,
		Type:       params.Type,
		Difficulty: params.Difficulty,
		Title:      textutil.CollapseWhitespace(params.Title),
		Objective:  textutil.CollapseWhitespace(params.Objective),
		Questions:  normalizeQuizQuestions(params.Questions),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := quiz.Validate(); err != nil {
		return Quiz{}, err
	}
	return quiz, nil
}

func normalizeQuizQuestions(questions []QuizQuestion) []QuizQuestion {
	normalized := make([]QuizQuestion, 0, len(questions))
	for _, question := range questions {
		normalized = append(normalized, normalizeQuizQuestion(question))
	}
	return normalized
}

func normalizeQuizQuestion(question QuizQuestion) QuizQuestion {
	question.Question = textutil.CollapseWhitespace(question.Question)
	question.Correction = strings.TrimSpace(question.Correction)
	question.Options = normalizeQuizOptions(question.Options)
	question.Answer = normalizeQuizAnswer(question.Answer)
	return question
}

func normalizeQuizOptions(options []QuizOption) []QuizOption {
	normalized := make([]QuizOption, 0, len(options))
	for _, option := range options {
		option.Text = textutil.CollapseWhitespace(option.Text)
		normalized = append(normalized, option)
	}
	return normalized
}

func validateContiguousQuizQuestionOrders(questions []QuizQuestion) error {
	seen := make(map[int]struct{}, len(questions))
	for _, question := range questions {
		if question.Order <= 0 {
			return fmt.Errorf("%w: quiz question order", domain.ErrInvalidOrder)
		}
		if _, ok := seen[question.Order]; ok {
			return ErrDuplicateQuestionOrder
		}
		seen[question.Order] = struct{}{}
	}
	for order := 1; order <= len(questions); order++ {
		if _, ok := seen[order]; !ok {
			return fmt.Errorf("%w: quiz question orders must start at 1 and be contiguous", domain.ErrInvalidCollection)
		}
	}
	return nil
}

func validateContiguousQuizOptionOrders(options []QuizOption) error {
	seen := make(map[int]struct{}, len(options))
	for _, option := range options {
		if option.Order <= 0 {
			return fmt.Errorf("%w: quiz option order", domain.ErrInvalidOrder)
		}
		if _, ok := seen[option.Order]; ok {
			return ErrDuplicateOptionOrder
		}
		seen[option.Order] = struct{}{}
	}
	for order := 1; order <= len(options); order++ {
		if _, ok := seen[order]; !ok {
			return fmt.Errorf("%w: quiz option orders must start at 1 and be contiguous", domain.ErrInvalidCollection)
		}
	}
	return nil
}

func ParseQuizType(value string) (QuizType, error) {
	quizType := QuizType(strings.ToLower(strings.TrimSpace(value)))
	if err := quizType.Validate(); err != nil {
		return "", err
	}
	return quizType, nil
}

func ParseQuizQuestionType(value string) (QuizQuestionType, error) {
	questionType := QuizQuestionType(strings.ToLower(strings.TrimSpace(value)))
	if err := questionType.Validate(); err != nil {
		return "", err
	}
	return questionType, nil
}
