package dto

import (
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type ArchitectureResponse struct {
	Title          string               `json:"title"`
	Synopsis       string               `json:"synopsis"`
	TargetAudience string               `json:"targetAudience"`
	Prerequisites  []string             `json:"prerequisites"`
	Goals          []string             `json:"goals"`
	AcquiredSkills []string             `json:"acquiredSkills"`
	Modules        []architectureModule `json:"modules"`
}

type architectureModule struct {
	Order             int      `json:"order"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	KeyLearningPoints []string `json:"keyLearningPoints"`
}

// ToDomain keeps the language and the levels of the confirmed brief.
func (r ArchitectureResponse) ToDomain(input contract.ArchitectureInput) (course.Course, error) {
	if len(r.Modules) == 0 {
		return course.Course{}, fmt.Errorf("%w: modules", domain.ErrInvalidCollection)
	}
	result := course.Course{
		RequestID:      input.RequestID,
		Language:       input.Brief.Language,
		Title:          r.Title,
		Synopsis:       r.Synopsis,
		TargetAudience: textutil.TrimmedPointer(r.TargetAudience),
		CurrentLevel:   input.Brief.CurrentLevel,
		TargetLevel:    input.Brief.TargetLevel,
		Prerequisites:  r.Prerequisites,
		Goals:          r.Goals,
		AcquiredSkills: r.AcquiredSkills,
		Modules:        make([]course.Module, 0, len(r.Modules)),
	}
	for index, module := range r.Modules {
		if module.Order != index+1 {
			return course.Course{}, fmt.Errorf("%w: module %d has order %d", domain.ErrInvalidOrder, index+1, module.Order)
		}
		if err := domain.RequireNotBlank("module title", module.Title); err != nil {
			return course.Course{}, err
		}
		result.Modules = append(result.Modules, course.Module(module))
	}
	return result, nil
}
