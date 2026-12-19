package domain

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDefaultCollectionContinuesBeyondFormerQuotasAndDeadline(t *testing.T) {
	now := time.Date(2026, 10, 19, 10, 0, 0, 0, time.UTC)
	policy := DefaultQuestionnairePolicy()
	if !policy.UnlimitedCollection {
		t.Fatal("collection must default to unlimited")
	}
	session, err := NewRequirementsSession(uuid.New(), uuid.New(), policy, now)
	if err != nil {
		t.Fatal(err)
	}
	for turn := 1; turn <= 12; turn++ {
		now = now.Add(24 * time.Hour)
		analysis := GenerationAnalysis{ID: uuid.New(), RequestID: session.RequestID, Version: turn, BasedOnRequirementsVersion: session.Version, Decision: AnalysisDecisionAskQuestions, FieldsToClarify: []BriefFieldPath{"primaryGoal"}, RawOutput: []byte(`{}`), PromptVersion: "test", CompletedAt: now}
		if err := session.ApplyAnalysis(analysis, RequirementsUpdate{MissingRequiredFields: []BriefFieldPath{"primaryGoal"}}, now); err != nil {
			t.Fatal(err)
		}
		round := budgetTestRound(session, 3, 3, now)
		if err := session.RegisterRound(round, now); err != nil {
			t.Fatalf("turn %d: %v", turn, err)
		}
		answers := make([]QuestionnaireAnswer, 0, len(round.Questions))
		for _, q := range round.Questions {
			answers = append(answers, QuestionnaireAnswer{QuestionID: q.ID, Text: stringPointer(fmt.Sprintf("Objectif %d", turn))})
		}
		if err := session.SubmitAnswers(round.ID, answers, now); err != nil {
			t.Fatal(err)
		}
	}
	if session.RemainingQuestionnaireBudget() != nil {
		t.Fatal("unlimited must not expose a finite budget")
	}
	if err := session.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := session.CanAnalyzeAt(now); err != nil {
		t.Fatal(err)
	}
	var restored RequirementsSession
	raw, _ := json.Marshal(session)
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if !restored.Policy.UnlimitedCollection || restored.Validate() != nil {
		t.Fatal("unlimited policy lost during persistence")
	}
}

func TestLegacyPoliciesKeepTheirLimits(t *testing.T) {
	p := DefaultQuestionnairePolicy()
	raw, _ := json.Marshal(p)
	var legacy map[string]json.RawMessage
	_ = json.Unmarshal(raw, &legacy)
	delete(legacy, "UnlimitedCollection")
	raw, _ = json.Marshal(legacy)
	var restored QuestionnairePolicy
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.UnlimitedCollection || restored.Validate() != nil {
		t.Fatal("legacy policy changed")
	}
}
