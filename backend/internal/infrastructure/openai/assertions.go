package openai

import "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"

var _ courseai.LLMProvider = (*Provider)(nil)
