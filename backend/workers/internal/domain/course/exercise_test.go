package course

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewExerciseValidatesRequiredFields(t *testing.T) {
	lessonID := uuid.New()

	exercise, err := NewExerciseAt(NewExerciseParams{
		LessonID:             lessonID,
		Type:                 ExerciseTypeGuidedLab,
		Difficulty:           DifficultyBeginner,
		Title:                "Docker lab",
		Objective:            "Run a container",
		InstructionsMarkdown: "Follow the steps.",
		ContentMarkdown:      "Run `docker ps`.",
		CorrectionMarkdown:   "A valid correction.",
		Payload: ExercisePayload{
			"expectedCommands": []string{"docker ps"},
		},
	}, time.Unix(0, 0))
	if err != nil {
		t.Fatalf("expected valid exercise, got: %v", err)
	}

	if exercise.LessonID != lessonID {
		t.Fatalf("expected lesson id %s, got %s", lessonID, exercise.LessonID)
	}
	if exercise.Payload == nil {
		t.Fatal("expected payload to be initialized")
	}
}

func TestExercisePayloadIsNeverNull(t *testing.T) {
	exercise, err := NewExercise(NewExerciseParams{
		LessonID: uuid.New(), Type: ExerciseTypeCoding, Difficulty: DifficultyIntermediate,
		Title: "Code", Objective: "Practice", InstructionsMarkdown: "Implement",
		ContentMarkdown: "Starter", CorrectionMarkdown: "Solution",
	})
	if err != nil {
		t.Fatal(err)
	}
	if exercise.Payload == nil {
		t.Fatal("nil payload should normalize to an empty object")
	}
}
