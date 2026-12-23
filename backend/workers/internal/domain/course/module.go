package course

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Module struct {
	ID                   uuid.UUID       `json:"id"`
	CourseID             uuid.UUID       `json:"courseId"`
	Order                int             `json:"order"`
	Title                string          `json:"title"`
	Description          string          `json:"description"`
	KeyLearningPoints    []string        `json:"keyLearningPoints"`
	RawLessonsPlanOutput json.RawMessage `json:"rawLessonsPlanOutput"`
	Lessons              []Lesson        `json:"lessons"`
	CreatedAt            time.Time       `json:"createdAt"`
	UpdatedAt            time.Time       `json:"updatedAt"`
}
