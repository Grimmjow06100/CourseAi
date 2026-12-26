// Package requirements describes the single questionnaire that completes a
// brief. The API owns the session; the worker proposes the questions, then the
// final brief.
package requirements

import (
	"slices"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

var analysisDecisionValues = []AnalysisDecision{
	AnalysisDecisionAskQuestions, AnalysisDecisionReadyForConfirmation, AnalysisDecisionOutOfScope,
}

var questionnaireQuestionTypeValues = []QuestionnaireQuestionType{
	QuestionnaireQuestionSingleChoice, QuestionnaireQuestionMultiChoice, QuestionnaireQuestionBoolean,
}

// neutralOptionValues are the reserved option values of a learner who does not
// choose: no preference, does not know, none of the options.
var neutralOptionValues = []string{"no_preference", "unknown", "none"}

// IsNeutralOption reports whether an option value expresses no choice.
func IsNeutralOption(value string) bool { return slices.Contains(neutralOptionValues, value) }

// NeutralOptionValues returns the reserved values of the neutral options.
func NeutralOptionValues() []string { return slices.Clone(neutralOptionValues) }

// EnumValues returns the closed vocabularies of this package by Go type name.
func EnumValues() map[string][]string {
	return map[string][]string{
		"AnalysisDecision":          textutil.Strings(analysisDecisionValues),
		"QuestionnaireQuestionType": textutil.Strings(questionnaireQuestionTypeValues),
	}
}
