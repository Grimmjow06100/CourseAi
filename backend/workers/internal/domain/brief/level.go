package brief

import (
	"fmt"
	"slices"
)

type Level string

const (
	LevelBeginner     Level = "beginner"
	LevelIntermediate Level = "intermediate"
	LevelAdvanced     Level = "advanced"
	LevelExpert       Level = "expert"
	LevelUnknown      Level = "unknown"
)

func (l Level) Validate() error {
	if slices.Contains(levelValues, l) {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrInvalidLevel, l)
}

type CourseLanguage string

const (
	CourseLanguageFR CourseLanguage = "fr"
	CourseLanguageEN CourseLanguage = "en"
)

func (l CourseLanguage) Validate() error {
	if slices.Contains(courseLanguageValues, l) {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrInvalidCourseLanguage, l)
}

func levelRank(level Level) int {
	switch level {
	case LevelBeginner:
		return 1
	case LevelIntermediate:
		return 2
	case LevelAdvanced:
		return 3
	case LevelExpert:
		return 4
	default:
		return 0
	}
}
