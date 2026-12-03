package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ApplyAnalysis atomically applies the deterministic brief projection produced
// from one immutable analysis turn.
func (s *RequirementsSession) ApplyAnalysis(analysis GenerationAnalysis, update RequirementsUpdate, now time.Time) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if s.Status != RequirementsCollecting {
		return ErrRequirementsSessionNotReady
	}
	if analysis.RequestID != s.RequestID {
		return fmt.Errorf("%w: analysis request id", ErrInvalidGenerationAnalysis)
	}
	if analysis.BasedOnRequirementsVersion != s.Version {
		return ErrStaleRequirementsVersion
	}
	if err := analysis.Validate(); err != nil {
		return err
	}
	if err := update.Validate(analysis.Decision); err != nil {
		return err
	}
	if err := s.CanAnalyzeAt(now); err != nil {
		return err
	}
	if analysis.Decision == AnalysisDecisionAskQuestions {
		missing := make(map[BriefFieldPath]struct{}, len(update.MissingRequiredFields))
		for _, field := range update.MissingRequiredFields {
			missing[field] = struct{}{}
		}
		for _, field := range analysis.FieldsToClarify {
			if _, exists := missing[field]; !exists {
				return fmt.Errorf("%w: clarification field %s is not missing", ErrInvalidGenerationAnalysis, field)
			}
		}
	}

	candidate := s.Clone()
	draft := update.DraftBrief.Clone()
	draft.Version = candidate.DraftBrief.Version + 1
	if draft.Version <= 0 {
		draft.Version = 1
	}
	candidate.DraftBrief = draft
	candidate.MissingRequiredFields = append([]BriefFieldPath(nil), update.MissingRequiredFields...)
	candidate.Assumptions = append([]BriefAssumption(nil), update.Assumptions...)
	candidate.Conflicts = cloneBriefConflicts(update.Conflicts)
	candidate.LatestAnalysisID = cloneUUIDPointer(&analysis.ID)
	candidate.Usage.AgentTurns++
	candidate.Version++
	candidate.Usage.LastActivityAt = now
	candidate.UpdatedAt = now
	candidate.StopReason = nil

	switch analysis.Decision {
	case AnalysisDecisionAskQuestions:
		candidate.Status = RequirementsCollecting
	case AnalysisDecisionReadyForConfirmation:
		candidate.Status = RequirementsReadyForConfirmation
		candidate.StopReason = requirementsStopReasonPointer(RequirementsStopBriefComplete)
	case AnalysisDecisionOutOfScope:
		candidate.Status = RequirementsOutOfScope
		candidate.MissingRequiredFields = nil
		candidate.StopReason = requirementsStopReasonPointer(RequirementsStopOutOfScope)
		candidate.Usage.CompletedAt = cloneTimePointer(&now)
	}
	if err := candidate.Validate(); err != nil {
		return err
	}
	*s = candidate
	return nil
}

// RegisterRound associates a questionnaire with the analysis that requested it.
func (s *RequirementsSession) RegisterRound(round QuestionnaireRound, now time.Time) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if err := s.CanGenerateRoundAt(now); err != nil {
		return err
	}
	if s.LatestAnalysisID == nil || round.SourceAnalysisID != *s.LatestAnalysisID {
		return fmt.Errorf("%w: questionnaire source analysis", ErrInvalidQuestionnaire)
	}
	if round.Sequence != s.Usage.FormsGenerated+1 {
		return fmt.Errorf("%w: round sequence", ErrInvalidQuestionnaire)
	}
	round.Status = QuestionnaireRoundAwaitingAnswer
	if err := round.Validate(s.Policy, s.AskedQuestionIDs); err != nil {
		return err
	}
	budget := s.RemainingQuestionnaireBudget()
	required, optional := 0, 0
	for _, question := range round.Questions {
		if err := question.ValidateGeneratedInteraction(); err != nil {
			return err
		}
		if question.Required {
			required++
		} else {
			optional++
		}
	}
	if budget != nil && (required > budget.RequiredQuestions || optional > budget.OptionalQuestions) {
		return fmt.Errorf("%w: proposed round exceeds remaining required or optional question budget", ErrInvalidQuestionnaire)
	}

	candidate := s.Clone()
	storedRound := round.Clone()
	candidate.CurrentRound = new(storedRound)
	candidate.Rounds = append(candidate.Rounds, storedRound.Clone())
	candidate.Status = RequirementsAwaitingAnswer
	candidate.Usage.FormsGenerated++
	candidate.Usage.QuestionsGenerated += len(storedRound.Questions)
	for _, question := range storedRound.Questions {
		candidate.AskedQuestionIDs = append(candidate.AskedQuestionIDs, question.ID)
		if question.Required {
			candidate.Usage.RequiredGenerated++
		} else {
			candidate.Usage.OptionalGenerated++
		}
	}
	candidate.Version++
	candidate.Usage.LastActivityAt = now
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*s = candidate
	return nil
}

// SubmitAnswers closes the active round. A later analysis turn is responsible
// for updating the brief and deciding whether another round is useful.
func (s *RequirementsSession) SubmitAnswers(roundID uuid.UUID, answers []QuestionnaireAnswer, now time.Time) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if s.Status != RequirementsAwaitingAnswer || s.CurrentRound == nil {
		return ErrRequirementsSessionNotReady
	}
	if err := s.CheckDeadline(now); err != nil {
		return err
	}
	if s.CurrentRound.ID != roundID || s.CurrentRound.Status != QuestionnaireRoundAwaitingAnswer {
		return ErrRequirementsSessionNotReady
	}
	if err := s.CurrentRound.ValidateAnswers(answers); err != nil {
		return err
	}

	candidate := s.Clone()
	answered := candidate.CurrentRound.Clone()
	answered.Status = QuestionnaireRoundAnswered
	answered.AnsweredAt = cloneTimePointer(&now)
	candidate.CurrentRound = &answered
	candidate.LastAnswerSubmittedAt = cloneTimePointer(&now)
	if len(candidate.Rounds) == 0 || candidate.Rounds[len(candidate.Rounds)-1].ID != roundID {
		return fmt.Errorf("%w: round history", ErrInvalidQuestionnaire)
	}
	candidate.Rounds[len(candidate.Rounds)-1] = answered.Clone()
	for _, answer := range answers {
		stored := cloneQuestionnaireAnswer(answer)
		stored.RoundID = roundID
		stored.QuestionID = normalizeText(answer.QuestionID)
		candidate.Answers = append(candidate.Answers, stored)
	}
	candidate.Usage.QuestionsAnswered += len(answers)
	candidate.Version++
	candidate.Status = RequirementsCollecting
	candidate.Usage.LastActivityAt = now
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*s = candidate
	return nil
}

func (s RequirementsSession) CanAnalyzeAt(now time.Time) error {
	if s.Status != RequirementsCollecting {
		return ErrRequirementsSessionNotReady
	}
	if !s.Policy.UnlimitedCollection && s.Usage.AgentTurns >= s.Policy.MaxAgentTurns {
		return fmt.Errorf("%w: agent turns", ErrQuestionnaireLimitReached)
	}
	return s.CheckDeadline(now)
}

func (s RequirementsSession) CanGenerateRoundAt(now time.Time) error {
	if s.Status != RequirementsCollecting || s.LatestAnalysisID == nil || len(s.MissingRequiredFields) == 0 {
		return ErrRequirementsSessionNotReady
	}
	if !s.Policy.UnlimitedCollection && s.Usage.FormsGenerated >= s.Policy.MaxForms {
		return fmt.Errorf("%w: forms", ErrQuestionnaireLimitReached)
	}
	if budget := s.RemainingQuestionnaireBudget(); budget != nil && budget.QuestionsPerRound == 0 {
		return fmt.Errorf("%w: questions", ErrQuestionnaireLimitReached)
	}
	return s.CheckDeadline(now)
}

func (s *RequirementsSession) Confirm(now time.Time) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if s.Status != RequirementsReadyForConfirmation {
		return ErrRequirementsSessionNotReady
	}
	if err := s.CheckDeadline(now); err != nil {
		return err
	}
	candidate := s.Clone()
	candidate.Status = RequirementsCompleted
	candidate.StopReason = requirementsStopReasonPointer(RequirementsStopUserConfirmed)
	candidate.Version++
	candidate.Usage.CompletedAt = cloneTimePointer(&now)
	candidate.Usage.LastActivityAt = now
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*s = candidate
	return nil
}

func (s *RequirementsSession) Exhaust(cause error, now time.Time) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if cause == nil {
		return fmt.Errorf("%w: missing reason", ErrInvalidQuestionnaire)
	}
	if s.Status != RequirementsCollecting && s.Status != RequirementsAwaitingAnswer && s.Status != RequirementsReadyForConfirmation {
		return ErrRequirementsSessionNotReady
	}
	candidate := s.Clone()
	if candidate.CurrentRound != nil && candidate.CurrentRound.Status == QuestionnaireRoundAwaitingAnswer {
		candidate.CurrentRound.Status = QuestionnaireRoundExpired
		candidate.Rounds[len(candidate.Rounds)-1] = candidate.CurrentRound.Clone()
	}
	candidate.Status = RequirementsExhausted
	candidate.Version++
	switch {
	case errors.Is(cause, ErrQuestionnaireTimeout):
		candidate.StopReason = requirementsStopReasonPointer(RequirementsStopTimeout)
	case errors.Is(cause, ErrQuestionnaireLimitReached) && strings.Contains(cause.Error(), "forms"):
		candidate.StopReason = requirementsStopReasonPointer(RequirementsStopMaxFormsReached)
	case errors.Is(cause, ErrQuestionnaireLimitReached) && strings.Contains(cause.Error(), "agent turns"):
		candidate.StopReason = requirementsStopReasonPointer(RequirementsStopMaxAgentTurns)
	case errors.Is(cause, ErrQuestionnaireLimitReached):
		candidate.StopReason = requirementsStopReasonPointer(RequirementsStopMaxQuestionsReached)
	default:
		candidate.StopReason = requirementsStopReasonPointer(RequirementsStopConflict)
	}
	candidate.Usage.CompletedAt = cloneTimePointer(&now)
	candidate.Usage.LastActivityAt = now
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*s = candidate
	return nil
}

func (s RequirementsSession) Clone() RequirementsSession {
	clone := s
	clone.DraftBrief = s.DraftBrief.Clone()
	clone.Rounds = make([]QuestionnaireRound, 0, len(s.Rounds))
	for _, round := range s.Rounds {
		clone.Rounds = append(clone.Rounds, round.Clone())
	}
	if s.CurrentRound != nil {
		current := s.CurrentRound.Clone()
		clone.CurrentRound = &current
	}
	clone.Answers = make([]QuestionnaireAnswer, 0, len(s.Answers))
	for _, answer := range s.Answers {
		clone.Answers = append(clone.Answers, cloneQuestionnaireAnswer(answer))
	}
	clone.AskedQuestionIDs = append([]string(nil), s.AskedQuestionIDs...)
	clone.MissingRequiredFields = append([]BriefFieldPath(nil), s.MissingRequiredFields...)
	clone.Assumptions = append([]BriefAssumption(nil), s.Assumptions...)
	clone.Conflicts = cloneBriefConflicts(s.Conflicts)
	clone.LatestAnalysisID = cloneUUIDPointer(s.LatestAnalysisID)
	if s.StopReason != nil {
		reason := *s.StopReason
		clone.StopReason = &reason
	}
	clone.LastAnswerSubmittedAt = cloneTimePointer(s.LastAnswerSubmittedAt)
	clone.Usage.CompletedAt = cloneTimePointer(s.Usage.CompletedAt)
	return clone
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

func isRequirementsSessionTerminal(status RequirementsSessionStatus) bool {
	switch status {
	case RequirementsOutOfScope, RequirementsExhausted, RequirementsCompleted,
		RequirementsCancelled, RequirementsFailed:
		return true
	default:
		return false
	}
}

func requirementsStopReasonPointer(reason RequirementsStopReason) *RequirementsStopReason {
	return &reason
}

func cloneUUIDPointer(value *uuid.UUID) *uuid.UUID {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneQuestionnaireAnswer(answer QuestionnaireAnswer) QuestionnaireAnswer {
	clone := answer
	clone.SelectedValues = normalizeStringSlice(answer.SelectedValues)
	clone.Text = cloneStringPointer(answer.Text)
	clone.Number = cloneInt64Pointer(answer.Number)
	clone.DurationMinutes = cloneIntPointer(answer.DurationMinutes)
	clone.Boolean = cloneBoolPointer(answer.Boolean)
	return clone
}

// CheckDeadline applies the same collection deadline to workers and user actions.
func (s RequirementsSession) CheckDeadline(now time.Time) error {
	if !s.Policy.UnlimitedCollection && !s.Usage.StartedAt.IsZero() && now.Sub(s.Usage.StartedAt) >= s.Policy.MaxCollectionTime {
		return ErrQuestionnaireTimeout
	}
	return nil
}
