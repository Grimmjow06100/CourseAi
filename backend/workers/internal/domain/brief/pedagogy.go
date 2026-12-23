package brief

import (
	"fmt"
	"slices"
)

type LearningFormat string

const (
	LearningFormatBalanced   LearningFormat = "balanced"
	LearningFormatTheory     LearningFormat = "theory"
	LearningFormatPractice   LearningFormat = "practice"
	LearningFormatProject    LearningFormat = "project"
	LearningFormatAssessment LearningFormat = "assessment"
)

func (f LearningFormat) Validate() error {
	if slices.Contains(learningFormatValues, f) {
		return nil
	}
	return fmt.Errorf("%w: learning format", ErrInvalidTargetBrief)
}

type LearningMode string

const (
	LearningModeExplanation     LearningMode = "explanation"
	LearningModeGuidedPractice  LearningMode = "guided_practice"
	LearningModeHandsOn         LearningMode = "hands_on"
	LearningModeTroubleshooting LearningMode = "troubleshooting"
	LearningModeQuiz            LearningMode = "quiz"
	LearningModeProject         LearningMode = "project"
)

func (m LearningMode) Validate() error {
	if slices.Contains(learningModeValues, m) {
		return nil
	}
	return fmt.Errorf("%w: learning mode", ErrInvalidTargetBrief)
}

type FeedbackMode string

const (
	FeedbackImmediate FeedbackMode = "immediate"
	FeedbackOnDemand  FeedbackMode = "on_demand"
	FeedbackFinal     FeedbackMode = "final"
)

func (m FeedbackMode) Validate() error {
	if slices.Contains(feedbackModeValues, m) {
		return nil
	}
	return fmt.Errorf("%w: feedback mode", ErrInvalidTargetBrief)
}

type PedagogyPreferences struct {
	Format              LearningFormat `json:"format"`
	TheoryPracticeRatio *string        `json:"theoryPracticeRatio"`
	LearningModes       []LearningMode `json:"learningModes"`
	ProjectBased        bool           `json:"projectBased"`
	IncludeQuizzes      bool           `json:"includeQuizzes"`
	IncludeExercises    bool           `json:"includeExercises"`
	IncludeCodeLabs     bool           `json:"includeCodeLabs"`
	FeedbackMode        FeedbackMode   `json:"feedbackMode"`
}

func (p PedagogyPreferences) Validate() error {
	if err := p.Format.Validate(); err != nil {
		return err
	}
	if p.FeedbackMode != "" {
		if err := p.FeedbackMode.Validate(); err != nil {
			return err
		}
	}
	for _, mode := range p.LearningModes {
		if err := mode.Validate(); err != nil {
			return err
		}
	}
	if len(uniqueLearningModes(p.LearningModes)) != len(p.LearningModes) {
		return fmt.Errorf("%w: duplicate learning mode", ErrInvalidTargetBrief)
	}
	return nil
}

func uniqueLearningModes(values []LearningMode) []LearningMode {
	seen := make(map[LearningMode]struct{}, len(values))
	result := make([]LearningMode, 0, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
