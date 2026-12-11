package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/google/uuid"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestTelemetryLinksDeliveryAndAttemptAcrossWorkerRecreation(t *testing.T) {
	const traceParent = "00-939e453687e14806a17b1b2d8d27b889-07feda98fb11c611-01"
	origin := observability.ParseTraceParent(traceParent)
	recorded := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorded))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })

	job := testJob(t, time.Now())
	queue := &telemetryQueue{fakeJobQueue: newFakeJobQueue(job)}
	delivery := contract.JobDelivery{JobID: job.ID, DispatchSeq: 2}
	store := &publicationStoreFake{available: []contract.OutboxPublication{{
		Delivery: delivery, Token: uuid.New(), Attempt: 1, RequestID: job.RequestID, TraceParent: traceParent,
	}}}
	message := contract.JobMessage{Delivery: delivery, Receipt: "synthetic-receipt", ReceiveCount: 2}
	var acknowledged trace.SpanContext
	broker := &deliveryBrokerFake{
		publish: func(ctx context.Context, _ contract.JobDelivery) error {
			message.TraceParent = observability.TraceParent(ctx)
			return nil
		},
		acknowledge: func(ctx context.Context, _ string) error {
			acknowledged = trace.SpanContextFromContext(ctx)
			return nil
		},
	}
	claimDelivery := jobDeliveryStoreFunc(func(ctx context.Context, delivery contract.JobDelivery, worker string, lease time.Duration) (contract.DeliveryClaim, error) {
		claim, err := claimFromQueue(queue)(ctx, delivery, worker, lease)
		claim.TraceParent = traceParent
		return claim, err
	})
	first := mustTestSQSPool(t, queue, claimDelivery, store, broker, nil, testWorkerConfig())
	first.telemetry.tracer = provider.Tracer("test.worker")
	if !first.publishNext(t.Context()) {
		t.Fatal("expected a successful outbox publication")
	}

	var executed trace.SpanContext
	restarted := mustTestSQSPool(t, queue, claimDelivery, store, broker, func(ctx context.Context, _ domain.GenerationJob) error {
		executed = trace.SpanContextFromContext(ctx)
		return nil
	}, testWorkerConfig())
	restarted.telemetry.tracer = provider.Tracer("test.worker")
	restarted.handleSQSMessage(t.Context(), "restarted-worker", restarted.workerLogger("restarted-worker"), message)

	spans := map[string]sdktrace.ReadOnlySpan{}
	for _, span := range recorded.Ended() {
		spans[span.Name()] = span
	}
	published := spans["outbox.publish"]
	received := spans["process generation delivery"]
	attempt := spans["generation.job "+string(job.Kind)]
	if published == nil || received == nil || attempt == nil {
		t.Fatal("missing publication, consumption or attempt span")
	}
	if !linksTo(published, origin) || !linksTo(received, published.SpanContext()) || !linksTo(attempt, origin) {
		t.Fatal("the durable trace links were lost")
	}
	if !attempt.Parent().Equal(received.SpanContext()) || !executed.Equal(attempt.SpanContext()) ||
		!queue.completed.Equal(attempt.SpanContext()) || !acknowledged.Equal(received.SpanContext()) {
		t.Fatal("the active span was lost during execution, commit or acknowledgement")
	}
}

type telemetryQueue struct {
	*fakeJobQueue
	completed trace.SpanContext
}

func (q *telemetryQueue) Complete(ctx context.Context, claim domain.JobClaim, at time.Time) error {
	q.completed = trace.SpanContextFromContext(ctx)
	return q.fakeJobQueue.Complete(ctx, claim, at)
}

func linksTo(span sdktrace.ReadOnlySpan, expected trace.SpanContext) bool {
	for _, link := range span.Links() {
		if link.SpanContext.TraceID() == expected.TraceID() && link.SpanContext.SpanID() == expected.SpanID() {
			return true
		}
	}
	return false
}
