package domain

import (
	"fmt"
	"time"
)

type QuestionnairePolicy struct {
	Version string `json:"version"`
	// UnlimitedCollection disables collection quotas and the overall collection deadline.
	// Missing in legacy persisted policies means false, preserving their original limits.
	UnlimitedCollection       bool          `json:"unlimitedCollection"`
	MaxForms                  int           `json:"maxForms"`
	MaxQuestionsPerForm       int           `json:"maxQuestionsPerForm"`
	MaxQuestionsTotal         int           `json:"maxQuestionsTotal"`
	MaxRequiredQuestionsTotal int           `json:"maxRequiredQuestionsTotal"`
	MaxOptionalQuestionsTotal int           `json:"maxOptionalQuestionsTotal"`
	MaxAgentTurns             int           `json:"maxAgentTurns"`
	MaxCollectionTime         time.Duration `json:"maxCollectionTime"`
	MaxDependencyDepth        int           `json:"maxDependencyDepth"`
	MaxOptionsPerQuestion     int           `json:"maxOptionsPerQuestion"`
	MaxQuestionLength         int           `json:"maxQuestionLength"`
	MaxOptionLength           int           `json:"maxOptionLength"`
	MaxAnswerLength           int           `json:"maxAnswerLength"`
}

func DefaultQuestionnairePolicy() QuestionnairePolicy {
	return QuestionnairePolicy{
		Version:                   "v2",
		UnlimitedCollection:       true,
		MaxForms:                  3,
		MaxQuestionsPerForm:       4,
		MaxQuestionsTotal:         10,
		MaxRequiredQuestionsTotal: 8,
		MaxOptionalQuestionsTotal: 2,
		MaxAgentTurns:             4,
		MaxCollectionTime:         30 * time.Minute,
		MaxDependencyDepth:        2,
		MaxOptionsPerQuestion:     5,
		MaxQuestionLength:         300,
		MaxOptionLength:           150,
		MaxAnswerLength:           2000,
	}
}

func (p QuestionnairePolicy) Validate() error {
	if normalizeText(p.Version) == "" {
		return fmt.Errorf("%w: policy version", ErrInvalidQuestionnairePolicy)
	}
	limits := map[string]int{
		"max forms":              p.MaxForms,
		"max questions per form": p.MaxQuestionsPerForm,
		"max questions total":    p.MaxQuestionsTotal,
		"max agent turns":        p.MaxAgentTurns,
		"max dependency depth":   p.MaxDependencyDepth,
		"max options":            p.MaxOptionsPerQuestion,
		"max question length":    p.MaxQuestionLength,
		"max option length":      p.MaxOptionLength,
		"max answer length":      p.MaxAnswerLength,
	}
	for name, value := range limits {
		if value <= 0 {
			return fmt.Errorf("%w: %s", ErrInvalidQuestionnairePolicy, name)
		}
	}
	if p.MaxRequiredQuestionsTotal < 0 || p.MaxOptionalQuestionsTotal < 0 {
		return fmt.Errorf("%w: question type limits", ErrInvalidQuestionnairePolicy)
	}
	if p.MaxQuestionsTotal < p.MaxQuestionsPerForm ||
		p.MaxQuestionsTotal > p.MaxForms*p.MaxQuestionsPerForm ||
		p.MaxRequiredQuestionsTotal > p.MaxQuestionsTotal ||
		p.MaxOptionalQuestionsTotal > p.MaxQuestionsTotal ||
		p.MaxRequiredQuestionsTotal+p.MaxOptionalQuestionsTotal > p.MaxQuestionsTotal {
		return fmt.Errorf("%w: question limits", ErrInvalidQuestionnairePolicy)
	}
	if p.MaxCollectionTime <= 0 {
		return fmt.Errorf("%w: collection time", ErrInvalidQuestionnairePolicy)
	}
	return nil
}

type QuestionnaireUsage struct {
	FormsGenerated     int        `json:"formsGenerated"`
	QuestionsGenerated int        `json:"questionsGenerated"`
	RequiredGenerated  int        `json:"requiredGenerated"`
	OptionalGenerated  int        `json:"optionalGenerated"`
	QuestionsAnswered  int        `json:"questionsAnswered"`
	AgentTurns         int        `json:"agentTurns"`
	InputTokens        int        `json:"inputTokens"`
	OutputTokens       int        `json:"outputTokens"`
	StartedAt          time.Time  `json:"startedAt"`
	LastActivityAt     time.Time  `json:"lastActivityAt"`
	CompletedAt        *time.Time `json:"completedAt"`
}

// QuestionnaireBudget describes how many additional questions may be proposed.
// It does not grant permission to ask them: session state and deadlines still apply.
type QuestionnaireBudget struct {
	Forms             int `json:"forms"`
	QuestionsPerRound int `json:"questionsPerRound"`
	QuestionsTotal    int `json:"questionsTotal"`
	RequiredQuestions int `json:"requiredQuestions"`
	OptionalQuestions int `json:"optionalQuestions"`
}

// RemainingQuestionnaireBudget returns nil for unlimited collection; a non-nil
// budget with zero remaining questions means an enabled quota is exhausted.
func (s RequirementsSession) RemainingQuestionnaireBudget() *QuestionnaireBudget {
	if s.Policy.UnlimitedCollection {
		return nil
	}
	budget := QuestionnaireBudget{
		Forms:             max(0, s.Policy.MaxForms-s.Usage.FormsGenerated),
		QuestionsTotal:    max(0, s.Policy.MaxQuestionsTotal-s.Usage.QuestionsGenerated),
		RequiredQuestions: max(0, s.Policy.MaxRequiredQuestionsTotal-s.Usage.RequiredGenerated),
		OptionalQuestions: max(0, s.Policy.MaxOptionalQuestionsTotal-s.Usage.OptionalGenerated),
	}
	if budget.Forms > 0 {
		budget.QuestionsPerRound = min(s.Policy.MaxQuestionsPerForm, budget.QuestionsTotal, budget.RequiredQuestions+budget.OptionalQuestions)
	}
	return &budget
}
