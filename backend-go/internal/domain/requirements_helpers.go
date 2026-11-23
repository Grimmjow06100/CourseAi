package domain

import (
	"fmt"
	"time"
)

func validateQuestionDependencies(questions map[string]QuestionnaireQuestion, indexes map[string]int, ordered []QuestionnaireQuestion, maxDepth int) error {
	for index, question := range ordered {
		if question.DependsOn == nil {
			continue
		}
		parent, exists := questions[question.DependsOn.QuestionID]
		if !exists {
			return fmt.Errorf("%w: unknown parent %s", ErrInvalidQuestionnaireDependency, question.DependsOn.QuestionID)
		}
		if parent.Type != QuestionnaireQuestionSingleChoice && parent.Type != QuestionnaireQuestionMultiChoice {
			return fmt.Errorf("%w: parent must be a choice question", ErrInvalidQuestionnaireDependency)
		}
		if indexes[question.DependsOn.QuestionID] >= index {
			return fmt.Errorf("%w: parent must precede child", ErrInvalidQuestionnaireDependency)
		}
		for _, allowedValue := range question.DependsOn.AllowedValues {
			if !containsString(parent.optionValues(), allowedValue) {
				return fmt.Errorf("%w: parent option not allowed", ErrInvalidQuestionnaireDependency)
			}
		}
		if depth, err := questionDependencyDepth(question.ID, questions, map[string]bool{}); err != nil {
			return err
		} else if depth > maxDepth {
			return fmt.Errorf("%w: depth %d", ErrQuestionnaireDepthExceeded, depth)
		}
	}
	return nil
}

func questionDependencyDepth(id string, questions map[string]QuestionnaireQuestion, visiting map[string]bool) (int, error) {
	if visiting[id] {
		return 0, ErrQuestionnaireDependencyCycle
	}
	question, exists := questions[id]
	if !exists || question.DependsOn == nil {
		return 0, nil
	}
	visiting[id] = true
	depth, err := questionDependencyDepth(question.DependsOn.QuestionID, questions, visiting)
	delete(visiting, id)
	if err != nil {
		return 0, err
	}
	return depth + 1, nil
}

func (q QuestionnaireQuestion) optionValues() []string {
	values := make([]string, 0, len(q.Options))
	for _, option := range q.Options {
		values = append(values, normalizeText(option.Value))
	}
	return values
}

func questionIDs(questions []QuestionnaireQuestion) []string {
	ids := make([]string, 0, len(questions))
	for _, question := range questions {
		ids = append(ids, question.ID)
	}
	return ids
}

func validateStringCollection(name string, values []string) error {
	for _, value := range values {
		if normalizeText(value) == "" {
			return fmt.Errorf("%w: %s", ErrInvalidTargetBrief, name)
		}
	}
	return nil
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		normalized := normalizeText(value)
		if normalized == "" {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	return result
}

func normalizeBriefFieldPaths(values []BriefFieldPath) ([]BriefFieldPath, error) {
	seen := make(map[BriefFieldPath]struct{}, len(values))
	result := make([]BriefFieldPath, 0, len(values))
	for _, value := range values {
		normalized := BriefFieldPath(normalizeText(string(value)))
		if err := normalized.Validate(); err != nil {
			return nil, err
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	return result, nil
}

func containsString(values []string, target string) bool {
	target = normalizeText(target)
	for _, value := range values {
		if normalizeText(value) == target {
			return true
		}
	}
	return false
}

func cloneQuestionCondition(condition *QuestionCondition) *QuestionCondition {
	if condition == nil {
		return nil
	}
	clone := *condition
	clone.AllowedValues = normalizeStringSlice(condition.AllowedValues)
	return &clone
}

func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	clone := normalizeText(*value)
	return &clone
}

func cloneIntPointer(value *int) *int {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneInt64Pointer(value *int64) *int64 {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneBoolPointer(value *bool) *bool {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneTechnologyRequirements(values []TechnologyRequirement) []TechnologyRequirement {
	result := make([]TechnologyRequirement, 0, len(values))
	for _, value := range values {
		clone := value
		clone.Name = normalizeText(value.Name)
		clone.Version = cloneStringPointer(value.Version)
		clone.Usage = cloneStringPointer(value.Usage)
		result = append(result, clone)
	}
	return result
}

func cloneTechnicalEnvironment(value *TechnicalEnvironment) *TechnicalEnvironment {
	if value == nil {
		return nil
	}
	clone := *value
	clone.OperatingSystem = cloneStringPointer(value.OperatingSystem)
	clone.Architecture = cloneStringPointer(value.Architecture)
	clone.CloudProvider = cloneStringPointer(value.CloudProvider)
	clone.Database = cloneStringPointer(value.Database)
	clone.ExecutionMode = cloneStringPointer(value.ExecutionMode)
	clone.Tools = normalizeStringSlice(value.Tools)
	clone.RuntimeVersions = append([]RuntimeRequirement(nil), value.RuntimeVersions...)
	for index := range clone.RuntimeVersions {
		clone.RuntimeVersions[index].Name = normalizeText(clone.RuntimeVersions[index].Name)
		clone.RuntimeVersions[index].Version = cloneStringPointer(value.RuntimeVersions[index].Version)
	}
	return &clone
}

func cloneFinalProject(value *FinalProjectBrief) *FinalProjectBrief {
	if value == nil {
		return nil
	}
	clone := *value
	clone.Deliverables = normalizeStringSlice(value.Deliverables)
	clone.Constraints = normalizeStringSlice(value.Constraints)
	clone.RequiredSkills = normalizeStringSlice(value.RequiredSkills)
	return &clone
}

func cloneCourseConstraints(value CourseConstraints) CourseConstraints {
	clone := value
	clone.AllowedTools = normalizeStringSlice(value.AllowedTools)
	clone.ForbiddenTools = normalizeStringSlice(value.ForbiddenTools)
	clone.AccessibilityNeeds = normalizeStringSlice(value.AccessibilityNeeds)
	clone.SecurityConstraints = normalizeStringSlice(value.SecurityConstraints)
	clone.PrivacyConstraints = normalizeStringSlice(value.PrivacyConstraints)
	clone.Other = normalizeStringSlice(value.Other)
	return clone
}

func cloneBriefResolution(value BriefResolution) BriefResolution {
	clone := value
	clone.Assumptions = append([]BriefAssumption(nil), value.Assumptions...)
	clone.Conflicts = cloneBriefConflicts(value.Conflicts)
	clone.Evidence = append([]BriefFieldEvidence(nil), value.Evidence...)
	return clone
}

func cloneBriefConflicts(values []BriefConflict) []BriefConflict {
	clones := make([]BriefConflict, 0, len(values))
	for _, conflict := range values {
		conflictClone := conflict
		conflictClone.Fields = append([]BriefFieldPath(nil), conflict.Fields...)
		clones = append(clones, conflictClone)
	}
	return clones
}
