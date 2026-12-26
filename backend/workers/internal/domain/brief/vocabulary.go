package brief

import (
	"slices"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

var levelValues = []Level{LevelBeginner, LevelIntermediate, LevelAdvanced, LevelExpert, LevelUnknown}

var courseLanguageValues = []CourseLanguage{CourseLanguageFR, CourseLanguageEN}

var briefFieldSourceValues = []BriefFieldSource{
	BriefFieldSourceExplicit, BriefFieldSourceClarification, BriefFieldSourceInferred, BriefFieldSourceDefault,
	BriefFieldSourceUserEdit,
}

var briefConfidenceValues = []BriefConfidence{BriefConfidenceLow, BriefConfidenceMedium, BriefConfidenceHigh}

var scopeDepthValues = []ScopeDepth{ScopeDepthOverview, ScopeDepthPractical, ScopeDepthProfessional, ScopeDepthAdvanced}

// targetBriefFieldPaths lists every path a model may target. Paths use the
// JSON names of TargetBrief. version, confirmedAt and resolution.* belong to
// the server and are deliberately absent.
var targetBriefFieldPaths = []BriefFieldPath{
	"title", "synopsis", "subject", "language", "currentLevel", "targetLevel", "goals",
	"learner.audience", "learner.role", "learner.context", "learner.priorExperience", "learner.setup", "prerequisites",
	"scope.includedTopics", "scope.excludedTopics", "scope.requiredTechnologies", "scope.forbiddenTechnologies", "scope.depth",
	"assessment.successCriteria", "assessment.certification",
}

// EnumValues returns the accepted values of each closed vocabulary, keyed by its
// Go type name.
func EnumValues() map[string][]string {
	return map[string][]string{
		"Level":            textutil.Strings(levelValues),
		"CourseLanguage":   textutil.Strings(courseLanguageValues),
		"BriefFieldSource": textutil.Strings(briefFieldSourceValues),
		"BriefConfidence":  textutil.Strings(briefConfidenceValues),
		"ScopeDepth":       textutil.Strings(scopeDepthValues),
		"BriefFieldPath":   textutil.Strings(targetBriefFieldPaths),
	}
}

// ClosedFieldValues returns the values of a field with a closed vocabulary, or
// nil when the field accepts any text.
func ClosedFieldValues(field BriefFieldPath) []string {
	switch field {
	case "currentLevel", "targetLevel":
		return textutil.Strings(levelValues)
	case "language":
		return textutil.Strings(courseLanguageValues)
	case "scope.depth":
		return textutil.Strings(scopeDepthValues)
	default:
		return nil
	}
}

// ModelFieldSources are the origins a model may report. The server adds the others
// when the learner answers or corrects a field.
func ModelFieldSources() []BriefFieldSource {
	return []BriefFieldSource{BriefFieldSourceExplicit, BriefFieldSourceInferred, BriefFieldSourceClarification, BriefFieldSourceDefault}
}

// DraftSentinelEnums names the vocabularies whose draft value may be the
// empty string while the brief is still being collected.
func DraftSentinelEnums() []string {
	return []string{"Level", "CourseLanguage", "ScopeDepth"}
}

// TargetBriefFieldPaths returns the canonical targetable brief paths.
func TargetBriefFieldPaths() []BriefFieldPath {
	return slices.Clone(targetBriefFieldPaths)
}
