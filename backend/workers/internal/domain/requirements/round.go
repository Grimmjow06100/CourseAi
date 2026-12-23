package requirements

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// QuestionnaireDraft is an AI-produced set of questions that has not yet
// been assigned a persisted round identity.
type QuestionnaireDraft struct {
	Version       int                     `json:"version"`
	Questions     []QuestionnaireQuestion `json:"questions"`
	RawOutput     []byte                  `json:"rawOutput"`
	PromptVersion string                  `json:"promptVersion"`
}

func (d QuestionnaireDraft) Validate(policy QuestionnairePolicy, previouslyAsked []string) error {
	if d.Version <= 0 {
		return fmt.Errorf("%w: questionnaire draft version", ErrInvalidQuestionnaire)
	}
	if textutil.CollapseWhitespace(d.PromptVersion) == "" || len(d.RawOutput) == 0 || !json.Valid(d.RawOutput) {
		return fmt.Errorf("%w: questionnaire draft metadata", ErrInvalidQuestionnaire)
	}
	return (QuestionnaireRound{Questions: d.Questions}).ValidatePayload(policy, previouslyAsked)
}

type QuestionnaireRound struct {
	ID               uuid.UUID                `json:"id"`
	RequestID        uuid.UUID                `json:"requestId"`
	SourceAnalysisID uuid.UUID                `json:"sourceAnalysisId"`
	Sequence         int                      `json:"sequence"`
	Version          int                      `json:"version"`
	Status           QuestionnaireRoundStatus `json:"status"`
	Questions        []QuestionnaireQuestion  `json:"questions"`
	RawOutput        []byte                   `json:"rawOutput"`
	PromptVersion    string                   `json:"promptVersion"`
	CreatedAt        time.Time                `json:"createdAt"`
	AnsweredAt       *time.Time               `json:"answeredAt"`
}

func (r QuestionnaireRound) Validate(policy QuestionnairePolicy, previouslyAsked []string) error {
	if r.ID == uuid.Nil || r.RequestID == uuid.Nil || r.SourceAnalysisID == uuid.Nil {
		return fmt.Errorf("%w: round identity", ErrInvalidQuestionnaire)
	}
	if r.Sequence <= 0 || r.Version <= 0 {
		return fmt.Errorf("%w: round sequence", ErrInvalidQuestionnaire)
	}
	switch r.Status {
	case QuestionnaireRoundDraft, QuestionnaireRoundAwaitingAnswer,
		QuestionnaireRoundAnswered, QuestionnaireRoundExpired:
	default:
		return fmt.Errorf("%w: round status", ErrInvalidQuestionnaire)
	}
	if textutil.CollapseWhitespace(r.PromptVersion) == "" || r.CreatedAt.IsZero() {
		return fmt.Errorf("%w: round metadata", ErrInvalidQuestionnaire)
	}
	if len(r.RawOutput) == 0 || !json.Valid(r.RawOutput) {
		return fmt.Errorf("%w: raw questionnaire output", ErrInvalidQuestionnaire)
	}
	if r.Status == QuestionnaireRoundAnswered && r.AnsweredAt == nil {
		return fmt.Errorf("%w: answered round timestamp", ErrInvalidQuestionnaire)
	}
	if r.Status != QuestionnaireRoundAnswered && r.AnsweredAt != nil {
		return fmt.Errorf("%w: unexpected answer timestamp", ErrInvalidQuestionnaire)
	}
	return r.validateQuestions(policy, previouslyAsked)
}

// ValidatePayload validates an AI-produced round before the application has
// assigned persistence identifiers and lifecycle metadata.
func (r QuestionnaireRound) ValidatePayload(policy QuestionnairePolicy, previouslyAsked []string) error {
	if err := r.validateQuestions(policy, previouslyAsked); err != nil {
		return err
	}
	for _, question := range r.Questions {
		if err := question.ValidateGeneratedInteraction(); err != nil {
			return err
		}
	}
	return nil
}

func (r QuestionnaireRound) validateQuestions(policy QuestionnairePolicy, previouslyAsked []string) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	if len(r.Questions) == 0 || (!policy.UnlimitedCollection && len(r.Questions) > policy.MaxQuestionsPerForm) {
		return fmt.Errorf("%w: question count", ErrInvalidQuestionnaire)
	}
	if !policy.UnlimitedCollection && len(previouslyAsked)+len(r.Questions) > policy.MaxQuestionsTotal {
		return fmt.Errorf("%w: proposed round exceeds remaining question budget", ErrInvalidQuestionnaire)
	}
	questions := make(map[string]QuestionnaireQuestion, len(r.Questions))
	questionIndexes := make(map[string]int, len(r.Questions))
	for index, question := range r.Questions {
		if textutil.Contains(previouslyAsked, question.ID) {
			return fmt.Errorf("%w: repeated question %s", ErrInvalidQuestionnaire, question.ID)
		}
		if _, exists := questions[question.ID]; exists {
			return fmt.Errorf("%w: duplicate question %s", ErrInvalidQuestionnaire, question.ID)
		}
		if err := question.Validate(policy); err != nil {
			return err
		}
		questions[question.ID] = question
		questionIndexes[question.ID] = index
	}
	if err := validateQuestionDependencies(questions, questionIndexes, r.Questions, policy.MaxDependencyDepth); err != nil {
		return err
	}
	return nil
}

func (r QuestionnaireRound) ValidateAnswers(answers []QuestionnaireAnswer) error {
	questions := make(map[string]QuestionnaireQuestion, len(r.Questions))
	for _, question := range r.Questions {
		questions[question.ID] = question
	}
	answersByID := make(map[string]QuestionnaireAnswer, len(answers))
	for _, answer := range answers {
		question, exists := questions[answer.QuestionID]
		if !exists {
			return fmt.Errorf("%w: %s", ErrInvalidQuestionnaireAnswer, answer.QuestionID)
		}
		if _, duplicate := answersByID[answer.QuestionID]; duplicate {
			return fmt.Errorf("%w: duplicate question %s", ErrInvalidQuestionnaireAnswer, answer.QuestionID)
		}
		if err := answer.Validate(question); err != nil {
			return err
		}
		answersByID[answer.QuestionID] = answer
	}
	for _, answer := range answers {
		question := questions[answer.QuestionID]
		if !question.IsApplicable(answersByID) {
			return fmt.Errorf("%w: inactive question %s", ErrInvalidQuestionnaireAnswer, answer.QuestionID)
		}
	}
	for _, question := range r.Questions {
		if question.Required && question.IsApplicable(answersByID) {
			if _, exists := answersByID[question.ID]; !exists {
				return fmt.Errorf("%w: %s", ErrQuestionnaireAnswerMissing, question.ID)
			}
		}
	}
	return nil
}

type QuestionnaireRoundStatus string

const (
	QuestionnaireRoundDraft          QuestionnaireRoundStatus = "draft"
	QuestionnaireRoundAwaitingAnswer QuestionnaireRoundStatus = "awaiting_answer"
	QuestionnaireRoundAnswered       QuestionnaireRoundStatus = "answered"
	QuestionnaireRoundExpired        QuestionnaireRoundStatus = "expired"
)

func questionIDs(questions []QuestionnaireQuestion) []string {
	ids := make([]string, 0, len(questions))
	for _, question := range questions {
		ids = append(ids, question.ID)
	}
	return ids
}
