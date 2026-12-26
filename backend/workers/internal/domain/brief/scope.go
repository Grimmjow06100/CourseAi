package brief

import (
	"fmt"
	"slices"
	"strings"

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

func validateStringCollection(name string, values []string) error {
	for _, value := range values {
		if textutil.CollapseWhitespace(value) == "" {
			return fmt.Errorf("%w: %s", ErrInvalidTargetBrief, name)
		}
	}
	return nil
}
