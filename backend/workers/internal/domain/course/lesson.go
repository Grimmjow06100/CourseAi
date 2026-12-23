package course

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

type Lesson struct {
	ID                       uuid.UUID       `json:"id"`
	ModuleID                 uuid.UUID       `json:"moduleId"`
	Order                    int             `json:"order"`
	Title                    string          `json:"title"`
	Type                     LessonType      `json:"type"`
	EstimatedDurationMinutes int             `json:"estimatedDurationMinutes"`
	LearningGoal             string          `json:"learningGoal"`
	RequiresDiagram          bool            `json:"requiresDiagram"`
	TechnicalKeywords        []string        `json:"technicalKeywords"`
	ContentMarkdown          *string         `json:"contentMarkdown"`
	RawContentOutput         json.RawMessage `json:"rawContentOutput"`
	CompletedAt              *time.Time      `json:"completedAt"`
	Exercises                []Exercise      `json:"exercises"`
	Quizzes                  []Quiz          `json:"quizzes"`
	CreatedAt                time.Time       `json:"createdAt"`
	UpdatedAt                time.Time       `json:"updatedAt"`
}

func (l *Lesson) AttachContent(markdown string) error {
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return fmt.Errorf("%w: content markdown", domain.ErrBlankField)
	}
	l.ContentMarkdown = &markdown
	l.CompletedAt = nil
	l.UpdatedAt = time.Now()
	return nil
}

type LessonType string

const (
	LessonTypeTheory   LessonType = "theory"
	LessonTypePractice LessonType = "practice"
	LessonTypeMixed    LessonType = "mixed"
	LessonTypeQuiz     LessonType = "quiz"
)

func (t LessonType) Validate() error {
	switch t {
	case LessonTypeTheory, LessonTypePractice, LessonTypeMixed, LessonTypeQuiz:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidLessonType, t)
	}
}

func ValidateLessonActivitiesForType(lessonType LessonType, exercises []Exercise, quizzes []Quiz) error {
	if err := lessonType.Validate(); err != nil {
		return err
	}

	switch lessonType {
	case LessonTypePractice:
		if len(exercises) == 0 {
			return fmt.Errorf("%w: practice lesson must include at least one exercise", domain.ErrInvalidCollection)
		}
		if len(quizzes) > 0 {
			return fmt.Errorf("%w: practice lesson must not include quizzes", domain.ErrInvalidCollection)
		}
	case LessonTypeQuiz:
		if len(quizzes) == 0 {
			return fmt.Errorf("%w: quiz lesson must include at least one quiz", domain.ErrInvalidCollection)
		}
		if len(exercises) > 0 {
			return fmt.Errorf("%w: quiz lesson must not include exercises", domain.ErrInvalidCollection)
		}
	case LessonTypeMixed:
		if len(exercises) == 0 || len(quizzes) == 0 {
			return fmt.Errorf("%w: mixed lesson must include at least one exercise and one quiz", domain.ErrInvalidCollection)
		}
	case LessonTypeTheory:
		if len(exercises) > 0 {
			return fmt.Errorf("%w: theory lesson must not include exercises", domain.ErrInvalidCollection)
		}
	}

	return nil
}

func ParseLessonType(value string) (LessonType, error) {
	lessonType := LessonType(strings.ToLower(strings.TrimSpace(value)))
	if err := lessonType.Validate(); err != nil {
		return "", err
	}
	return lessonType, nil
}
