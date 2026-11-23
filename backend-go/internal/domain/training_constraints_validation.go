package domain

import (
	"fmt"
	"strings"
)

func (s ScopeDefinition) Validate() error {
	if err := s.Depth.Validate(); err != nil {
		return err
	}
	if err := validateStringCollection("included topics", s.IncludedTopics); err != nil {
		return err
	}
	if err := validateStringCollection("excluded topics", s.ExcludedTopics); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(s.RequiredTechnologies))
	for _, technology := range s.RequiredTechnologies {
		name := normalizeText(technology.Name)
		if name == "" {
			return fmt.Errorf("%w: required technology", ErrInvalidTargetBrief)
		}
		if _, exists := seen[strings.ToLower(name)]; exists {
			return fmt.Errorf("%w: duplicate required technology %s", ErrInvalidTargetBrief, name)
		}
		seen[strings.ToLower(name)] = struct{}{}
	}
	if err := validateStringCollection("forbidden technologies", s.ForbiddenTechnologies); err != nil {
		return err
	}
	included := make(map[string]struct{}, len(s.IncludedTopics))
	for _, topic := range s.IncludedTopics {
		included[strings.ToLower(normalizeText(topic))] = struct{}{}
	}
	for _, topic := range s.ExcludedTopics {
		if _, exists := included[strings.ToLower(normalizeText(topic))]; exists {
			return fmt.Errorf("%w: topic is both included and excluded", ErrInvalidTargetBrief)
		}
	}
	forbidden := make(map[string]struct{}, len(s.ForbiddenTechnologies))
	for _, technology := range s.ForbiddenTechnologies {
		forbidden[strings.ToLower(normalizeText(technology))] = struct{}{}
	}
	for _, technology := range s.RequiredTechnologies {
		if _, exists := forbidden[strings.ToLower(normalizeText(technology.Name))]; exists {
			return fmt.Errorf("%w: technology is both required and forbidden", ErrInvalidTargetBrief)
		}
	}
	return nil
}

func (s ScheduleConstraints) Validate() error {
	if err := s.Mode.Validate(); err != nil {
		return err
	}
	if s.WeeklyAvailabilityMinutes < 0 || s.SessionDurationMinutes < 0 {
		return fmt.Errorf("%w: schedule duration", ErrInvalidTargetBrief)
	}
	if s.Mode == ScheduleModeDeadline && s.Deadline == nil {
		return fmt.Errorf("%w: deadline", ErrInvalidTargetBrief)
	}
	if s.WeeklyAvailabilityMinutes > 0 && s.SessionDurationMinutes > s.WeeklyAvailabilityMinutes {
		return fmt.Errorf("%w: session exceeds weekly availability", ErrInvalidTargetBrief)
	}
	if s.Pace != "" {
		return s.Pace.Validate()
	}
	return nil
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

func (e TechnicalEnvironment) Validate() error {
	if len(e.RuntimeVersions) == 0 && len(e.Tools) == 0 && e.OperatingSystem == nil &&
		e.CloudProvider == nil && e.Database == nil && e.ExecutionMode == nil {
		return fmt.Errorf("%w: empty technical environment", ErrInvalidTargetBrief)
	}
	seen := make(map[string]struct{}, len(e.RuntimeVersions))
	for _, runtime := range e.RuntimeVersions {
		name := normalizeText(runtime.Name)
		if name == "" {
			return fmt.Errorf("%w: runtime name", ErrInvalidTargetBrief)
		}
		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			return fmt.Errorf("%w: duplicate runtime %s", ErrInvalidTargetBrief, name)
		}
		seen[key] = struct{}{}
	}
	return nil
}

func (a AssessmentDefinition) Validate() error {
	if len(uniqueAssessmentMethods(a.Methods)) != len(a.Methods) {
		return fmt.Errorf("%w: duplicate assessment method", ErrInvalidTargetBrief)
	}
	for _, method := range a.Methods {
		if err := method.Validate(); err != nil {
			return err
		}
	}
	if a.Certification != nil && normalizeText(a.Certification.Name) == "" {
		return fmt.Errorf("%w: certification name", ErrInvalidTargetBrief)
	}
	return nil
}

func (f FreshnessRequirements) Validate() error {
	if f.TargetRelease != nil && normalizeText(*f.TargetRelease) == "" {
		return fmt.Errorf("%w: target release", ErrInvalidTargetBrief)
	}
	return nil
}

func (p FinalProjectBrief) Validate() error {
	if err := requireNotBlank("final project title", p.Title); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
	}
	if err := requireNotBlank("final project description", p.Description); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
	}
	if len(normalizeStringSlice(p.Deliverables)) == 0 {
		return fmt.Errorf("%w: final project deliverables", ErrInvalidTargetBrief)
	}
	return nil
}

func (c CourseConstraints) Validate() error {
	if err := validateStringCollection("allowed tools", c.AllowedTools); err != nil {
		return err
	}
	if err := validateStringCollection("forbidden tools", c.ForbiddenTools); err != nil {
		return err
	}
	if err := validateStringCollection("accessibility needs", c.AccessibilityNeeds); err != nil {
		return err
	}
	if err := validateStringCollection("security constraints", c.SecurityConstraints); err != nil {
		return err
	}
	if err := validateStringCollection("privacy constraints", c.PrivacyConstraints); err != nil {
		return err
	}
	return validateStringCollection("other constraints", c.Other)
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

func uniqueAssessmentMethods(values []AssessmentMethod) []AssessmentMethod {
	seen := make(map[AssessmentMethod]struct{}, len(values))
	result := make([]AssessmentMethod, 0, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func levelRank(level Level) int {
	switch level {
	case LevelBeginner:
		return 1
	case LevelIntermediate:
		return 2
	case LevelAdvanced:
		return 3
	case LevelExpert:
		return 4
	default:
		return 0
	}
}
