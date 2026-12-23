// Package brief describes the course a learner asks for.
package brief

import (
	"fmt"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type TargetBrief struct {
	Version        int            `json:"version"`
	ConfirmedAt    *time.Time     `json:"confirmedAt"`
	Title          string         `json:"title"`
	Synopsis       string         `json:"synopsis"`
	Subject        string         `json:"subject"`
	CurrentLevel   Level          `json:"currentLevel"`
	TargetLevel    Level          `json:"targetLevel"`
	Goals          []string       `json:"goals"`
	PrimaryGoal    string         `json:"primaryGoal"`
	SecondaryGoals []string       `json:"secondaryGoals"`
	Language       CourseLanguage `json:"language"`

	TargetAudience      *string  `json:"targetAudience"`
	TargetRole          *string  `json:"targetRole"`
	ProfessionalContext *string  `json:"professionalContext"`
	UseCase             *string  `json:"useCase"`
	PriorExperience     []string `json:"priorExperience"`
	Prerequisites       []string `json:"prerequisites"`

	Scope        ScopeDefinition       `json:"scope"`
	Schedule     ScheduleConstraints   `json:"schedule"`
	Pedagogy     PedagogyPreferences   `json:"pedagogy"`
	Environment  *TechnicalEnvironment `json:"environment"`
	Assessment   AssessmentDefinition  `json:"assessment"`
	FinalProject *FinalProjectBrief    `json:"finalProject"`
	Constraints  CourseConstraints     `json:"constraints"`
	Freshness    FreshnessRequirements `json:"freshness"`
	Resolution   BriefResolution       `json:"resolution"`
}

// Validate preserves the minimum contract used by the current generation flow.
func (b TargetBrief) Validate() error {
	if err := domain.RequireNotBlank("confirmed title", b.Title); err != nil {
		return fmt.Errorf("%w: %v", ErrGenerationBriefIncomplete, err)
	}
	if err := domain.RequireNotBlank("confirmed synopsis", b.Synopsis); err != nil {
		return fmt.Errorf("%w: %v", ErrGenerationBriefIncomplete, err)
	}
	if err := b.CurrentLevel.Validate(); err != nil || b.CurrentLevel == LevelUnknown {
		return fmt.Errorf("%w: current level", ErrGenerationBriefIncomplete)
	}
	if err := b.TargetLevel.Validate(); err != nil || b.TargetLevel == LevelUnknown {
		return fmt.Errorf("%w: target level", ErrGenerationBriefIncomplete)
	}
	if len(textutil.NormalizeNonBlank(b.Goals)) == 0 && textutil.CollapseWhitespace(b.PrimaryGoal) == "" {
		return fmt.Errorf("%w: goals", ErrGenerationBriefIncomplete)
	}
	if err := b.Language.Validate(); err != nil {
		return fmt.Errorf("%w: language", ErrGenerationBriefIncomplete)
	}
	if err := b.Resolution.Validate(); err != nil {
		return err
	}
	return nil
}

// ValidateDraft validates only fields that may safely be known before the
// questionnaire is complete. Unknown levels, goals and optional context are
// allowed at this stage.
func (b TargetBrief) ValidateDraft() error {
	if b.Title != "" {
		if err := domain.RequireNotBlank("draft title", b.Title); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
		}
	}
	if b.Synopsis != "" {
		if err := domain.RequireNotBlank("draft synopsis", b.Synopsis); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
		}
	}
	if b.CurrentLevel != "" {
		if err := b.CurrentLevel.Validate(); err != nil {
			return err
		}
	}
	if b.TargetLevel != "" {
		if err := b.TargetLevel.Validate(); err != nil {
			return err
		}
	}
	if b.Language != "" {
		if err := b.Language.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// ValidateComplete validates the enriched brief required before a new architecture flow.
func (b TargetBrief) ValidateComplete() error {
	if err := b.Validate(); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("brief subject", b.Subject); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
	}
	if b.TargetAudience == nil || textutil.CollapseWhitespace(*b.TargetAudience) == "" {
		return fmt.Errorf("%w: target audience", ErrInvalidTargetBrief)
	}
	if len(textutil.NormalizeNonBlank(b.Assessment.SuccessCriteria)) == 0 {
		return fmt.Errorf("%w: success criteria", ErrInvalidTargetBrief)
	}
	if len(b.Assessment.Methods) == 0 {
		return fmt.Errorf("%w: assessment methods", ErrInvalidTargetBrief)
	}
	if err := b.Scope.Depth.Validate(); err != nil {
		return err
	}
	if err := b.Schedule.Validate(); err != nil {
		return err
	}
	if err := b.Pedagogy.Validate(); err != nil {
		return err
	}
	if err := b.Scope.Validate(); err != nil {
		return err
	}
	if err := b.Assessment.Validate(); err != nil {
		return err
	}
	if err := b.Constraints.Validate(); err != nil {
		return err
	}
	if err := b.validateLevelProgression(); err != nil {
		return err
	}
	if b.RequiresEnvironment() {
		if b.Environment == nil {
			return fmt.Errorf("%w: technical environment", ErrInvalidTargetBrief)
		}
		if err := b.Environment.Validate(); err != nil {
			return err
		}
	} else if b.Environment != nil {
		if err := b.Environment.Validate(); err != nil {
			return err
		}
	}
	if err := b.Freshness.Validate(); err != nil {
		return err
	}
	if b.Pedagogy.ProjectBased || b.Pedagogy.Format == LearningFormatProject {
		if b.FinalProject == nil {
			return fmt.Errorf("%w: final project", ErrInvalidTargetBrief)
		}
		if err := b.FinalProject.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (b TargetBrief) RequiresEnvironment() bool {
	return b.Pedagogy.ProjectBased ||
		b.Pedagogy.Format == LearningFormatPractice ||
		b.Pedagogy.Format == LearningFormatProject ||
		b.Pedagogy.IncludeCodeLabs ||
		len(b.Scope.RequiredTechnologies) > 0
}

func (b TargetBrief) validateLevelProgression() error {
	current := levelRank(b.CurrentLevel)
	target := levelRank(b.TargetLevel)
	if current == 0 || target == 0 {
		if b.Resolution.NeedsDiagnostic {
			return nil
		}
		return fmt.Errorf("%w: level progression", ErrInvalidTargetBrief)
	}
	if target < current {
		return fmt.Errorf("%w: target level is below current level", ErrInvalidTargetBrief)
	}
	return nil
}
