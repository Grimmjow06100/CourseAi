package courseai

import (
	"context"
	"encoding/json"
)

const (
	AnalysisSchemaName      = "analysis_response"
	ArchitectureSchemaName  = "architecture_response"
	LessonPlanSchemaName    = "lessons_response"
	LessonContentSchemaName = "lesson_content_response"
)

// StructuredRequest carries the prompt, serialized input and JSON schema for one
// invocation. PromptName identifies the logical prompt in provider metadata.
type StructuredRequest struct {
	PromptName   string
	Instructions string
	Input        json.RawMessage
	SchemaName   string
	Schema       map[string]any
}

// LLMProvider invokes a model with a structured request and returns its JSON
// payload. Implementations classify transient failures for the durable worker.
type LLMProvider interface {
	GenerateStructured(ctx context.Context, request StructuredRequest) (json.RawMessage, error)
}
