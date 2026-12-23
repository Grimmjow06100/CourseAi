package requirements_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements/requirementstest"
	"github.com/google/uuid"
)

var sessionStart = time.Date(2026, time.October, 5, 12, 0, 0, 0, time.UTC)

// answeredSession is the state the API sends after the user answered one form.
func answeredSession() requirements.RequirementsSession {
	session := requirementstest.Session(sessionStart)
	analysisID, answeredAt := uuid.New(), sessionStart.Add(time.Minute)
	round := requirements.QuestionnaireRound{
		ID: uuid.New(), RequestID: session.RequestID, SourceAnalysisID: analysisID, Sequence: 1, Version: 1,
		Status: requirements.QuestionnaireRoundAnswered, RawOutput: []byte(`{}`), PromptVersion: "requirements-v2",
		CreatedAt: sessionStart, AnsweredAt: &answeredAt,
		Questions: []requirements.QuestionnaireQuestion{{
			ID: "goal", TargetFields: []brief.BriefFieldPath{"primaryGoal"}, Question: "Quel est votre objectif ?",
			Type: requirements.QuestionnaireQuestionFreeText, Required: true, MaxLength: 100,
		}},
	}
	session.LatestAnalysisID = &analysisID
	session.Rounds, session.CurrentRound = []requirements.QuestionnaireRound{round}, &round
	session.AskedQuestionIDs = []string{"goal"}
	session.Answers = []requirements.QuestionnaireAnswer{{RoundID: round.ID, QuestionID: "goal", Text: new("Apprendre Go")}}
	session.Usage.FormsGenerated, session.Usage.AgentTurns = 1, 1
	session.Usage.QuestionsGenerated, session.Usage.RequiredGenerated, session.Usage.QuestionsAnswered = 1, 1, 1
	return session
}

func TestSessionAcceptsItsRoundHistory(t *testing.T) {
	for name, session := range map[string]requirements.RequirementsSession{
		"new": requirementstest.Session(sessionStart), "answered": answeredSession(),
	} {
		if err := session.Validate(); err != nil {
			t.Errorf("%s session: %v", name, err)
		}
	}
}

func TestSessionRejectsAnInconsistentState(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*requirements.RequirementsSession)
		want   error
	}{
		{"identity", func(s *requirements.RequirementsSession) { s.ID = uuid.Nil }, requirements.ErrInvalidRequirementsSession},
		{"status", func(s *requirements.RequirementsSession) { s.Status = "paused" }, requirements.ErrInvalidRequirementsSession},
		{"stop reason", func(s *requirements.RequirementsSession) {
			s.StopReason = new(requirements.RequirementsStopTimeout)
		}, requirements.ErrInvalidRequirementsSession},
		{"missing analysis", func(s *requirements.RequirementsSession) { s.LatestAnalysisID = nil }, requirements.ErrInvalidRequirementsSession},
		{"question counter", func(s *requirements.RequirementsSession) { s.AskedQuestionIDs = nil }, requirements.ErrInvalidQuestionnaire},
		{"foreign round", func(s *requirements.RequirementsSession) { s.Rounds[0].RequestID = uuid.New() }, requirements.ErrInvalidQuestionnaire},
		{"answer of another round", func(s *requirements.RequirementsSession) { s.Answers[0].RoundID = uuid.New() }, requirements.ErrInvalidQuestionnaireAnswer},
		{"unknown missing field", func(s *requirements.RequirementsSession) {
			s.MissingRequiredFields = []brief.BriefFieldPath{"unknown.field"}
		}, brief.ErrInvalidFieldPath},
		{"incomplete brief ready", func(s *requirements.RequirementsSession) {
			s.Status = requirements.RequirementsReadyForConfirmation
		}, brief.ErrGenerationBriefIncomplete},
		{"exceeded quota", func(s *requirements.RequirementsSession) {
			s.Policy.UnlimitedCollection, s.Usage.AgentTurns = false, s.Policy.MaxAgentTurns+1
		}, requirements.ErrQuestionnaireLimitReached},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := answeredSession()
			tc.change(&session)
			if err := session.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestUnlimitedCollectionIgnoresQuotas(t *testing.T) {
	session := answeredSession()
	session.Usage.AgentTurns = session.Policy.MaxAgentTurns + 1
	if err := session.Validate(); err != nil {
		t.Fatal(err)
	}
	if session.RemainingQuestionnaireBudget() != nil {
		t.Fatal("unlimited must not expose a finite budget")
	}
}

func TestLegacyPoliciesKeepTheirLimits(t *testing.T) {
	p := requirementstest.Policy()
	raw, _ := json.Marshal(p)
	var legacy map[string]json.RawMessage
	_ = json.Unmarshal(raw, &legacy)
	delete(legacy, "unlimitedCollection")
	raw, _ = json.Marshal(legacy)
	var restored requirements.QuestionnairePolicy
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.UnlimitedCollection || restored.Validate() != nil {
		t.Fatal("legacy policy changed")
	}
}
