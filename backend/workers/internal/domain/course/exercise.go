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

type Exercise struct {
	ID                   uuid.UUID       `json:"id"`
	LessonID             uuid.UUID       `json:"lessonId"`
	Type                 ExerciseType    `json:"type"`
	Difficulty           Difficulty      `json:"difficulty"`
	Title                string          `json:"title"`
	Objective            string          `json:"objective"`
	InstructionsMarkdown string          `json:"instructionsMarkdown"`
	ContentMarkdown      string          `json:"contentMarkdown"`
	CorrectionMarkdown   string          `json:"correctionMarkdown"`
	Payload              ExercisePayload `json:"payload"`
	RawAIOutput          json.RawMessage `json:"rawAiOutput"`
	CreatedAt            time.Time       `json:"createdAt"`
	UpdatedAt            time.Time       `json:"updatedAt"`
}

func (e Exercise) Validate() error {
	if e.ID == uuid.Nil {
		return fmt.Errorf("%w: exercise id", domain.ErrBlankField)
	}
	if e.LessonID == uuid.Nil {
		return fmt.Errorf("%w: lesson id", domain.ErrBlankField)
	}
	if err := e.Type.Validate(); err != nil {
		return err
	}
	if err := e.Difficulty.Validate(); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("exercise title", e.Title); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("exercise objective", e.Objective); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("exercise instructions markdown", e.InstructionsMarkdown); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("exercise content markdown", e.ContentMarkdown); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("exercise correction markdown", e.CorrectionMarkdown); err != nil {
		return err
	}
	return nil
}

type ExerciseType string

const (
	ExerciseTypeGuidedLab     ExerciseType = "guided_lab"
	ExerciseTypeCoding        ExerciseType = "coding"
	ExerciseTypeDebugging     ExerciseType = "debugging"
	ExerciseTypeConfiguration ExerciseType = "configuration"
	ExerciseTypeScenario      ExerciseType = "scenario"
	ExerciseTypeWrittenAnswer ExerciseType = "written_answer"
	ExerciseTypeCommandLine   ExerciseType = "command_line"
	ExerciseTypeMixed         ExerciseType = "mixed"
)

func (t ExerciseType) Validate() error {
	switch t {
	case ExerciseTypeGuidedLab,
		ExerciseTypeCoding,
		ExerciseTypeDebugging,
		ExerciseTypeConfiguration,
		ExerciseTypeScenario,
		ExerciseTypeWrittenAnswer,
		ExerciseTypeCommandLine,
		ExerciseTypeMixed:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidExerciseType, t)
	}
}

type Difficulty string

const (
	DifficultyBeginner     Difficulty = "beginner"
	DifficultyIntermediate Difficulty = "intermediate"
	DifficultyAdvanced     Difficulty = "advanced"
)

func (d Difficulty) Validate() error {
	switch d {
	case DifficultyBeginner, DifficultyIntermediate, DifficultyAdvanced:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidDifficulty, d)
	}
}

type ExercisePayload map[string]any

type NewExerciseParams struct {
	LessonID             uuid.UUID
	Type                 ExerciseType
	Difficulty           Difficulty
	Title                string
	Objective            string
	InstructionsMarkdown string
	ContentMarkdown      string
	CorrectionMarkdown   string
	Payload              ExercisePayload
}

func NewExercise(params NewExerciseParams) (Exercise, error) {
	return NewExerciseAt(params, time.Now())
}

func NewExerciseAt(params NewExerciseParams, now time.Time) (Exercise, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return Exercise{}, fmt.Errorf("%w: %v", domain.ErrNewUUIDCreation, err)
	}

	exercise := Exercise{
		ID:                   id,
		LessonID:             params.LessonID,
		Type:                 params.Type,
		Difficulty:           params.Difficulty,
		Title:                textutil.CollapseWhitespace(params.Title),
		Objective:            textutil.CollapseWhitespace(params.Objective),
		InstructionsMarkdown: strings.TrimSpace(params.InstructionsMarkdown),
		ContentMarkdown:      strings.TrimSpace(params.ContentMarkdown),
		CorrectionMarkdown:   strings.TrimSpace(params.CorrectionMarkdown),
		Payload:              normalizeExercisePayload(params.Payload),
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := exercise.Validate(); err != nil {
		return Exercise{}, err
	}
	return exercise, nil
}

func normalizeExercisePayload(payload ExercisePayload) ExercisePayload {
	if payload == nil {
		return ExercisePayload{}
	}
	return payload
}

func ParseExerciseType(value string) (ExerciseType, error) {
	exerciseType := ExerciseType(strings.ToLower(strings.TrimSpace(value)))
	if err := exerciseType.Validate(); err != nil {
		return "", err
	}
	return exerciseType, nil
}

func ParseDifficulty(value string) (Difficulty, error) {
	difficulty := Difficulty(strings.ToLower(strings.TrimSpace(value)))
	if err := difficulty.Validate(); err != nil {
		return "", err
	}
	return difficulty, nil
}
