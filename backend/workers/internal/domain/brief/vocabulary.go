package brief

import (
	"slices"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

var levelValues = []Level{LevelBeginner, LevelIntermediate, LevelAdvanced, LevelExpert, LevelUnknown}

var courseLanguageValues = []CourseLanguage{CourseLanguageFR, CourseLanguageEN}

var briefFieldSourceValues = []BriefFieldSource{
	BriefFieldSourceExplicit, BriefFieldSourceClarification, BriefFieldSourceInferred, BriefFieldSourceDefault,
}

var briefConfidenceValues = []BriefConfidence{BriefConfidenceLow, BriefConfidenceMedium, BriefConfidenceHigh}

var scopeDepthValues = []ScopeDepth{ScopeDepthOverview, ScopeDepthPractical, ScopeDepthProfessional, ScopeDepthAdvanced}

var scheduleModeValues = []ScheduleMode{ScheduleModeFlexible, ScheduleModeDeadline}

var learningPaceValues = []LearningPace{LearningPaceRelaxed, LearningPaceStandard, LearningPaceIntensive}

var learningFormatValues = []LearningFormat{
	LearningFormatBalanced, LearningFormatTheory, LearningFormatPractice, LearningFormatProject, LearningFormatAssessment,
}

var learningModeValues = []LearningMode{
	LearningModeExplanation, LearningModeGuidedPractice, LearningModeHandsOn,
	LearningModeTroubleshooting, LearningModeQuiz, LearningModeProject,
}

var feedbackModeValues = []FeedbackMode{FeedbackImmediate, FeedbackOnDemand, FeedbackFinal}

var assessmentMethodValues = []AssessmentMethod{
	AssessmentQuiz, AssessmentExercise, AssessmentProject, AssessmentSelfCheck, AssessmentInterview,
}

var briefFieldAssessmentStatusValues = []BriefFieldAssessmentStatus{
	BriefFieldKnown, BriefFieldMissing, BriefFieldAmbiguous, BriefFieldConflicting,
}

// targetBriefFieldPaths lists every path a model may target. Paths use the
// JSON names of TargetBrief. version, confirmedAt and resolution.* belong to
// the server and are deliberately absent.
var targetBriefFieldPaths = []BriefFieldPath{
	"title", "synopsis", "subject", "currentLevel", "targetLevel", "goals", "primaryGoal", "secondaryGoals",
	"language", "targetAudience", "targetRole", "professionalContext", "useCase", "priorExperience", "prerequisites",
	"scope.includedTopics", "scope.excludedTopics", "scope.requiredTechnologies", "scope.forbiddenTechnologies", "scope.depth",
	"schedule.mode", "schedule.weeklyAvailabilityMinutes", "schedule.sessionDurationMinutes", "schedule.deadline", "schedule.pace",
	"pedagogy.format", "pedagogy.theoryPracticeRatio", "pedagogy.learningModes", "pedagogy.projectBased",
	"pedagogy.includeQuizzes", "pedagogy.includeExercises", "pedagogy.includeCodeLabs", "pedagogy.feedbackMode",
	"environment", "environment.operatingSystem", "environment.architecture", "environment.runtimeVersions", "environment.tools",
	"environment.cloudProvider", "environment.database", "environment.executionMode", "assessment.methods",
	"assessment.successCriteria", "assessment.passingCriteria", "assessment.finalAssessmentRequired", "assessment.certification",
	"finalProject", "constraints.allowedTools", "constraints.forbiddenTools", "constraints.accessibilityNeeds",
	"constraints.securityConstraints", "constraints.productionContext", "constraints.privacyConstraints", "constraints.other",
	"freshness.requiresCurrentInformation", "freshness.referenceDate", "freshness.officialSourcesOnly", "freshness.targetRelease",
}

// BriefEnumValues returns the accepted values of each closed vocabulary,
// keyed by its Go type name.
func EnumValues() map[string][]string {
	return map[string][]string{
		"Level":                      textutil.Strings(levelValues),
		"CourseLanguage":             textutil.Strings(courseLanguageValues),
		"BriefFieldSource":           textutil.Strings(briefFieldSourceValues),
		"BriefConfidence":            textutil.Strings(briefConfidenceValues),
		"ScopeDepth":                 textutil.Strings(scopeDepthValues),
		"ScheduleMode":               textutil.Strings(scheduleModeValues),
		"LearningPace":               textutil.Strings(learningPaceValues),
		"LearningFormat":             textutil.Strings(learningFormatValues),
		"LearningMode":               textutil.Strings(learningModeValues),
		"FeedbackMode":               textutil.Strings(feedbackModeValues),
		"AssessmentMethod":           textutil.Strings(assessmentMethodValues),
		"BriefFieldAssessmentStatus": textutil.Strings(briefFieldAssessmentStatusValues),
		"BriefFieldPath":             textutil.Strings(targetBriefFieldPaths),
	}
}

// DraftSentinelEnums names the vocabularies whose draft value may be the
// empty string while the brief is still being collected.
func DraftSentinelEnums() []string {
	return []string{"Level", "CourseLanguage", "ScopeDepth", "ScheduleMode", "LearningPace", "LearningFormat", "FeedbackMode"}
}

// TargetBriefFieldPaths returns the canonical targetable brief paths.
func TargetBriefFieldPaths() []BriefFieldPath {
	return slices.Clone(targetBriefFieldPaths)
}
