package requirements

import "github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"

var analysisDecisionValues = []AnalysisDecision{
	AnalysisDecisionAskQuestions, AnalysisDecisionReadyForConfirmation, AnalysisDecisionOutOfScope,
}

var questionnaireQuestionTypeValues = []QuestionnaireQuestionType{
	QuestionnaireQuestionSingleChoice, QuestionnaireQuestionMultiChoice, QuestionnaireQuestionFreeText,
	QuestionnaireQuestionDuration, QuestionnaireQuestionNumber, QuestionnaireQuestionBoolean,
}

// EnumValues returns the closed vocabularies of this package by Go type name.
func EnumValues() map[string][]string {
	return map[string][]string{
		"AnalysisDecision":          textutil.Strings(analysisDecisionValues),
		"QuestionnaireQuestionType": textutil.Strings(questionnaireQuestionTypeValues),
	}
}
