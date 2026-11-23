package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ApplyRequirementsAnalysis records one analysis turn and applies its brief
// projection and optional questionnaire as one aggregate transition.
func (r *GenerationRequest) ApplyRequirementsAnalysis(
	analysis GenerationAnalysis,
	update RequirementsUpdate,
	questionnaire *QuestionnaireDraft,
	now time.Time,
) error {
	if r.RequirementsSession == nil ||
		(r.PipelineStatus != PipelineStatusRunning && r.PipelineStatus != PipelineStatusAwaitingClarification) ||
		r.ConfirmedBrief != nil {
		return ErrGenerationRequestNotReady
	}
	expectedAnalysisVersion := 1
	if r.LatestAnalysis != nil {
		expectedAnalysisVersion = r.LatestAnalysis.Version + 1
	}
	if analysis.Version != expectedAnalysisVersion {
		return fmt.Errorf("%w: expected analysis version %d", ErrInvalidGenerationAnalysis, expectedAnalysisVersion)
	}
	if (analysis.Decision == AnalysisDecisionAskQuestions) != (questionnaire != nil) {
		return fmt.Errorf("%w: questionnaire does not match analysis decision", ErrInvalidGenerationAnalysis)
	}

	session := r.RequirementsSession.Clone()
	if err := session.ApplyAnalysis(analysis, update, now); err != nil {
		return err
	}
	if questionnaire != nil {
		if err := questionnaire.Validate(session.Policy, session.AskedQuestionIDs); err != nil {
			return err
		}
		for _, question := range questionnaire.Questions {
			for _, field := range question.TargetFields {
				if !analysis.AllowsQuestionFor(field) {
					return fmt.Errorf("%w: question %s targets undeclared field %s", ErrInvalidQuestionnaire, question.ID, field)
				}
			}
		}
		roundID, err := uuid.NewRandom()
		if err != nil {
			return fmt.Errorf("%w: questionnaire round: %v", ErrNewUUIDCreation, err)
		}
		questionnaireClone := questionnaire.Clone()
		round := QuestionnaireRound{
			ID:               roundID,
			RequestID:        r.ID,
			SourceAnalysisID: analysis.ID,
			Sequence:         session.Usage.FormsGenerated + 1,
			Version:          questionnaireClone.Version,
			Questions:        questionnaireClone.Questions,
			RawOutput:        questionnaireClone.RawOutput,
			PromptVersion:    normalizeText(questionnaireClone.PromptVersion),
			CreatedAt:        now,
		}
		if err := session.RegisterRound(round, now); err != nil {
			return err
		}
	}

	candidate := *r
	latestAnalysis := analysis.Clone()
	candidate.LatestAnalysis = &latestAnalysis
	candidate.RequirementsSession = &session
	candidate.FailureMessage = nil
	candidate.UpdatedAt = now
	switch analysis.Decision {
	case AnalysisDecisionAskQuestions:
		candidate.PipelineStatus = PipelineStatusAwaitingClarification
		candidate.CurrentStep = normalizedStringPointer("awaiting_clarification")
		candidate.CompletedAt = nil
	case AnalysisDecisionReadyForConfirmation:
		candidate.PipelineStatus = PipelineStatusAwaitingClarification
		candidate.CurrentStep = normalizedStringPointer("awaiting_brief_confirmation")
		candidate.CompletedAt = nil
	case AnalysisDecisionOutOfScope:
		if !r.PipelineStatus.CanTransitionTo(PipelineStatusCompleted) {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, r.PipelineStatus, PipelineStatusCompleted)
		}
		candidate.PipelineStatus = PipelineStatusCompleted
		candidate.CurrentStep = normalizedStringPointer("analysis_out_of_scope")
		candidate.CompletedAt = cloneTimePointer(&now)
	}
	if err := candidate.Validate(); err != nil {
		return err
	}
	*r = candidate
	return nil
}

// SubmitRequirementsAnswers closes the active questionnaire round. The request
// remains paused until a new analysis updates the draft and chooses the next step.
func (r *GenerationRequest) SubmitRequirementsAnswers(
	roundID uuid.UUID,
	answers []QuestionnaireAnswer,
	now time.Time,
) error {
	if r.RequirementsSession == nil || r.PipelineStatus != PipelineStatusAwaitingClarification {
		return ErrRequirementsSessionNotReady
	}
	session := r.RequirementsSession.Clone()
	if err := session.SubmitAnswers(roundID, answers, now); err != nil {
		return err
	}
	candidate := *r
	candidate.RequirementsSession = &session
	candidate.PipelineStatus = PipelineStatusQueued
	candidate.CurrentStep = normalizedStringPointer("clarifications_submitted")
	candidate.CompletedAt = nil
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*r = candidate
	return nil
}

// ConfirmRequirements confirms exactly the current session draft. The expected
// version prevents a stale client from confirming an older projection.
func (r *GenerationRequest) ConfirmRequirements(expectedSessionVersion int, now time.Time) error {
	if r.RequirementsSession == nil || r.PipelineStatus != PipelineStatusAwaitingClarification ||
		r.RequirementsSession.Status != RequirementsReadyForConfirmation {
		return ErrRequirementsSessionNotReady
	}
	if expectedSessionVersion != r.RequirementsSession.Version {
		return ErrStaleRequirementsVersion
	}
	session := r.RequirementsSession.Clone()
	if err := session.Confirm(now); err != nil {
		return err
	}
	brief := session.DraftBrief.Clone()
	brief.Resolution.Assumptions = append([]BriefAssumption(nil), session.Assumptions...)
	brief.Resolution.Conflicts = cloneBriefConflicts(session.Conflicts)
	brief.Resolution.ConfirmedByUser = true
	brief.ConfirmedAt = cloneTimePointer(&now)
	if err := brief.ValidateComplete(); err != nil {
		return err
	}

	candidate := *r
	candidate.RequirementsSession = &session
	candidate.ConfirmedBrief = &brief
	candidate.PipelineStatus = PipelineStatusQueued
	candidate.CurrentStep = normalizedStringPointer("brief_confirmed")
	candidate.FailureMessage = nil
	candidate.CompletedAt = nil
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*r = candidate
	return nil
}

// ExhaustRequirements stops requirements collection when its bounded policy
// no longer permits another analysis or questionnaire round.
func (r *GenerationRequest) ExhaustRequirements(cause error, now time.Time) error {
	if cause == nil || r.RequirementsSession == nil || r.ConfirmedBrief != nil {
		return ErrRequirementsSessionNotReady
	}
	if !r.PipelineStatus.CanTransitionTo(PipelineStatusFailed) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, r.PipelineStatus, PipelineStatusFailed)
	}
	session := r.RequirementsSession.Clone()
	if err := session.Exhaust(cause, now); err != nil {
		return err
	}
	failureMessage := normalizeText(cause.Error())
	candidate := *r
	candidate.RequirementsSession = &session
	candidate.PipelineStatus = PipelineStatusFailed
	candidate.CurrentStep = normalizedStringPointer("requirements_exhausted")
	candidate.FailureMessage = &failureMessage
	candidate.CompletedAt = cloneTimePointer(&now)
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*r = candidate
	return nil
}
