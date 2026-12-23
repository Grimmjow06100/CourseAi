package brief

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type ScopeDepth string

const (
	ScopeDepthOverview     ScopeDepth = "overview"
	ScopeDepthPractical    ScopeDepth = "practical"
	ScopeDepthProfessional ScopeDepth = "professional"
	ScopeDepthAdvanced     ScopeDepth = "advanced"
)

func (d ScopeDepth) Validate() error {
	if slices.Contains(scopeDepthValues, d) {
		return nil
	}
	return fmt.Errorf("%w: scope depth", ErrInvalidTargetBrief)
}

type ScopeDefinition struct {
	IncludedTopics        []string                `json:"includedTopics"`
	ExcludedTopics        []string                `json:"excludedTopics"`
	RequiredTechnologies  []TechnologyRequirement `json:"requiredTechnologies"`
	ForbiddenTechnologies []string                `json:"forbiddenTechnologies"`
	Depth                 ScopeDepth              `json:"depth"`
}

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
		name := textutil.CollapseWhitespace(technology.Name)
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
		included[strings.ToLower(textutil.CollapseWhitespace(topic))] = struct{}{}
	}
	for _, topic := range s.ExcludedTopics {
		if _, exists := included[strings.ToLower(textutil.CollapseWhitespace(topic))]; exists {
			return fmt.Errorf("%w: topic is both included and excluded", ErrInvalidTargetBrief)
		}
	}
	forbidden := make(map[string]struct{}, len(s.ForbiddenTechnologies))
	for _, technology := range s.ForbiddenTechnologies {
		forbidden[strings.ToLower(textutil.CollapseWhitespace(technology))] = struct{}{}
	}
	for _, technology := range s.RequiredTechnologies {
		if _, exists := forbidden[strings.ToLower(textutil.CollapseWhitespace(technology.Name))]; exists {
			return fmt.Errorf("%w: technology is both required and forbidden", ErrInvalidTargetBrief)
		}
	}
	return nil
}

type TechnologyRequirement struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
	Usage   *string `json:"usage"`
}

type CourseConstraints struct {
	AllowedTools        []string `json:"allowedTools"`
	ForbiddenTools      []string `json:"forbiddenTools"`
	AccessibilityNeeds  []string `json:"accessibilityNeeds"`
	SecurityConstraints []string `json:"securityConstraints"`
	ProductionContext   bool     `json:"productionContext"`
	PrivacyConstraints  []string `json:"privacyConstraints"`
	Other               []string `json:"other"`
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

type FreshnessRequirements struct {
	RequiresCurrentInformation bool       `json:"requiresCurrentInformation"`
	ReferenceDate              *time.Time `json:"referenceDate"`
	OfficialSourcesOnly        bool       `json:"officialSourcesOnly"`
	TargetRelease              *string    `json:"targetRelease"`
}

func (f FreshnessRequirements) Validate() error {
	if f.TargetRelease != nil && textutil.CollapseWhitespace(*f.TargetRelease) == "" {
		return fmt.Errorf("%w: target release", ErrInvalidTargetBrief)
	}
	return nil
}

func validateStringCollection(name string, values []string) error {
	for _, value := range values {
		if textutil.CollapseWhitespace(value) == "" {
			return fmt.Errorf("%w: %s", ErrInvalidTargetBrief, name)
		}
	}
	return nil
}
