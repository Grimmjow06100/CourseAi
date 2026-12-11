package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	deliveryReceiveTimeout    = 30 * time.Second
	invalidDeliveryVisibility = time.Minute
	maxVisibilityExtension    = 6 * time.Hour
)

type sqsWorkerTransport struct {
	deliveries contract.JobDeliveryStore
	outbox     contract.GenerationOutbox
	broker     contract.JobBroker
}

// NewSQSWorkerPool uses SQS to wake workers and PostgreSQL to own each job.
func NewSQSWorkerPool(
	queue contract.GenerationJobExecutionStore,
	deliveries contract.JobDeliveryStore,
	outbox contract.GenerationOutbox,
	broker contract.JobBroker,
	executor contract.GenerationJobExecutor,
	clock contract.Clock,
	config WorkerConfig,
	logger *slog.Logger,
) (*WorkerPool, error) {
	if deliveries == nil || outbox == nil || broker == nil {
		return nil, errors.New("generation delivery store, outbox, and broker are required")
	}
	pool, err := NewWorkerPool(queue, executor, clock, config, logger)
	if err != nil {
		return nil, err
	}
	pool.sqs = &sqsWorkerTransport{deliveries: deliveries, outbox: outbox, broker: broker}
	return pool, nil
}

func (p *WorkerPool) runSQSWorker(ctx context.Context, workerID string, logger *slog.Logger) {
	for ctx.Err() == nil {
		receiveCtx, cancel := context.WithTimeout(ctx, deliveryReceiveTimeout)
		message, err := p.sqs.broker.Receive(receiveCtx)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			p.telemetry.event(ctx, "sqs_poll", diagnostic.Code(err))
			logger.WarnContext(ctx, "receive generation delivery", "event", "generation_delivery_receive_failed", "error", err, "error_code", diagnostic.Code(err))
		} else {
			p.telemetry.event(ctx, "sqs_poll", "success")
		}
		if message == nil || err != nil {
			if !waitForContext(ctx, p.config.PollInterval) {
				return
			}
			continue
		}
		p.handleSQSMessage(ctx, workerID, logger, *message)
	}
}

func (p *WorkerPool) handleSQSMessage(ctx context.Context, workerID string, logger *slog.Logger, message contract.JobMessage) {
	ctx, span := p.telemetry.tracer.Start(ctx, "process generation delivery",
		trace.WithSpanKind(trace.SpanKindConsumer), observability.OriginLinks(message.TraceParent),
		trace.WithAttributes(attribute.String("messaging.system.name", "aws.sqs"),
			attribute.String("messaging.operation.name", "process"), attribute.String("messaging.operation.type", "process")))
	outcome := "invalid"
	defer func() {
		span.SetAttributes(attribute.String("courseai.delivery.outcome", outcome))
		p.telemetry.event(ctx, "sqs_delivery", outcome)
		span.End()
	}()
	if message.ReceiveCount > 1 {
		span.SetAttributes(attribute.Int("courseai.sqs.receive_count", message.ReceiveCount))
		p.telemetry.event(ctx, "sqs_redelivery", "received")
	}
	if message.Invalid {
		logger.WarnContext(ctx, "invalid generation delivery", "event", "generation_delivery_invalid")
		p.deferDelivery(ctx, logger, message.Receipt, invalidDeliveryVisibility)
		return
	}

	logger = logger.With("job_id", message.Delivery.JobID, "dispatch_seq", message.Delivery.DispatchSeq)
	span.SetAttributes(attribute.String("courseai.job.id", message.Delivery.JobID.String()),
		attribute.Int64("courseai.dispatch_seq", message.Delivery.DispatchSeq))
	claimCtx, cancel := context.WithTimeout(ctx, p.config.CleanupTimeout)
	claim, err := p.sqs.deliveries.ClaimDelivery(claimCtx, message.Delivery, workerID, p.config.LeaseDuration)
	cancel()
	if err != nil {
		outcome = "claim_failed"
		observability.MarkError(span, diagnostic.Code(err))
		logger.WarnContext(ctx, "claim generation delivery", "event", "generation_delivery_claim_failed", "error", err)
		return
	}

	switch claim.Disposition {
	case contract.DeliveryAcquired:
		outcome = "acquired"
		span.SetAttributes(attribute.String("courseai.generation_request_id", claim.Job.RequestID.String()))
		visibilityCtx, stopVisibility := context.WithCancel(ctx)
		visibilityDone := make(chan struct{})
		go func() {
			defer close(visibilityDone)
			p.renewDeliveryVisibility(visibilityCtx, logger, message.Receipt)
		}()
		disposed := p.executeClaimedJob(ctx, contract.ClaimedJob{GenerationJob: claim.Job, TraceParent: claim.TraceParent})
		stopVisibility()
		<-visibilityDone
		if disposed {
			p.acknowledgeDelivery(ctx, logger, message.Receipt)
		}
	case contract.DeliveryObsolete:
		outcome = "obsolete"
		p.acknowledgeDelivery(ctx, logger, message.Receipt)
	case contract.DeliveryDeferred:
		outcome = "deferred"
		delay := min(max(p.config.LeaseDuration, 30*time.Second), maxVisibilityExtension)
		p.deferDelivery(ctx, logger, message.Receipt, delay)
	case contract.DeliveryInvalid:
		logger.WarnContext(ctx, "future generation delivery", "event", "generation_delivery_invalid")
		p.deferDelivery(ctx, logger, message.Receipt, invalidDeliveryVisibility)
	default:
		logger.ErrorContext(ctx, "unknown generation delivery disposition", "event", "generation_delivery_disposition_invalid")
	}
}

func (p *WorkerPool) renewDeliveryVisibility(ctx context.Context, logger *slog.Logger, receipt string) {
	visibility := min(p.config.LeaseDuration, maxVisibilityExtension)
	interval := min(p.config.HeartbeatInterval, visibility/3)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.deferDelivery(ctx, logger, receipt, visibility)
		}
	}
}

func (p *WorkerPool) deferDelivery(ctx context.Context, logger *slog.Logger, receipt string, delay time.Duration) {
	deferCtx, cancel := context.WithTimeout(ctx, p.config.CleanupTimeout)
	defer cancel()
	if err := p.sqs.broker.Defer(deferCtx, receipt, delay); err != nil && ctx.Err() == nil {
		p.telemetry.event(ctx, "sqs_visibility", diagnostic.Code(err))
		logger.WarnContext(ctx, "change generation delivery visibility", "event", "generation_delivery_visibility_failed", "error", err, "error_code", diagnostic.Code(err))
	}
}

func (p *WorkerPool) acknowledgeDelivery(ctx context.Context, logger *slog.Logger, receipt string) {
	ackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), p.config.CleanupTimeout)
	defer cancel()
	if err := p.sqs.broker.Acknowledge(ackCtx, receipt); err != nil {
		p.telemetry.event(ackCtx, "sqs_ack", diagnostic.Code(err))
		logger.WarnContext(ackCtx, "acknowledge generation delivery", "event", "generation_delivery_ack_failed", "error", err, "error_code", diagnostic.Code(err))
	} else {
		p.telemetry.event(ackCtx, "sqs_ack", "success")
	}
}
