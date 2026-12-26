package brief

import "errors"

var (
	ErrInvalidCourseLanguage     = errors.New("invalid course language")
	ErrInvalidLevel              = errors.New("invalid level")
	ErrGenerationBriefIncomplete = errors.New("generation brief is incomplete")
	ErrInvalidTargetBrief        = errors.New("invalid target training brief")
	ErrInvalidFieldPath          = errors.New("invalid brief field path")
	ErrInvalidFieldDeduction     = errors.New("invalid brief field deduction")
)
