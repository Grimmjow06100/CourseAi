package domain

import (
	"errors"
	"testing"
)

func TestGeneratedQuestionsUseOneDecisionAndAppropriateInput(t *testing.T) {
	for _, tc := range []struct {
		field BriefFieldPath
		kind  QuestionnaireQuestionType
	}{
		{"currentLevel", QuestionnaireQuestionSingleChoice},
		{"language", QuestionnaireQuestionSingleChoice},
		{"scope.requiredTechnologies", QuestionnaireQuestionMultiChoice},
		{"schedule.weeklyAvailabilityMinutes", QuestionnaireQuestionDuration},
		{"pedagogy.theoryPracticeRatio", QuestionnaireQuestionNumber},
		{"pedagogy.includeExercises", QuestionnaireQuestionBoolean},
	} {
		t.Run(string(tc.field), func(t *testing.T) {
			q := QuestionnaireQuestion{TargetFields: []BriefFieldPath{tc.field}, Type: QuestionnaireQuestionFreeText}
			if !errors.Is(q.ValidateGeneratedInteraction(), ErrInvalidQuestionnaire) {
				t.Fatal("structured field accepted as free text")
			}
			q.Type = tc.kind
			if err := q.ValidateGeneratedInteraction(); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, fields := range [][]BriefFieldPath{{}, {"currentLevel", "useCase"}, {"environment"}} {
		q := QuestionnaireQuestion{TargetFields: fields, Type: QuestionnaireQuestionFreeText}
		if !errors.Is(q.ValidateGeneratedInteraction(), ErrInvalidQuestionnaire) {
			t.Fatalf("compound target accepted: %v", fields)
		}
	}
	q := QuestionnaireQuestion{TargetFields: []BriefFieldPath{"useCase"}, Type: QuestionnaireQuestionFreeText}
	if err := q.ValidateGeneratedInteraction(); err != nil {
		t.Fatalf("personal project should allow free text: %v", err)
	}
}

func TestHistoricalCompoundQuestionRemainsReadable(t *testing.T) {
	q := QuestionnaireQuestion{ID: "legacy", Question: "Votre niveau et votre projet ?", Type: QuestionnaireQuestionFreeText, TargetFields: []BriefFieldPath{"currentLevel", "useCase"}, MaxLength: 500}
	if err := q.Validate(DefaultQuestionnairePolicy()); err != nil {
		t.Fatal(err)
	}
	if err := (QuestionnaireRound{Questions: []QuestionnaireQuestion{q}}).ValidatePayload(DefaultQuestionnairePolicy(), nil); !errors.Is(err, ErrInvalidQuestionnaire) {
		t.Fatalf("new proposal accepted legacy compound interaction: %v", err)
	}
}
