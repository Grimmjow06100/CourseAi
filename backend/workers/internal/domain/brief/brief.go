// Package brief describes the course a learner asks for.
package brief

import (
	"fmt"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// TargetBrief is the contract between the learner and the generation. The
// server owns Version, ConfirmedAt and Resolution.
type TargetBrief struct {
	Version       int                  `json:"version"`
	ConfirmedAt   *time.Time           `json:"confirmedAt"`
	Title         string               `json:"title"`
	Synopsis      string               `json:"synopsis"`
	Subject       string               `json:"subject"`
	Language      CourseLanguage       `json:"language"`
	CurrentLevel  Level                `json:"currentLevel"`
	TargetLevel   Level                `json:"targetLevel"`
	Goals         []string             `json:"goals"`
	Learner       LearnerProfile       `json:"learner"`
	Prerequisites []string             `json:"prerequisites"`
	Scope         ScopeDefinition      `json:"scope"`
	Assessment    AssessmentDefinition `json:"assessment"`
	Resolution    BriefResolution      `json:"resolution"`
}

// LearnerProfile describes who learns and in which context, to choose examples.
type LearnerProfile struct {
	Audience        *string  `json:"audience"`
	Role            *string  `json:"role"`
	Context         *string  `json:"context"`
	PriorExperience []string `json:"priorExperience"`
	// Setup describes the machine and tools of the learner, when they gave them.
	Setup *string `json:"setup"`
}

// ValidateDraft validates only fields that may safely be known before the
// learner answers the questionnaire. Unknown levels, goals and optional context
// are allowed at this stage.
func (b TargetBrief) ValidateDraft() error {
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
	if b.Scope.Depth != "" {
		return b.Scope.Depth.Validate()
	}
	return nil
}

// ValidateComplete validates the brief shown for confirmation and used to build
// the course.
func (b TargetBrief) ValidateComplete() error {
	for _, field := range []struct{ name, value string }{
		{"brief title", b.Title}, {"brief synopsis", b.Synopsis}, {"brief subject", b.Subject},
	} {
		if err := domain.RequireNotBlank(field.name, field.value); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
		}
	}
	if err := b.Language.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTargetBrief, err)
	}
	if err := b.validateLevelProgression(); err != nil {
		return err
	}
	if len(textutil.NormalizeNonBlank(b.Goals)) == 0 {
		return fmt.Errorf("%w: goals", ErrInvalidTargetBrief)
	}
	if b.Learner.Audience == nil || textutil.CollapseWhitespace(*b.Learner.Audience) == "" {
		return fmt.Errorf("%w: learner audience", ErrInvalidTargetBrief)
	}
	if err := b.Scope.Validate(); err != nil {
		return err
	}
	if err := b.Assessment.Validate(); err != nil {
		return err
	}
	return b.Resolution.Validate()
}

func (b TargetBrief) validateLevelProgression() error {
	for _, level := range []Level{b.CurrentLevel, b.TargetLevel} {
		if err := level.Validate(); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidTargetBrief, err)
		}
	}
	current, target := levelRank(b.CurrentLevel), levelRank(b.TargetLevel)
	if current == 0 || target == 0 {
		if b.Resolution.NeedsDiagnostic {
			return nil
		}
		return fmt.Errorf("%w: unknown level", ErrInvalidTargetBrief)
	}
	if target < current {
		return fmt.Errorf("%w: target level is below current level", ErrInvalidTargetBrief)
	}
	return nil
}
