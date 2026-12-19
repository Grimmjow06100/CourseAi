package services

import "github.com/Grimmjow06100/course-ai/backend/internal/application/contract"

var _ contract.GenerationJobExecutor = (*GenerationJobExecutor)(nil)
