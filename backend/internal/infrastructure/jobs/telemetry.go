package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type workerTelemetry struct {
	tracer    trace.Tracer
	attempts  metric.Int64Counter
	duration  metric.Float64Histogram
	wait      metric.Float64Histogram
	active    metric.Int64UpDownCounter
	events    metric.Int64Counter
	lastOK    metric.Int64Gauge
	depth     metric.Int64Gauge
	oldestDue metric.Float64Gauge
}

func newWorkerTelemetry() workerTelemetry {
	meter := otel.Meter("courseai.jobs")
	attempts, attemptErr := meter.Int64Counter("courseai.job.attempts", metric.WithUnit("{attempt}"))
	active, activeErr := meter.Int64UpDownCounter("courseai.job.active", metric.WithUnit("{job}"))
	events, eventsErr := meter.Int64Counter("courseai.worker.events", metric.WithUnit("{event}"))
	lastOK, lastOKErr := meter.Int64Gauge("courseai.worker.last_success", metric.WithUnit("s"))
	depth, depthErr := meter.Int64Gauge("courseai.queue.depth", metric.WithUnit("{item}"))
	oldestDue, oldestErr := meter.Float64Gauge("courseai.queue.oldest_due", metric.WithUnit("s"))
	if err := errors.Join(attemptErr, activeErr, eventsErr, lastOKErr, depthErr, oldestErr); err != nil {
		otel.Handle(err)
	}
	return workerTelemetry{
		tracer:   otel.Tracer("courseai.jobs"),
		attempts: attempts, active: active, events: events, lastOK: lastOK, depth: depth, oldestDue: oldestDue,
		duration: observability.DurationHistogram(meter, "courseai.job.execution.duration"),
		wait:     observability.DurationHistogram(meter, "courseai.job.queue.duration"),
	}
}

func (t workerTelemetry) event(ctx context.Context, operation, outcome string) {
	op := attribute.String("operation", operation)
	t.events.Add(ctx, 1, metric.WithAttributes(op, attribute.String("outcome", outcome)))
	if outcome == "success" {
		t.lastOK.Record(ctx, time.Now().Unix(), metric.WithAttributes(op))
	}
}

func (t workerTelemetry) recordQueue(ctx context.Context, metrics contract.GenerationQueueMetrics) {
	t.recordDepth(ctx, "postgres", "due", metrics.Due)
	t.recordDepth(ctx, "postgres", "running", metrics.Running)
	t.recordDepth(ctx, "postgres", "expired_lease", metrics.ExpiredLeases)
	t.recordDepth(ctx, "postgres", "unreconciled_failure", metrics.UnreconciledFailures)
	t.oldestDue.Record(ctx, metrics.OldestDueSeconds, metric.WithAttributes(attribute.String("queue", "postgres")))
}

func (t workerTelemetry) recordDepth(ctx context.Context, queue, state string, count int64) {
	t.depth.Record(ctx, count, metric.WithAttributes(attribute.String("queue", queue), attribute.String("state", state)))
}
