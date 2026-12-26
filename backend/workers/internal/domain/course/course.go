// Package course describes the course, lessons and quizzes produced by the worker.
package course

import (
	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
)

// Course is the architecture generated from a confirmed brief. The API assigns
// the identities and stores it.
type Course struct {
	RequestID      uuid.UUID            `json:"requestId"`
	Language       brief.CourseLanguage `json:"language"`
	Title          string               `json:"title"`
	Synopsis       string               `json:"synopsis"`
	TargetAudience *string              `json:"targetAudience"`
	CurrentLevel   brief.Level          `json:"currentLevel"`
	TargetLevel    brief.Level          `json:"targetLevel"`
	Prerequisites  []string             `json:"prerequisites"`
	Goals          []string             `json:"goals"`
	AcquiredSkills []string             `json:"acquiredSkills"`
	Modules        []Module             `json:"modules"`
}

type Module struct {
	Order             int      `json:"order"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	KeyLearningPoints []string `json:"keyLearningPoints"`
}

// Lesson is one entry of a module plan. EstimatedMinutes is provisional until
// the lesson content replaces it.
type Lesson struct {
	Order             int      `json:"order"`
	Title             string   `json:"title"`
	LearningGoal      string   `json:"learningGoal"`
	EstimatedMinutes  int      `json:"estimatedMinutes"`
	TechnicalKeywords []string `json:"technicalKeywords"`
}
