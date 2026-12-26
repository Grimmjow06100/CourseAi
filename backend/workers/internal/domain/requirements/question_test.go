package requirements

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
)

func testPolicy() QuestionnairePolicy {
	return QuestionnairePolicy{MaxRootQuestions: 8, MaxQuestions: 16, MaxDependencyDepth: 2,
		MaxOptionsPerQuestion: 5, MaxQuestionLength: 300, MaxOptionLength: 150}
}

func choice(id string, field brief.BriefFieldPath, values ...string) QuestionnaireQuestion {
	question := QuestionnaireQuestion{ID: id, TargetFields: []brief.BriefFieldPath{field},
		Type: QuestionnaireQuestionSingleChoice, Question: "Quel choix ?", Required: true, MaxAnswers: 1}
	for _, value := range values {
		question.Options = append(question.Options, QuestionnaireOption{Value: value, Label: "Option " + value})
	}
	return question
}

func multi(id string, field brief.BriefFieldPath, values ...string) QuestionnaireQuestion {
	question := choice(id, field, values...)
	question.Type, question.MaxAnswers = QuestionnaireQuestionMultiChoice, len(values)
	return question
}

func boolean(id string, field brief.BriefFieldPath) QuestionnaireQuestion {
	return QuestionnaireQuestion{ID: id, TargetFields: []brief.BriefFieldPath{field},
		Type: QuestionnaireQuestionBoolean, Question: "Oui ou non ?", Required: true}
}

func (q QuestionnaireQuestion) when(parent string, values ...string) QuestionnaireQuestion {
	q.DependsOn = &QuestionCondition{QuestionID: parent, AllowedValues: values}
	return q
}

func TestQuestionnaireAcceptsNestedQuestionsOnTheSameField(t *testing.T) {
	questionnaire := Questionnaire{Questions: []QuestionnaireQuestion{
		boolean("certified", "assessment.certification"),
		choice("provider", "assessment.certification", "aws", "azure", "none").when("certified", "true"),
		choice("exam", "assessment.certification", "saa", "dva", "unknown").when("provider", "aws"),
		choice("level", "currentLevel", "beginner", "expert"),
	}}
	if err := questionnaire.Validate(testPolicy()); err != nil {
		t.Fatalf("valid questionnaire rejected: %v", err)
	}
}

func TestQuestionnaireRefusesWhatTheLearnerCannotAnswer(t *testing.T) {
	level := choice("level", "currentLevel", "beginner", "advanced")
	manyRoots := []QuestionnaireQuestion{}
	for index := range 9 {
		manyRoots = append(manyRoots, choice(fmt.Sprintf("q%d", index), "currentLevel", "beginner", "advanced"))
	}
	twoFields := level
	twoFields.TargetFields = []brief.BriefFieldPath{"currentLevel", "targetLevel"}
	for name, test := range map[string]struct {
		questions []QuestionnaireQuestion
		want      error
	}{
		"empty":                    {nil, ErrInvalidQuestionnaire},
		"too many roots":           {manyRoots, ErrInvalidQuestionnaire},
		"duplicate question":       {[]QuestionnaireQuestion{level, level}, ErrInvalidQuestionnaire},
		"two fields":               {[]QuestionnaireQuestion{twoFields}, ErrInvalidQuestionnaire},
		"single option":            {[]QuestionnaireQuestion{choice("level", "currentLevel", "beginner")}, ErrInvalidQuestionnaire},
		"value outside the enum":   {[]QuestionnaireQuestion{choice("level", "currentLevel", "beginner", "guru")}, ErrInvalidQuestionnaire},
		"open subject not neutral": {[]QuestionnaireQuestion{choice("goal", "goals", "api", "cli")}, ErrInvalidQuestionnaire},
		"written field":            {[]QuestionnaireQuestion{choice("title", "title", "a", "none")}, ErrInvalidQuestionnaire},
		"boolean level":            {[]QuestionnaireQuestion{boolean("level", "currentLevel")}, ErrInvalidQuestionnaire},
		"parent after child":       {[]QuestionnaireQuestion{level.when("later", "x")}, ErrInvalidQuestionnaireDependency},
		"value of another parent": {[]QuestionnaireQuestion{level,
			choice("goal", "goals", "api", "none").when("level", "expert")}, ErrInvalidQuestionnaireDependency},
		"boolean parent value": {[]QuestionnaireQuestion{boolean("certified", "assessment.certification"),
			choice("goal", "goals", "api", "none").when("certified", "yes")}, ErrInvalidQuestionnaireDependency},
		"too deep": {[]QuestionnaireQuestion{level,
			choice("a", "goals", "x", "none").when("level", "beginner"),
			choice("b", "goals", "x", "none").when("a", "x"),
			choice("c", "goals", "x", "none").when("b", "x")}, ErrQuestionnaireDepthExceeded},
	} {
		t.Run(name, func(t *testing.T) {
			if err := (Questionnaire{Questions: test.questions}).Validate(testPolicy()); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestAnswersFollowTheVisibleQuestions(t *testing.T) {
	questionnaire := Questionnaire{Questions: []QuestionnaireQuestion{
		boolean("certified", "assessment.certification"),
		choice("exam", "assessment.certification", "saa", "unknown").when("certified", "true"),
		multi("tools", "scope.requiredTechnologies", "Go", "Docker", "no_preference"),
	}}
	yes, no := true, false
	tools := QuestionnaireAnswer{QuestionID: "tools", SelectedValues: []string{"Go", "Docker"}}
	for name, test := range map[string]struct {
		answers []QuestionnaireAnswer
		want    error
	}{
		"hidden child skipped":  {[]QuestionnaireAnswer{tools, {QuestionID: "certified", Boolean: &no}}, nil},
		"visible child missing": {[]QuestionnaireAnswer{tools, {QuestionID: "certified", Boolean: &yes}}, ErrQuestionnaireAnswerMissing},
		"hidden child answered": {[]QuestionnaireAnswer{tools, {QuestionID: "certified", Boolean: &no},
			{QuestionID: "exam", SelectedValues: []string{"saa"}}}, ErrInvalidQuestionnaireAnswer},
		"unknown question": {[]QuestionnaireAnswer{tools, {QuestionID: "certified", Boolean: &no},
			{QuestionID: "other", Boolean: &no}}, ErrInvalidQuestionnaireAnswer},
		"neutral with others": {[]QuestionnaireAnswer{{QuestionID: "certified", Boolean: &no},
			{QuestionID: "tools", SelectedValues: []string{"Go", "no_preference"}}}, ErrInvalidQuestionnaireAnswer},
		"unknown option": {[]QuestionnaireAnswer{{QuestionID: "certified", Boolean: &no},
			{QuestionID: "tools", SelectedValues: []string{"Rust"}}}, ErrInvalidQuestionnaireAnswer},
	} {
		t.Run(name, func(t *testing.T) {
			if err := questionnaire.ValidateAnswers(test.answers); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestFinalBriefMustKeepTheClosedAnswers(t *testing.T) {
	questionnaire := Questionnaire{Questions: []QuestionnaireQuestion{
		choice("level", "currentLevel", "beginner", "advanced", "unknown"),
		multi("tools", "scope.requiredTechnologies", "postgresql", "no_preference"),
	}}
	answers := []QuestionnaireAnswer{{QuestionID: "level", SelectedValues: []string{"advanced"}},
		{QuestionID: "tools", SelectedValues: []string{"postgresql"}}}
	final := brief.TargetBrief{CurrentLevel: brief.LevelAdvanced,
		Scope: brief.ScopeDefinition{RequiredTechnologies: []brief.TechnologyRequirement{{Name: "PostgreSQL"}}}}
	if err := questionnaire.VerifyAnswers(final, answers); err != nil {
		t.Fatalf("respected answers rejected: %v", err)
	}
	final.CurrentLevel = brief.LevelBeginner
	if err := questionnaire.VerifyAnswers(final, answers); !errors.Is(err, ErrAnswerIgnored) {
		t.Fatalf("ignored level error = %v", err)
	}
	answers[0].SelectedValues = []string{"unknown"}
	if err := questionnaire.VerifyAnswers(final, answers); err != nil {
		t.Fatalf("a neutral answer must leave the choice to the model: %v", err)
	}
	final.Scope.RequiredTechnologies = nil
	if err := questionnaire.VerifyAnswers(final, answers); !errors.Is(err, ErrAnswerIgnored) {
		t.Fatalf("ignored technology error = %v", err)
	}
}

func TestAnsweredFieldsHaveTheAnswerAsOrigin(t *testing.T) {
	questionnaire := Questionnaire{Questions: []QuestionnaireQuestion{
		choice("level", "currentLevel", "beginner", "unknown"), choice("goal", "goals", "api", "none")}}
	deductions := questionnaire.Deductions(
		[]brief.FieldDeduction{{FieldPath: "language", Source: brief.BriefFieldSourceInferred, Confidence: brief.BriefConfidenceHigh},
			{FieldPath: "currentLevel", Source: brief.BriefFieldSourceInferred, Confidence: brief.BriefConfidenceLow}},
		[]QuestionnaireAnswer{{QuestionID: "level", SelectedValues: []string{"beginner"}}, {QuestionID: "goal", SelectedValues: []string{"none"}}})
	got := map[brief.BriefFieldPath]brief.BriefFieldSource{}
	for _, deduction := range deductions {
		if err := deduction.Validate(); err != nil {
			t.Fatal(err)
		}
		got[deduction.FieldPath] = deduction.Source
	}
	if len(deductions) != 3 || got["language"] != "inferred" || got["currentLevel"] != "clarification" || got["goals"] != "default" {
		t.Fatalf("deductions = %+v", deductions)
	}
}
