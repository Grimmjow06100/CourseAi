// Package requirements describes the analysis turns and questionnaires that
// complete a brief. The API owns the session; the worker reads and validates it.
package requirements

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// RequirementsSession owns the mutable requirements state. Questionnaire
// rounds are optional children used only when the analysis needs user input.
type RequirementsSession struct {
	ID                    uuid.UUID                 `json:"id"`
	RequestID             uuid.UUID                 `json:"requestId"`
	Version               int                       `json:"version"`
	Policy                QuestionnairePolicy       `json:"policy"`
	Usage                 QuestionnaireUsage        `json:"usage"`
	Status                RequirementsSessionStatus `json:"status"`
	DraftBrief            brief.TargetBrief         `json:"draftBrief"`
	Rounds                []QuestionnaireRound      `json:"rounds"`
	CurrentRound          *QuestionnaireRound       `json:"currentRound"`
	Answers               []QuestionnaireAnswer     `json:"answers"`
	AskedQuestionIDs      []string                  `json:"askedQuestionIds"`
	MissingRequiredFields []brief.BriefFieldPath    `json:"missingRequiredFields"`
	Assumptions           []brief.BriefAssumption   `json:"assumptions"`
	Conflicts             []brief.BriefConflict     `json:"conflicts"`
	LatestAnalysisID      *uuid.UUID                `json:"latestAnalysisId"`
	StopReason            *RequirementsStopReason   `json:"stopReason"`
	LastAnswerSubmittedAt *time.Time                `json:"lastAnswerSubmittedAt"`
	CreatedAt             time.Time                 `json:"createdAt"`
	UpdatedAt             time.Time                 `json:"updatedAt"`
}

func (s RequirementsSession) Validate() error {
	if s.ID == uuid.Nil || s.RequestID == uuid.Nil {
		return fmt.Errorf("%w: session identity", ErrInvalidRequirementsSession)
	}
	if s.Version <= 0 {
		return fmt.Errorf("%w: session version", ErrInvalidRequirementsSession)
	}
	if err := s.Policy.Validate(); err != nil {
		return err
	}
	switch s.Status {
	case RequirementsCollecting, RequirementsAwaitingAnswer,
		RequirementsReadyForConfirmation, RequirementsOutOfScope,
		RequirementsExhausted, RequirementsCompleted,
		RequirementsCancelled, RequirementsFailed:
	default:
		return fmt.Errorf("%w: session status", ErrInvalidRequirementsSession)
	}
	if s.Usage.FormsGenerated < 0 ||
		s.Usage.QuestionsGenerated < 0 ||
		s.Usage.RequiredGenerated < 0 ||
		s.Usage.OptionalGenerated < 0 ||
		s.Usage.QuestionsAnswered < 0 ||
		s.Usage.AgentTurns < 0 {
		return fmt.Errorf("%w: negative usage", ErrInvalidQuestionnaire)
	}
	if s.Usage.RequiredGenerated+s.Usage.OptionalGenerated != s.Usage.QuestionsGenerated {
		return fmt.Errorf("%w: question counters", ErrInvalidQuestionnaire)
	}
	if s.Usage.QuestionsAnswered > s.Usage.QuestionsGenerated {
		return fmt.Errorf("%w: answered question counter", ErrInvalidQuestionnaire)
	}
	if len(s.Answers) != s.Usage.QuestionsAnswered {
		return fmt.Errorf("%w: answer counter", ErrInvalidQuestionnaire)
	}
	if !s.Policy.UnlimitedCollection && (s.Usage.FormsGenerated > s.Policy.MaxForms ||
		s.Usage.QuestionsGenerated > s.Policy.MaxQuestionsTotal ||
		s.Usage.RequiredGenerated > s.Policy.MaxRequiredQuestionsTotal ||
		s.Usage.OptionalGenerated > s.Policy.MaxOptionalQuestionsTotal ||
		s.Usage.AgentTurns > s.Policy.MaxAgentTurns) {
		return ErrQuestionnaireLimitReached
	}
	if s.CreatedAt.IsZero() || s.UpdatedAt.IsZero() || s.Usage.StartedAt.IsZero() || s.Usage.LastActivityAt.IsZero() {
		return fmt.Errorf("%w: session timestamps", ErrInvalidRequirementsSession)
	}
	if s.UpdatedAt.Before(s.CreatedAt) || s.Usage.LastActivityAt.Before(s.Usage.StartedAt) {
		return fmt.Errorf("%w: session timestamp order", ErrInvalidRequirementsSession)
	}
	if isRequirementsSessionTerminal(s.Status) {
		if s.Usage.CompletedAt == nil {
			return fmt.Errorf("%w: completion time", ErrInvalidRequirementsSession)
		}
	} else if s.Usage.CompletedAt != nil {
		return fmt.Errorf("%w: unexpected completion time", ErrInvalidRequirementsSession)
	}
	if len(textutil.Unique(s.AskedQuestionIDs)) != len(s.AskedQuestionIDs) {
		return fmt.Errorf("%w: duplicate asked question", ErrInvalidQuestionnaire)
	}
	if len(s.AskedQuestionIDs) != s.Usage.QuestionsGenerated {
		return fmt.Errorf("%w: asked question counter", ErrInvalidQuestionnaire)
	}
	missingFields, err := brief.NormalizeFieldPaths(s.MissingRequiredFields)
	if err != nil {
		return err
	}
	if len(missingFields) != len(s.MissingRequiredFields) {
		return fmt.Errorf("%w: duplicate missing field", ErrInvalidRequirementsSession)
	}
	if err := s.DraftBrief.ValidateDraft(); err != nil {
		return err
	}
	for _, assumption := range s.Assumptions {
		if err := assumption.Validate(); err != nil {
			return err
		}
	}
	for _, conflict := range s.Conflicts {
		if err := conflict.Validate(); err != nil {
			return err
		}
	}
	if s.Status == RequirementsReadyForConfirmation || s.Status == RequirementsCompleted {
		if err := s.DraftBrief.ValidateComplete(); err != nil {
			return err
		}
		if len(s.MissingRequiredFields) > 0 || hasUnresolvedBriefConflicts(s.Conflicts) {
			return fmt.Errorf("%w: unresolved requirements", ErrInvalidRequirementsSession)
		}
	}
	if s.LatestAnalysisID == nil {
		if len(s.Rounds) > 0 || !allowsMissingRequirementsAnalysis(s.Status) {
			return fmt.Errorf("%w: latest analysis", ErrInvalidRequirementsSession)
		}
	} else if *s.LatestAnalysisID == uuid.Nil {
		return fmt.Errorf("%w: latest analysis identity", ErrInvalidRequirementsSession)
	}
	previouslyAsked := make([]string, 0, len(s.AskedQuestionIDs))
	questionByRound := make(map[uuid.UUID]QuestionnaireRound, len(s.Rounds))
	for index, round := range s.Rounds {
		if round.RequestID != s.RequestID || round.Sequence != index+1 {
			return fmt.Errorf("%w: round history", ErrInvalidQuestionnaire)
		}
		if _, exists := questionByRound[round.ID]; exists {
			return fmt.Errorf("%w: duplicate round identity", ErrInvalidQuestionnaire)
		}
		if round.Status == QuestionnaireRoundDraft ||
			(index < len(s.Rounds)-1 && round.Status == QuestionnaireRoundAwaitingAnswer) {
			return fmt.Errorf("%w: round lifecycle", ErrInvalidQuestionnaire)
		}
		if err := round.Validate(s.Policy, previouslyAsked); err != nil {
			return err
		}
		previouslyAsked = append(previouslyAsked, questionIDs(round.Questions)...)
		questionByRound[round.ID] = round
	}
	if len(s.Rounds) > 0 {
		latestRound := s.Rounds[len(s.Rounds)-1]
		if s.CurrentRound == nil || s.CurrentRound.ID != latestRound.ID ||
			s.CurrentRound.Status != latestRound.Status ||
			s.CurrentRound.SourceAnalysisID != latestRound.SourceAnalysisID {
			return fmt.Errorf("%w: current round history", ErrInvalidQuestionnaire)
		}
	} else if s.CurrentRound != nil {
		return fmt.Errorf("%w: current round without history", ErrInvalidQuestionnaire)
	}
	if len(previouslyAsked) != len(s.AskedQuestionIDs) {
		return fmt.Errorf("%w: round question counter", ErrInvalidQuestionnaire)
	}
	for index, questionID := range previouslyAsked {
		if questionID != s.AskedQuestionIDs[index] {
			return fmt.Errorf("%w: round question order", ErrInvalidQuestionnaire)
		}
	}
	answersByRound := make(map[uuid.UUID][]QuestionnaireAnswer, len(s.Rounds))
	for _, answer := range s.Answers {
		if answer.RoundID == uuid.Nil {
			return fmt.Errorf("%w: answer round id", ErrInvalidQuestionnaireAnswer)
		}
		round, exists := questionByRound[answer.RoundID]
		if !exists {
			return fmt.Errorf("%w: answer round", ErrInvalidQuestionnaireAnswer)
		}
		answersByRound[answer.RoundID] = append(answersByRound[answer.RoundID], answer)
		if !textutil.Contains(questionIDs(round.Questions), answer.QuestionID) {
			return fmt.Errorf("%w: answer question", ErrInvalidQuestionnaireAnswer)
		}
	}
	for _, round := range s.Rounds {
		answers := answersByRound[round.ID]
		switch round.Status {
		case QuestionnaireRoundAnswered:
			if err := round.ValidateAnswers(answers); err != nil {
				return err
			}
		case QuestionnaireRoundAwaitingAnswer, QuestionnaireRoundExpired:
			if len(answers) > 0 {
				return fmt.Errorf("%w: answers for non-answered round", ErrInvalidQuestionnaireAnswer)
			}
		}
	}
	if s.CurrentRound != nil && s.Status == RequirementsAwaitingAnswer &&
		s.CurrentRound.Status != QuestionnaireRoundAwaitingAnswer {
		return fmt.Errorf("%w: current round status", ErrInvalidQuestionnaire)
	}
	if s.Status != RequirementsAwaitingAnswer && s.CurrentRound != nil &&
		s.CurrentRound.Status == QuestionnaireRoundAwaitingAnswer {
		return fmt.Errorf("%w: pending round outside answer state", ErrInvalidQuestionnaire)
	}
	if err := s.validateStopReason(); err != nil {
		return err
	}
	return nil
}

func (s RequirementsSession) validateStopReason() error {
	if s.StopReason != nil {
		if err := s.StopReason.Validate(); err != nil {
			return err
		}
	}
	switch s.Status {
	case RequirementsCollecting, RequirementsAwaitingAnswer:
		if s.StopReason != nil {
			return fmt.Errorf("%w: active session stop reason", ErrInvalidRequirementsSession)
		}
	case RequirementsReadyForConfirmation:
		if s.StopReason == nil || *s.StopReason != RequirementsStopBriefComplete {
			return fmt.Errorf("%w: ready stop reason", ErrInvalidRequirementsSession)
		}
	case RequirementsOutOfScope:
		if s.StopReason == nil || *s.StopReason != RequirementsStopOutOfScope {
			return fmt.Errorf("%w: out-of-scope stop reason", ErrInvalidRequirementsSession)
		}
	case RequirementsCompleted:
		if s.StopReason == nil || *s.StopReason != RequirementsStopUserConfirmed {
			return fmt.Errorf("%w: completion stop reason", ErrInvalidRequirementsSession)
		}
	case RequirementsExhausted, RequirementsCancelled, RequirementsFailed:
		if s.StopReason == nil {
			return fmt.Errorf("%w: terminal stop reason", ErrInvalidRequirementsSession)
		}
	}
	return nil
}

type RequirementsSessionStatus string

const (
	RequirementsCollecting           RequirementsSessionStatus = "collecting"
	RequirementsAwaitingAnswer       RequirementsSessionStatus = "awaiting_answer"
	RequirementsReadyForConfirmation RequirementsSessionStatus = "ready_for_confirmation"
	RequirementsOutOfScope           RequirementsSessionStatus = "out_of_scope"
	RequirementsExhausted            RequirementsSessionStatus = "exhausted"
	RequirementsCompleted            RequirementsSessionStatus = "completed"
	RequirementsCancelled            RequirementsSessionStatus = "cancelled"
	RequirementsFailed               RequirementsSessionStatus = "failed"
)

type RequirementsStopReason string

const (
	RequirementsStopBriefComplete       RequirementsStopReason = "brief_complete"
	RequirementsStopUserConfirmed       RequirementsStopReason = "user_confirmed"
	RequirementsStopOutOfScope          RequirementsStopReason = "out_of_scope"
	RequirementsStopMaxFormsReached     RequirementsStopReason = "max_forms_reached"
	RequirementsStopMaxQuestionsReached RequirementsStopReason = "max_questions_reached"
	RequirementsStopMaxAgentTurns       RequirementsStopReason = "max_agent_turns_reached"
	RequirementsStopTimeout             RequirementsStopReason = "timeout"
	RequirementsStopConflict            RequirementsStopReason = "unresolved_conflict"
	RequirementsStopCancelled           RequirementsStopReason = "user_cancelled"
)

func (r RequirementsStopReason) Validate() error {
	switch r {
	case RequirementsStopBriefComplete, RequirementsStopUserConfirmed,
		RequirementsStopOutOfScope, RequirementsStopMaxFormsReached,
		RequirementsStopMaxQuestionsReached, RequirementsStopMaxAgentTurns,
		RequirementsStopTimeout, RequirementsStopConflict, RequirementsStopCancelled:
		return nil
	default:
		return fmt.Errorf("%w: stop reason", ErrInvalidRequirementsSession)
	}
}

func allowsMissingRequirementsAnalysis(status RequirementsSessionStatus) bool {
	switch status {
	case RequirementsCollecting, RequirementsExhausted, RequirementsCancelled, RequirementsFailed:
		return true
	default:
		return false
	}
}

func isRequirementsSessionTerminal(status RequirementsSessionStatus) bool {
	switch status {
	case RequirementsOutOfScope, RequirementsExhausted, RequirementsCompleted,
		RequirementsCancelled, RequirementsFailed:
		return true
	default:
		return false
	}
}
