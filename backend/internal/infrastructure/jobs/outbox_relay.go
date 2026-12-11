package jobs

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	publicationLease    = 30 * time.Second
	publicationTimeout  = 10 * time.Second
	publicationMaxDelay = time.Minute
	outboxRepairAfter   = 15 * time.Minute
)

func (p *WorkerPool) runOutboxRelay(ctx context.Context) {
	p.repairOutbox(ctx)
	repair := time.NewTicker(p.config.ReaperInterval)
	defer repair.Stop()
	for ctx.Err() == nil {
		select {
		case <-repair.C:
			p.repairOutbox(ctx)
		default:
		}
		if !p.publishNext(ctx) && !waitForContext(ctx, p.config.PollInterval) {
			return
		}
	}
}

func (p *WorkerPool) repairOutbox(ctx context.Context) {
	repairCtx, cancel := context.WithTimeout(ctx, p.config.CleanupTimeout)
	defer cancel()
	repaired, err := p.sqs.outbox.RepairPublications(repairCtx, p.config.ReconciliationBatch, outboxRepairAfter)
	if err != nil {
		if ctx.Err() == nil {
			p.telemetry.event(ctx, "outbox_repair", diagnostic.Code(err))
			p.logger.ErrorContext(ctx, "repair generation outbox", "event", "generation_outbox_repair_failed", "error", err)
		}
		return
	}
	p.telemetry.event(ctx, "outbox_repair", "success")
	if repaired > 0 {
		p.logger.InfoContext(ctx, "generation outbox repaired", "event", "generation_outbox_repaired", "count", repaired)
	}
}

// publishNext reports whether the relay can continue without an idle wait.
func (p *WorkerPool) publishNext(ctx context.Context) bool {
	claimCtx, cancelClaim := context.WithTimeout(ctx, p.config.CleanupTimeout)
	publications, err := p.sqs.outbox.AcquirePublications(claimCtx, 1, publicationLease)
	cancelClaim()
	if err != nil {
		if ctx.Err() == nil {
			p.logger.ErrorContext(ctx, "acquire generation outbox publication", "event", "generation_outbox_acquire_failed", "error", err)
		}
		return false
	}
	if len(publications) == 0 || ctx.Err() != nil {
		return false
	}

	publication := publications[0]
	ctx, span := p.telemetry.tracer.Start(ctx, "outbox.publish",
		observability.OriginLinks(publication.TraceParent),
		trace.WithAttributes(attribute.String("courseai.job.id", publication.Delivery.JobID.String()),
			attribute.String("courseai.generation_request_id", publication.RequestID.String()),
			attribute.Int64("courseai.dispatch_seq", publication.Delivery.DispatchSeq),
			attribute.Int("courseai.publish.attempt", publication.Attempt)))
	defer span.End()
	logger := p.logger.With(
		"job_id", publication.Delivery.JobID,
		"generation_request_id", publication.RequestID.String(),
		"dispatch_seq", publication.Delivery.DispatchSeq,
		"publish_attempt", publication.Attempt,
	)
	sendCtx, cancelSend := context.WithTimeout(ctx, publicationTimeout)
	sendErr := p.sqs.broker.Publish(sendCtx, publication.Delivery)
	cancelSend()
	if ctx.Err() != nil {
		return false
	}

	updateCtx, cancelUpdate := context.WithTimeout(ctx, p.config.CleanupTimeout)
	defer cancelUpdate()
	if sendErr != nil {
		delay := publicationRetryDelay(publication.Attempt)
		code := diagnostic.Code(sendErr)
		observability.MarkError(span, code)
		p.telemetry.event(ctx, "outbox_publish", code)
		logger.WarnContext(ctx, "publish generation delivery", "event", "generation_outbox_publish_failed",
			"retry_after_ms", delay.Milliseconds(), "error", sendErr, "error_code", code)
		err = p.sqs.outbox.ReschedulePublication(updateCtx, publication, delay)
	} else {
		err = p.sqs.outbox.MarkPublicationSent(updateCtx, publication)
		if err == nil {
			p.telemetry.event(ctx, "outbox_publish", "success")
			logger.InfoContext(ctx, "generation delivery published", "event", "generation_outbox_published")
		}
	}
	if err != nil && ctx.Err() == nil && !errors.Is(err, contract.ErrPublicationLeaseLost) {
		observability.MarkError(span, diagnostic.Code(err))
		p.telemetry.event(ctx, "outbox_outcome_persistence", diagnostic.Code(err))
		logger.ErrorContext(ctx, "persist generation outbox publication outcome", "event", "generation_outbox_update_failed", "error", err)
	}
	return sendErr == nil && err == nil
}

func publicationRetryDelay(attempt int) time.Duration {
	delay := time.Second << min(max(attempt, 1)-1, 6)
	return min(publicationMaxDelay, delay+rand.N(delay/4))
}
