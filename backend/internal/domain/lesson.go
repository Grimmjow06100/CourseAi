package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type NewLessonParams struct {
	ModuleID                 uuid.UUID
	Order                    int
	Title                    string
	Type                     LessonType
	EstimatedDurationMinutes int
	LearningGoal             string
	RequiresDiagram          bool
	TechnicalKeywords        []string
}

type Lesson struct {
	ID                       uuid.UUID
	ModuleID                 uuid.UUID
	Order                    int
	Title                    string
	Type                     LessonType
	EstimatedDurationMinutes int
	LearningGoal             string
	RequiresDiagram          bool
	TechnicalKeywords        []string
	ContentMarkdown          *string
	RawContentOutput         json.RawMessage
	CompletedAt              *time.Time
	Exercises                []Exercise
	Quizzes                  []Quiz
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

func NewLesson(params NewLessonParams) (Lesson, error) {
	return NewLessonAt(params, time.Now())
}

func NewLessonAt(params NewLessonParams, now time.Time) (Lesson, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return Lesson{}, fmt.Errorf("%w: %v", ErrNewUUIDCreation, err)
	}

	lesson := Lesson{
		ID:                       id,
		ModuleID:                 params.ModuleID,
		Order:                    params.Order,
		Title:                    normalizeText(params.Title),
		Type:                     params.Type,
		EstimatedDurationMinutes: params.EstimatedDurationMinutes,
		LearningGoal:             normalizeText(params.LearningGoal),
		RequiresDiagram:          params.RequiresDiagram,
		TechnicalKeywords:        normalizeStringSlice(params.TechnicalKeywords),
		CreatedAt:                now,
		UpdatedAt:                now,
	}

	if err := lesson.Validate(); err != nil {
		return Lesson{}, err
	}
	return lesson, nil
}

func (l Lesson) Validate() error {
	if l.ID == uuid.Nil {
		return fmt.Errorf("%w: lesson id", ErrBlankField)
	}
	if l.ModuleID == uuid.Nil {
		return fmt.Errorf("%w: module id", ErrBlankField)
	}
	if err := validatePositiveInt("lesson order", l.Order); err != nil {
		return err
	}
	if err := requireNotBlank("lesson title", l.Title); err != nil {
		return err
	}
	if err := l.Type.Validate(); err != nil {
		return err
	}
	if l.EstimatedDurationMinutes <= 0 {
		return ErrInvalidDuration
	}
	if err := requireNotBlank("learning goal", l.LearningGoal); err != nil {
		return err
	}
	if l.ContentMarkdown != nil && strings.TrimSpace(*l.ContentMarkdown) == "" {
		return fmt.Errorf("%w: content markdown", ErrBlankField)
	}
	if l.CompletedAt != nil && !l.HasGeneratedContent() {
		return ErrLessonContentRequired
	}
	for _, exercise := range l.Exercises {
		if exercise.LessonID != l.ID {
			return fmt.Errorf("%w: exercise lesson id does not match lesson id", ErrInvalidCollection)
		}
		if err := exercise.Validate(); err != nil {
			return err
		}
	}
	for _, quiz := range l.Quizzes {
		if quiz.LessonID != l.ID {
			return fmt.Errorf("%w: quiz lesson id does not match lesson id", ErrInvalidCollection)
		}
		if err := quiz.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (l *Lesson) AttachContent(markdown string) error {
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return fmt.Errorf("%w: content markdown", ErrBlankField)
	}
	l.ContentMarkdown = &markdown
	l.CompletedAt = nil
	l.UpdatedAt = time.Now()
	return nil
}

func (l Lesson) HasContent() bool {
	return l.HasGeneratedContent()
}

// HasGeneratedContent reports whether the lesson has Markdown or at least one
// structured activity that can be presented to the learner.
func (l Lesson) HasGeneratedContent() bool {
	return (l.ContentMarkdown != nil && strings.TrimSpace(*l.ContentMarkdown) != "") ||
		len(l.Exercises) > 0 ||
		len(l.Quizzes) > 0
}

// IsCompleted reports whether the learner completed a lesson with generated content.
func (l Lesson) IsCompleted() bool {
	return l.CompletedAt != nil && l.HasGeneratedContent()
}

// MarkCompleted marks a generated lesson as completed by the learner.
func (l *Lesson) MarkCompleted() error {
	return l.MarkCompletedAt(time.Now())
}

// MarkCompletedAt marks a generated lesson as completed at a deterministic time.
func (l *Lesson) MarkCompletedAt(now time.Time) error {
	if !l.HasGeneratedContent() {
		return ErrLessonContentRequired
	}
	if now.IsZero() {
		now = time.Now()
	}
	l.CompletedAt = &now
	l.UpdatedAt = now
	return nil
}

// MarkIncomplete clears learner completion when lesson content changes.
func (l *Lesson) MarkIncomplete() {
	l.CompletedAt = nil
	l.UpdatedAt = time.Now()
}

func (l Lesson) HasStructuredActivities() bool {
	return len(l.Exercises) > 0 || len(l.Quizzes) > 0
}

func (l Lesson) HasExercise() bool {
	return len(l.Exercises) > 0
}

func (l Lesson) HasQuiz() bool {
	return len(l.Quizzes) > 0
}

func (l *Lesson) AddExercise(exercise Exercise) error {
	if exercise.LessonID == uuid.Nil {
		exercise.LessonID = l.ID
	}
	if exercise.LessonID != l.ID {
		return fmt.Errorf("%w: exercise lesson id does not match lesson id", ErrInvalidCollection)
	}
	if err := exercise.Validate(); err != nil {
		return err
	}
	l.Exercises = append(l.Exercises, exercise)
	l.CompletedAt = nil
	l.UpdatedAt = time.Now()
	return nil
}

func (l *Lesson) AddQuiz(quiz Quiz) error {
	if quiz.LessonID == uuid.Nil {
		quiz.LessonID = l.ID
	}
	if quiz.LessonID != l.ID {
		return fmt.Errorf("%w: quiz lesson id does not match lesson id", ErrInvalidCollection)
	}
	if err := quiz.Validate(); err != nil {
		return err
	}
	l.Quizzes = append(l.Quizzes, quiz)
	l.CompletedAt = nil
	l.UpdatedAt = time.Now()
	return nil
}
