package course

import (
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

const (
	MinLessonMinutes  = 5
	MaxLessonMinutes  = 45
	minKeyTakeaways   = 3
	maxKeyTakeaways   = 6
	maxTakeawayLength = 200
)

// ValidateLessonPlan checks the ordered lessons of one module.
func ValidateLessonPlan(lessons []Lesson) error {
	if len(lessons) == 0 {
		return fmt.Errorf("%w: lessons", domain.ErrInvalidCollection)
	}
	for index, lesson := range lessons {
		if lesson.Order != index+1 {
			return fmt.Errorf("%w: lesson %d has order %d", domain.ErrInvalidOrder, index+1, lesson.Order)
		}
		if err := domain.RequireNotBlank("lesson title", lesson.Title); err != nil {
			return err
		}
		if err := domain.RequireNotBlank("lesson learning goal", lesson.LearningGoal); err != nil {
			return err
		}
		if err := domain.ValidatePositiveInt("lesson estimated minutes", lesson.EstimatedMinutes); err != nil {
			return err
		}
	}
	return nil
}

// ValidateLessonMetadata checks the final duration and the takeaways that feed
// the module and course quizzes.
func ValidateLessonMetadata(estimatedMinutes int, keyTakeaways []string) error {
	if estimatedMinutes < MinLessonMinutes || estimatedMinutes > MaxLessonMinutes {
		return fmt.Errorf("%w: %d estimated minutes, want %d to %d", ErrInvalidLesson, estimatedMinutes, MinLessonMinutes, MaxLessonMinutes)
	}
	if len(keyTakeaways) < minKeyTakeaways || len(keyTakeaways) > maxKeyTakeaways {
		return fmt.Errorf("%w: %d key takeaways, want %d to %d", ErrInvalidLesson, len(keyTakeaways), minKeyTakeaways, maxKeyTakeaways)
	}
	for index, takeaway := range keyTakeaways {
		if textutil.CollapseWhitespace(takeaway) == "" || len([]rune(takeaway)) > maxTakeawayLength {
			return fmt.Errorf("%w: key takeaway %d", ErrInvalidLesson, index+1)
		}
	}
	return nil
}
