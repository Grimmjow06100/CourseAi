package requirements_test

import (
	"errors"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements/requirementstest"
)

func TestQuestionnaireQuestionValidatesTargetFieldsAndDependencies(t *testing.T) {
	t.Parallel()

	policy := requirementstest.Policy()
	parent := requirements.QuestionnaireQuestion{
		ID:           "goal",
		TargetFields: []brief.BriefFieldPath{"primaryGoal"},
		Type:         requirements.QuestionnaireQuestionSingleChoice,
		Question:     "Quel est votre objectif ?",
		Required:     true,
		Options: []requirements.QuestionnaireOption{
			{Value: "api", Label: "Construire une API"},
			{Value: "cli", Label: "Construire un outil CLI"},
		},
	}
	child := requirements.QuestionnaireQuestion{
		ID:           "api-context",
		TargetFields: []brief.BriefFieldPath{"professionalContext"},
		Type:         requirements.QuestionnaireQuestionFreeText,
		Question:     "Dans quel contexte allez-vous utiliser cette API ?",
		Required:     true,
		MaxLength:    500,
		DependsOn:    &requirements.QuestionCondition{QuestionID: "goal", AllowedValues: []string{"api"}},
	}
	round := requirements.QuestionnaireRound{Questions: []requirements.QuestionnaireQuestion{parent, child}}
	if err := round.ValidatePayload(policy, nil); err != nil {
		t.Fatalf("valid dependent questionnaire rejected: %v", err)
	}

	child.TargetFields = []brief.BriefFieldPath{"unknown.field"}
	if err := (requirements.QuestionnaireRound{Questions: []requirements.QuestionnaireQuestion{parent, child}}).ValidatePayload(policy, nil); !errors.Is(err, requirements.ErrInvalidQuestionnaire) {
		t.Fatalf("unknown target field error = %v", err)
	}

	child.TargetFields = []brief.BriefFieldPath{"professionalContext"}
	child.DependsOn = &requirements.QuestionCondition{QuestionID: "missing", AllowedValues: []string{"api"}}
	if err := (requirements.QuestionnaireRound{Questions: []requirements.QuestionnaireQuestion{parent, child}}).ValidatePayload(policy, nil); !errors.Is(err, requirements.ErrInvalidQuestionnaireDependency) {
		t.Fatalf("unknown dependency error = %v", err)
	}
}

func TestQuestionnaireAnswersRespectConditionalQuestionsAndTypes(t *testing.T) {
	t.Parallel()

	parent := requirements.QuestionnaireQuestion{
		ID:           "goal",
		TargetFields: []brief.BriefFieldPath{"primaryGoal"},
		Type:         requirements.QuestionnaireQuestionSingleChoice,
		Question:     "Objectif ?",
		Required:     true,
		Options: []requirements.QuestionnaireOption{
			{Value: "api", Label: "API"},
			{Value: "cli", Label: "CLI"},
		},
	}
	child := requirements.QuestionnaireQuestion{
		ID:           "context",
		TargetFields: []brief.BriefFieldPath{"professionalContext"},
		Type:         requirements.QuestionnaireQuestionFreeText,
		Question:     "Contexte ?",
		Required:     true,
		MaxLength:    100,
		DependsOn:    &requirements.QuestionCondition{QuestionID: "goal", AllowedValues: []string{"api"}},
	}
	round := requirements.QuestionnaireRound{Questions: []requirements.QuestionnaireQuestion{parent, child}}
	answers := []requirements.QuestionnaireAnswer{
		{QuestionID: "context", Text: new("projet professionnel")},
		{QuestionID: "goal", SelectedValues: []string{"api"}},
	}
	if err := round.ValidateAnswers(answers); err != nil {
		t.Fatalf("valid answers in reverse order rejected: %v", err)
	}

	invalid := []requirements.QuestionnaireAnswer{
		{QuestionID: "goal", Text: new("api")},
		{QuestionID: "context", Text: new("contexte")},
	}
	if err := round.ValidateAnswers(invalid); !errors.Is(err, requirements.ErrInvalidQuestionnaireAnswer) {
		t.Fatalf("invalid answer shape error = %v", err)
	}
}

func TestGeneratedQuestionsUseOneDecisionAndAppropriateInput(t *testing.T) {
	for _, tc := range []struct {
		field brief.BriefFieldPath
		kind  requirements.QuestionnaireQuestionType
	}{
		{"currentLevel", requirements.QuestionnaireQuestionSingleChoice},
		{"language", requirements.QuestionnaireQuestionSingleChoice},
		{"scope.requiredTechnologies", requirements.QuestionnaireQuestionMultiChoice},
		{"schedule.weeklyAvailabilityMinutes", requirements.QuestionnaireQuestionDuration},
		{"pedagogy.theoryPracticeRatio", requirements.QuestionnaireQuestionNumber},
		{"pedagogy.includeExercises", requirements.QuestionnaireQuestionBoolean},
	} {
		t.Run(string(tc.field), func(t *testing.T) {
			q := requirements.QuestionnaireQuestion{TargetFields: []brief.BriefFieldPath{tc.field}, Type: requirements.QuestionnaireQuestionFreeText}
			if !errors.Is(q.ValidateGeneratedInteraction(), requirements.ErrInvalidQuestionnaire) {
				t.Fatal("structured field accepted as free text")
			}
			q.Type = tc.kind
			if err := q.ValidateGeneratedInteraction(); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, fields := range [][]brief.BriefFieldPath{{}, {"currentLevel", "useCase"}, {"environment"}} {
		q := requirements.QuestionnaireQuestion{TargetFields: fields, Type: requirements.QuestionnaireQuestionFreeText}
		if !errors.Is(q.ValidateGeneratedInteraction(), requirements.ErrInvalidQuestionnaire) {
			t.Fatalf("compound target accepted: %v", fields)
		}
	}
	q := requirements.QuestionnaireQuestion{TargetFields: []brief.BriefFieldPath{"useCase"}, Type: requirements.QuestionnaireQuestionFreeText}
	if err := q.ValidateGeneratedInteraction(); err != nil {
		t.Fatalf("personal project should allow free text: %v", err)
	}
}

func TestHistoricalCompoundQuestionRemainsReadable(t *testing.T) {
	q := requirements.QuestionnaireQuestion{ID: "legacy", Question: "Votre niveau et votre projet ?", Type: requirements.QuestionnaireQuestionFreeText, TargetFields: []brief.BriefFieldPath{"currentLevel", "useCase"}, MaxLength: 500}
	if err := q.Validate(requirementstest.Policy()); err != nil {
		t.Fatal(err)
	}
	if err := (requirements.QuestionnaireRound{Questions: []requirements.QuestionnaireQuestion{q}}).ValidatePayload(requirementstest.Policy(), nil); !errors.Is(err, requirements.ErrInvalidQuestionnaire) {
		t.Fatalf("new proposal accepted legacy compound interaction: %v", err)
	}
}
