package course

import (
	"errors"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

func TestValidateLessonActivitiesForType(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		lesson    LessonType
		exercises []Exercise
		quizzes   []Quiz
		wantError bool
	}{
		{
			name:      "practice requires an exercise",
			lesson:    LessonTypePractice,
			exercises: nil,
			quizzes:   nil,
			wantError: true,
		},
		{
			name:      "practice rejects quizzes",
			lesson:    LessonTypePractice,
			exercises: []Exercise{{}},
			quizzes:   []Quiz{{}},
			wantError: true,
		},
		{
			name:      "quiz requires a quiz",
			lesson:    LessonTypeQuiz,
			exercises: nil,
			quizzes:   nil,
			wantError: true,
		},
		{
			name:      "quiz rejects exercises",
			lesson:    LessonTypeQuiz,
			exercises: []Exercise{{}},
			quizzes:   []Quiz{{}},
			wantError: true,
		},
		{
			name:      "mixed requires exercise and quiz",
			lesson:    LessonTypeMixed,
			exercises: []Exercise{{}},
			quizzes:   nil,
			wantError: true,
		},
		{
			name:      "theory rejects exercises",
			lesson:    LessonTypeTheory,
			exercises: []Exercise{{}},
			quizzes:   nil,
			wantError: true,
		},
		{
			name:      "theory accepts optional quiz recap",
			lesson:    LessonTypeTheory,
			exercises: nil,
			quizzes:   []Quiz{{}},
			wantError: false,
		},
		{
			name:      "mixed accepts exercise and quiz",
			lesson:    LessonTypeMixed,
			exercises: []Exercise{{}},
			quizzes:   []Quiz{{}},
			wantError: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateLessonActivitiesForType(tc.lesson, tc.exercises, tc.quizzes)
			if tc.wantError && !errors.Is(err, domain.ErrInvalidCollection) {
				t.Fatalf("expected invalid collection error, got: %v", err)
			}
			if !tc.wantError && err != nil {
				t.Fatalf("expected valid activity policy, got: %v", err)
			}
		})
	}
}

func TestLessonContentMustNotBeBlank(t *testing.T) {
	var lesson Lesson
	if err := lesson.AttachContent("  "); !errors.Is(err, domain.ErrBlankField) {
		t.Fatalf("blank content error = %v", err)
	}
	if err := lesson.AttachContent(" # Titre "); err != nil || *lesson.ContentMarkdown != "# Titre" {
		t.Fatalf("AttachContent() = %v, %v", lesson.ContentMarkdown, err)
	}
}
