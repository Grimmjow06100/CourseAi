package dto

import (
	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type ArchitecturePromptInput struct {
	Title        string            `json:"title"`
	Synopsis     string            `json:"synopsis"`
	CurrentLevel string            `json:"currentLevel"`
	TargetLevel  string            `json:"targetLevel"`
	Goals        []string          `json:"goals"`
	Language     string            `json:"language"`
	Brief        brief.TargetBrief `json:"brief"`
}

func ArchitecturePromptInputFromContract(input contract.ArchitectureInput) ArchitecturePromptInput {
	return ArchitecturePromptInput{
		Title:        input.Brief.Title,
		Synopsis:     input.Brief.Synopsis,
		CurrentLevel: string(input.Brief.CurrentLevel),
		TargetLevel:  string(input.Brief.TargetLevel),
		Goals:        input.Brief.Goals,
		Language:     string(input.Brief.Language),
		Brief:        input.Brief,
	}
}

type ArchitectureResponse struct {
	Title          string                   `json:"title"`
	Synopsis       string                   `json:"synopsis"`
	TargetAudience string                   `json:"targetAudience"`
	Prerequisites  []string                 `json:"prerequisites"`
	Goals          []string                 `json:"goals"`
	AcquiredSkills []string                 `json:"acquiredSkills"`
	Modules        []architectureModule     `json:"modules"`
	FinalProject   architectureFinalProject `json:"finalProject"`
}

type architectureModule struct {
	Order             int      `json:"order"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	KeyLearningPoints []string `json:"keyLearningPoints"`
}

type architectureFinalProject struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Constraints []string `json:"constraints"`
}

func (r ArchitectureResponse) ToDomain(input contract.ArchitectureInput) (course.Course, error) {
	language := input.Brief.Language
	if language == "" {
		language = brief.CourseLanguageFR
	}
	currentLevel := input.Brief.CurrentLevel
	if currentLevel == "" {
		currentLevel = brief.LevelUnknown
	}
	targetLevel := input.Brief.TargetLevel
	if targetLevel == "" {
		targetLevel = brief.LevelUnknown
	}

	result := course.Course{
		RequestID:               input.RequestID,
		Language:                language,
		InitialUserPrompt:       "",
		Title:                   r.Title,
		Synopsis:                r.Synopsis,
		TargetAudience:          textutil.TrimmedPointer(r.TargetAudience),
		CurrentLevel:            currentLevel,
		TargetLevel:             targetLevel,
		Prerequisites:           r.Prerequisites,
		Goals:                   r.Goals,
		AcquiredSkills:          r.AcquiredSkills,
		FinalProjectTitle:       textutil.TrimmedPointer(r.FinalProject.Title),
		FinalProjectDescription: textutil.TrimmedPointer(r.FinalProject.Description),
		FinalProjectConstraints: r.FinalProject.Constraints,
		Modules:                 make([]course.Module, 0, len(r.Modules)),
	}

	for _, module := range r.Modules {
		result.Modules = append(result.Modules, course.Module{
			Order:             module.Order,
			Title:             module.Title,
			Description:       module.Description,
			KeyLearningPoints: module.KeyLearningPoints,
		})
	}

	return result, nil
}
