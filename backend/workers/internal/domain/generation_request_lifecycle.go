package domain

import (
	"fmt"
	"time"
)

func (r *GenerationRequest) MarkRunning(step string, now time.Time) error {
	if !r.PipelineStatus.CanTransitionTo(PipelineStatusRunning) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, r.PipelineStatus, PipelineStatusRunning)
	}
	step = normalizeText(step)
	if step == "" {
		return fmt.Errorf("%w: current step", ErrBlankField)
	}

	r.PipelineStatus = PipelineStatusRunning
	r.CurrentStep = &step
	if r.StartedAt == nil {
		r.StartedAt = cloneTimePointer(&now)
	}
	r.CompletedAt = nil
	r.UpdatedAt = now
	return nil
}

// UpdateStep records the current generation phase without pretending that a
// variable-length AI workflow has a meaningful linear percentage.
func (r *GenerationRequest) UpdateStep(step string, now time.Time) error {
	if r.PipelineStatus != PipelineStatusRunning {
		return ErrGenerationRequestNotReady
	}
	step = normalizeText(step)
	if step == "" {
		return fmt.Errorf("%w: current step", ErrBlankField)
	}

	r.CurrentStep = &step
	r.UpdatedAt = now
	return nil
}

func (r *GenerationRequest) MarkCompleted(now time.Time) error {
	if r.ConfirmedBrief == nil {
		return ErrGenerationBriefIncomplete
	}
	if !r.PipelineStatus.CanTransitionTo(PipelineStatusCompleted) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, r.PipelineStatus, PipelineStatusCompleted)
	}
	r.PipelineStatus = PipelineStatusCompleted
	r.FailureMessage = nil
	r.CurrentStep = normalizedStringPointer("generation_completed")
	r.CompletedAt = cloneTimePointer(&now)
	r.UpdatedAt = now
	return nil
}

// ReconcileCompletedCourse repairs a request only after the repository has
// verified all persisted course content. Historical courses may predate the
// confirmed brief; this repair never authorizes or starts generation.
func (r *GenerationRequest) ReconcileCompletedCourse(complete bool, now time.Time) error {
	if !complete || r.PipelineStatus == PipelineStatusAwaitingClarification {
		return ErrGenerationRequestNotReady
	}
	candidate := *r
	candidate.PipelineStatus = PipelineStatusCompleted
	candidate.FailureMessage = nil
	candidate.CurrentStep = normalizedStringPointer("generation_completed")
	candidate.CompletedAt = cloneTimePointer(&now)
	candidate.UpdatedAt = now
	if err := candidate.Validate(); err != nil {
		return err
	}
	*r = candidate
	return nil
}

func (r *GenerationRequest) RestartFromFailure(step string, now time.Time) error {
	if r.PipelineStatus != PipelineStatusFailed && r.PipelineStatus != PipelineStatusPartial {
		return ErrGenerationRequestNotReady
	}
	step = normalizeText(step)
	if step == "" {
		return fmt.Errorf("%w: current step", ErrBlankField)
	}

	r.PipelineStatus = PipelineStatusRunning
	r.GenerationAttempt++
	r.CurrentStep = &step
	r.FailureMessage = nil
	r.CompletedAt = nil
	if r.StartedAt == nil {
		r.StartedAt = cloneTimePointer(&now)
	}
	r.UpdatedAt = now
	return nil
}

func (r *GenerationRequest) MarkFailed(message string, now time.Time) error {
	message = normalizeText(message)
	if message == "" {
		return fmt.Errorf("%w: failure message", ErrBlankField)
	}
	if !r.PipelineStatus.CanTransitionTo(PipelineStatusFailed) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, r.PipelineStatus, PipelineStatusFailed)
	}
	r.PipelineStatus = PipelineStatusFailed
	r.FailureMessage = &message
	r.CompletedAt = cloneTimePointer(&now)
	r.UpdatedAt = now
	return nil
}

func normalizedStringPointer(value string) *string {
	normalized := normalizeText(value)
	return &normalized
}
