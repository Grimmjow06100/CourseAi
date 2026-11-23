package domain

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestOversizedRoundDoesNotExhaustRemainingQuestionBudget(t *testing.T) {
	for _, tc := range []struct {
		name               string
		required, optional int
	}{
		{"total", 1, 3}, {"required", 2, 0}, {"optional", 0, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Date(2026, 10, 15, 21, 20, 0, 0, time.UTC)
			session := sessionWithSevenAnsweredQuestions(t, now)
			before := session.Clone()
			round := budgetTestRound(session, tc.required, tc.optional, now)
			err := session.RegisterRound(round, now)
			if !errors.Is(err, ErrInvalidQuestionnaire) || errors.Is(err, ErrQuestionnaireLimitReached) {
				t.Fatalf("oversized provider proposal should be retryable, got %v", err)
			}
			if !reflect.DeepEqual(session, before) {
				t.Fatal("rejected round changed the session")
			}
			if err := session.RegisterRound(budgetTestRound(session, 1, 2, now), now); err != nil {
				t.Fatalf("remaining three questions must still be usable: %v", err)
			}
		})
	}
}

func sessionWithSevenAnsweredQuestions(t *testing.T, now time.Time) RequirementsSession {
	t.Helper()
	policy := DefaultQuestionnairePolicy()
	policy.UnlimitedCollection = false
	session, err := NewRequirementsSession(uuid.New(), uuid.New(), policy, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{4, 3} {
		analysis := GenerationAnalysis{ID: uuid.New(), RequestID: session.RequestID, Version: session.Usage.AgentTurns + 1, BasedOnRequirementsVersion: session.Version, Decision: AnalysisDecisionAskQuestions, FieldsToClarify: []BriefFieldPath{"primaryGoal"}, RawOutput: []byte(`{}`), PromptVersion: "test", CompletedAt: now}
		if err := session.ApplyAnalysis(analysis, RequirementsUpdate{MissingRequiredFields: []BriefFieldPath{"primaryGoal"}}, now); err != nil {
			t.Fatal(err)
		}
		round := budgetTestRound(session, count, 0, now)
		if err := session.RegisterRound(round, now); err != nil {
			t.Fatal(err)
		}
		answers := make([]QuestionnaireAnswer, 0, count)
		for _, q := range round.Questions {
			answers = append(answers, QuestionnaireAnswer{QuestionID: q.ID, Text: stringPointer("Apprendre")})
		}
		if err := session.SubmitAnswers(round.ID, answers, now); err != nil {
			t.Fatal(err)
		}
	}
	return session
}

func budgetTestRound(session RequirementsSession, required, optional int, now time.Time) QuestionnaireRound {
	round := questionnaireTestRound(session.RequestID, *session.LatestAnalysisID, session.Usage.FormsGenerated+1, "budget", "primaryGoal", now)
	question := round.Questions[0]
	round.Questions = nil
	for i := 0; i < required+optional; i++ {
		q := question
		q.ID = fmt.Sprintf("round-%d-question-%d", round.Sequence, i)
		q.Required = i < required
		round.Questions = append(round.Questions, q)
	}
	return round
}
