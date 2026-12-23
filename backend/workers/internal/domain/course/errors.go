package course

import "errors"

var (
	ErrInvalidLessonType       = errors.New("invalid lesson type")
	ErrInvalidExerciseType     = errors.New("invalid exercise type")
	ErrInvalidQuizType         = errors.New("invalid quiz type")
	ErrInvalidQuizQuestionType = errors.New("invalid quiz question type")
	ErrInvalidDifficulty       = errors.New("invalid difficulty")
	ErrInvalidQuizAnswer       = errors.New("invalid quiz answer")
	ErrDuplicateQuestionOrder  = errors.New("duplicate question order")
	ErrDuplicateOptionOrder    = errors.New("duplicate option order")
)
