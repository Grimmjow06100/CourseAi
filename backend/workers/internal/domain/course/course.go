// Package course describes the course, lessons and activities produced by the worker.
package course

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
)

type Course struct {
	ID                      uuid.UUID              `json:"id"`
	RequestID               uuid.UUID              `json:"requestId"`
	OwnerID                 string                 `json:"ownerId"`
	Language                brief.CourseLanguage   `json:"language"`
	Status                  CourseGenerationStatus `json:"status"`
	InitialUserPrompt       string                 `json:"initialUserPrompt"`
	Title                   string                 `json:"title"`
	Synopsis                string                 `json:"synopsis"`
	TargetAudience          *string                `json:"targetAudience"`
	CurrentLevel            brief.Level            `json:"currentLevel"`
	TargetLevel             brief.Level            `json:"targetLevel"`
	Prerequisites           []string               `json:"prerequisites"`
	Goals                   []string               `json:"goals"`
	AcquiredSkills          []string               `json:"acquiredSkills"`
	FinalProjectTitle       *string                `json:"finalProjectTitle"`
	FinalProjectDescription *string                `json:"finalProjectDescription"`
	FinalProjectConstraints []string               `json:"finalProjectConstraints"`
	RawArchitectureOutput   json.RawMessage        `json:"rawArchitectureOutput"`
	Modules                 []Module               `json:"modules"`
	CreatedAt               time.Time              `json:"createdAt"`
	UpdatedAt               time.Time              `json:"updatedAt"`
}

type CourseGenerationStatus string
