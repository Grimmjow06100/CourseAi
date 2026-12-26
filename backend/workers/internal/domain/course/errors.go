package course

import "errors"

var (
	ErrInvalidLesson     = errors.New("invalid lesson")
	ErrInvalidQuiz       = errors.New("invalid quiz")
	ErrInvalidMDXCatalog = errors.New("invalid MDX catalog")
)
