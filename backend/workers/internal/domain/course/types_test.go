package course

import "testing"

func TestTypeParsersNormalizeAndValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		parse   func(string) error
		valid   string
		invalid string
	}{
		{name: "lesson type", valid: " MIXED ", invalid: "video", parse: func(value string) error { _, err := ParseLessonType(value); return err }},
		{name: "difficulty", valid: " BEGINNER ", invalid: "easy", parse: func(value string) error { _, err := ParseDifficulty(value); return err }},
		{name: "exercise type", valid: " CODING ", invalid: "essay", parse: func(value string) error { _, err := ParseExerciseType(value); return err }},
		{name: "quiz type", valid: " TRUE_FALSE ", invalid: "poll", parse: func(value string) error { _, err := ParseQuizType(value); return err }},
		{name: "quiz question type", valid: " SHORT_ANSWER ", invalid: "free_text", parse: func(value string) error { _, err := ParseQuizQuestionType(value); return err }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if err := test.parse(test.valid); err != nil {
				t.Fatalf("parse valid value: %v", err)
			}
			if err := test.parse(test.invalid); err == nil {
				t.Fatal("expected invalid value to be rejected")
			}
		})
	}
}
