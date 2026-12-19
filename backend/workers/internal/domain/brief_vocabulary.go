package domain

import "slices"

// This file is the single Go source for the closed vocabularies of the target
// brief and of the requirements analysis. Validate methods, the LLM JSON
// Schema and the OpenAPI contract test all read these lists.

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

var analysisDecisionValues = []AnalysisDecision{
	AnalysisDecisionAskQuestions, AnalysisDecisionReadyForConfirmation, AnalysisDecisionOutOfScope,
}

var briefFieldAssessmentStatusValues = []BriefFieldAssessmentStatus{
	BriefFieldKnown, BriefFieldMissing, BriefFieldAmbiguous, BriefFieldConflicting,
}

var questionnaireQuestionTypeValues = []QuestionnaireQuestionType{
	QuestionnaireQuestionSingleChoice, QuestionnaireQuestionMultiChoice, QuestionnaireQuestionFreeText,
	QuestionnaireQuestionDuration, QuestionnaireQuestionNumber, QuestionnaireQuestionBoolean,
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
func BriefEnumValues() map[string][]string {
	return map[string][]string{
		"Level":                      enumStrings(levelValues),
		"CourseLanguage":             enumStrings(courseLanguageValues),
		"BriefFieldSource":           enumStrings(briefFieldSourceValues),
		"BriefConfidence":            enumStrings(briefConfidenceValues),
		"ScopeDepth":                 enumStrings(scopeDepthValues),
		"ScheduleMode":               enumStrings(scheduleModeValues),
		"LearningPace":               enumStrings(learningPaceValues),
		"LearningFormat":             enumStrings(learningFormatValues),
		"LearningMode":               enumStrings(learningModeValues),
		"FeedbackMode":               enumStrings(feedbackModeValues),
		"AssessmentMethod":           enumStrings(assessmentMethodValues),
		"AnalysisDecision":           enumStrings(analysisDecisionValues),
		"BriefFieldAssessmentStatus": enumStrings(briefFieldAssessmentStatusValues),
		"QuestionnaireQuestionType":  enumStrings(questionnaireQuestionTypeValues),
		"BriefFieldPath":             enumStrings(targetBriefFieldPaths),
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

func enumStrings[T ~string](values []T) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = string(value)
	}
	return result
}
