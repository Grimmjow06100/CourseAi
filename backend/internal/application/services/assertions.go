package services

import "github.com/Grimmjow06100/course-ai/backend/internal/application/contract"

var _ contract.CourseCatalogService = (*CourseCatalogService)(nil)
var _ contract.GenerationCommandService = (*CourseGeneratorService)(nil)
var _ contract.GenerationQueryService = (*CourseGeneratorService)(nil)
var _ contract.GenerationJobExecutor = (*GenerationJobExecutor)(nil)
