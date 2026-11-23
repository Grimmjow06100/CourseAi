package domain

import "fmt"

// ValidateGeneratedInteraction applies to new proposals only. Historical rounds
// remain readable and answerable using their original interaction contract.
func (q QuestionnaireQuestion) ValidateGeneratedInteraction() error {
	if len(q.TargetFields) != 1 {
		return fmt.Errorf("%w: each generated question must target exactly one field", ErrInvalidQuestionnaire)
	}
	field := q.TargetFields[0]
	if field == "environment" {
		return fmt.Errorf("%w: ask about one specific environment field", ErrInvalidQuestionnaire)
	}
	want := questionnaireFieldType(field)
	if want != "" && q.Type != want {
		return fmt.Errorf("%w: field %s requires question type %s", ErrInvalidQuestionnaire, field, want)
	}
	return nil
}

func questionnaireFieldType(field BriefFieldPath) QuestionnaireQuestionType {
	switch field {
	case "currentLevel", "targetLevel", "language", "scope.depth", "schedule.mode", "schedule.pace",
		"pedagogy.format", "pedagogy.feedbackMode":
		return QuestionnaireQuestionSingleChoice
	case "scope.requiredTechnologies", "scope.forbiddenTechnologies", "pedagogy.learningModes",
		"assessment.methods", "environment.tools":
		return QuestionnaireQuestionMultiChoice
	case "schedule.weeklyAvailabilityMinutes", "schedule.sessionDurationMinutes":
		return QuestionnaireQuestionDuration
	case "pedagogy.theoryPracticeRatio":
		return QuestionnaireQuestionNumber
	case "pedagogy.projectBased", "pedagogy.includeQuizzes", "pedagogy.includeExercises", "pedagogy.includeCodeLabs",
		"assessment.finalAssessmentRequired", "constraints.productionContext", "freshness.requiresCurrentInformation", "freshness.officialSourcesOnly":
		return QuestionnaireQuestionBoolean
	default:
		return ""
	}
}
