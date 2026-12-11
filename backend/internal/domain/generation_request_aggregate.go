package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// GenerationRequest is the aggregate root for one durable generation flow.
// The latest analysis is an immutable decision record, RequirementsSession
// owns the mutable learner brief, and ConfirmedBrief is the immutable handoff
// to course architecture generation.
type GenerationRequest struct {
	GenerationAttempt int
	ID                uuid.UUID
	OwnerID           string
	InitialUserPrompt string

	PipelineStatus GenerationPipelineStatus
	CurrentStep    *string
	FailureMessage *string
	StartedAt      *time.Time
	CompletedAt    *time.Time

	LatestAnalysis      *GenerationAnalysis
	RequirementsSession *RequirementsSession
	ConfirmedBrief      *TargetBrief

	CreatedAt time.Time
	UpdatedAt time.Time
}

// NormalizeGenerationPrompt validates a new generation command and canonicalizes its stored prompt.
func NormalizeGenerationPrompt(prompt string) (string, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return "", ErrPromptRequired
	}
	if utf8.RuneCountInString(prompt) > 4000 {
		return "", ErrPromptTooLong
	}
	return normalizeText(prompt), nil
}

func NewGenerationRequest(prompt string, ownerID string) (GenerationRequest, error) {
	return NewGenerationRequestWithPolicyAt(prompt, ownerID, DefaultQuestionnairePolicy(), time.Now())
}

func NewGenerationRequestAt(prompt string, ownerID string, now time.Time) (GenerationRequest, error) {
	return NewGenerationRequestWithPolicyAt(prompt, ownerID, DefaultQuestionnairePolicy(), now)
}

func NewGenerationRequestWithPolicy(prompt string, ownerID string, policy QuestionnairePolicy) (GenerationRequest, error) {
	return NewGenerationRequestWithPolicyAt(prompt, ownerID, policy, time.Now())
}

func NewGenerationRequestWithPolicyAt(
	prompt string,
	ownerID string,
	policy QuestionnairePolicy,
	now time.Time,
) (GenerationRequest, error) {
	requestID, err := uuid.NewRandom()
	if err != nil {
		return GenerationRequest{}, fmt.Errorf("%w: generation request: %v", ErrNewUUIDCreation, err)
	}
	sessionID, err := uuid.NewRandom()
	if err != nil {
		return GenerationRequest{}, fmt.Errorf("%w: requirements session: %v", ErrNewUUIDCreation, err)
	}
	session, err := NewRequirementsSession(sessionID, requestID, policy, now)
	if err != nil {
		return GenerationRequest{}, err
	}

	request := GenerationRequest{
		GenerationAttempt:   1,
		ID:                  requestID,
		OwnerID:             strings.TrimSpace(ownerID),
		InitialUserPrompt:   normalizeText(prompt),
		PipelineStatus:      PipelineStatusQueued,
		RequirementsSession: &session,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := request.Validate(); err != nil {
		return GenerationRequest{}, err
	}
	return request, nil
}

func (r GenerationRequest) Validate() error {
	if err := r.validateIdentity(); err != nil {
		return err
	}
	if err := r.validateLifecycle(); err != nil {
		return err
	}
	if r.RequirementsSession == nil {
		return fmt.Errorf("%w: requirements session", ErrInvalidRequirementsSession)
	}
	if r.RequirementsSession.RequestID != r.ID {
		return fmt.Errorf("%w: requirements request id", ErrInvalidRequirementsSession)
	}
	if err := r.RequirementsSession.Validate(); err != nil {
		return err
	}
	if r.LatestAnalysis != nil {
		if r.LatestAnalysis.RequestID != r.ID {
			return fmt.Errorf("%w: analysis request id", ErrInvalidGenerationAnalysis)
		}
		if err := r.LatestAnalysis.Validate(); err != nil {
			return err
		}
		if r.RequirementsSession.LatestAnalysisID == nil ||
			*r.RequirementsSession.LatestAnalysisID != r.LatestAnalysis.ID {
			return fmt.Errorf("%w: latest analysis mismatch", ErrInvalidRequirementsSession)
		}
	} else if r.RequirementsSession.LatestAnalysisID != nil {
		return fmt.Errorf("%w: missing latest analysis", ErrInvalidGenerationAnalysis)
	}
	if r.ConfirmedBrief != nil {
		if err := r.ConfirmedBrief.ValidateComplete(); err != nil {
			return err
		}
		if r.ConfirmedBrief.ConfirmedAt == nil || !r.ConfirmedBrief.Resolution.ConfirmedByUser {
			return ErrGenerationBriefIncomplete
		}
	}
	return r.validateWorkflowState()
}

func (r GenerationRequest) validateIdentity() error {
	if r.ID == uuid.Nil {
		return fmt.Errorf("%w: generation request id", ErrBlankField)
	}
	if err := validateOwnerID(r.OwnerID); err != nil {
		return fmt.Errorf("%w: generation request owner id", err)
	}
	if err := requireNotBlank("initial user prompt", r.InitialUserPrompt); err != nil {
		return err
	}
	if r.GenerationAttempt <= 0 {
		return fmt.Errorf("%w: generation attempt", ErrGenerationRequestNotReady)
	}
	if err := r.PipelineStatus.Validate(); err != nil {
		return err
	}
	if r.CreatedAt.IsZero() || r.UpdatedAt.IsZero() || r.UpdatedAt.Before(r.CreatedAt) {
		return fmt.Errorf("%w: generation request timestamps", ErrGenerationRequestNotReady)
	}
	return nil
}

func (r GenerationRequest) validateLifecycle() error {
	if r.PipelineStatus == PipelineStatusFailed && r.FailureMessage == nil {
		return fmt.Errorf("%w: failure message", ErrBlankField)
	}
	if r.PipelineStatus.IsTerminal() && r.CompletedAt == nil {
		return fmt.Errorf("%w: completed at", ErrBlankField)
	}
	if !r.PipelineStatus.IsTerminal() && r.CompletedAt != nil {
		return ErrGenerationRequestNotReady
	}
	return nil
}

func (r GenerationRequest) validateWorkflowState() error {
	session := r.RequirementsSession
	if session.Status == RequirementsCompleted && r.ConfirmedBrief == nil {
		return ErrGenerationBriefIncomplete
	}
	if r.ConfirmedBrief != nil && session.Status != RequirementsCompleted {
		return ErrRequirementsSessionNotReady
	}
	if session.Status == RequirementsOutOfScope {
		if r.LatestAnalysis == nil || r.LatestAnalysis.Decision != AnalysisDecisionOutOfScope ||
			r.ConfirmedBrief != nil || r.PipelineStatus != PipelineStatusCompleted {
			return ErrGenerationRequestNotReady
		}
	}
	if session.Status == RequirementsExhausted || session.Status == RequirementsCancelled || session.Status == RequirementsFailed {
		if r.ConfirmedBrief != nil || r.PipelineStatus != PipelineStatusFailed {
			return ErrGenerationRequestNotReady
		}
	}
	if r.LatestAnalysis != nil && r.LatestAnalysis.Decision == AnalysisDecisionOutOfScope &&
		session.Status != RequirementsOutOfScope {
		return ErrGenerationRequestNotReady
	}
	if r.PipelineStatus == PipelineStatusAwaitingClarification {
		if r.LatestAnalysis == nil || r.ConfirmedBrief != nil {
			return ErrGenerationRequestNotReady
		}
		switch session.Status {
		case RequirementsCollecting, RequirementsAwaitingAnswer, RequirementsReadyForConfirmation:
		default:
			return ErrRequirementsSessionNotReady
		}
	}
	return nil
}
