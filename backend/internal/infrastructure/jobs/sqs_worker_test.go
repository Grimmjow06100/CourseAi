package jobs

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

func TestSQSPoolRelaysAndConsumesInsteadOfPollingPostgres(t *testing.T) {
	now := time.Now()
	job := testJob(t, now)
	queue := &legacyPollingCheck{fakeJobQueue: newFakeJobQueue(job)}
	delivery := contract.JobDelivery{JobID: job.ID, DispatchSeq: 1}
	store := &publicationStoreFake{available: []contract.OutboxPublication{{Delivery: delivery, Token: uuid.New(), Attempt: 1}}}
	published := make(chan contract.JobDelivery, 1)
	acked := make(chan string, 1)
	broker := &deliveryBrokerFake{
		publish: func(ctx context.Context, delivery contract.JobDelivery) error {
			select {
			case published <- delivery:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
		receive: func(ctx context.Context) (*contract.JobMessage, error) {
			select {
			case delivery := <-published:
				return &contract.JobMessage{Delivery: delivery, Receipt: "receipt"}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
		acknowledge: func(_ context.Context, receipt string) error {
			acked <- receipt
			return nil
		},
	}
	deliveries := jobDeliveryStoreFunc(func(ctx context.Context, got contract.JobDelivery, worker string, lease time.Duration) (contract.DeliveryClaim, error) {
		if got != delivery {
			t.Errorf("claimed delivery = %v, want %v", got, delivery)
		}
		return claimFromQueue(queue.fakeJobQueue).ClaimDelivery(ctx, got, worker, lease)
	})
	pool := mustTestSQSPool(t, queue, deliveries, store, broker, func(context.Context, domain.GenerationJob) error {
		return nil
	}, testWorkerConfig())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- pool.Run(ctx) }()
	select {
	case receipt := <-acked:
		if receipt != "receipt" {
			t.Errorf("acked receipt = %q", receipt)
		}
	case <-ctx.Done():
		t.Error("pool did not deliver the outbox publication")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if queue.polled.Load() {
		t.Error("SQS mode polled PostgreSQL for arbitrary jobs")
	}
}

func TestSQSWorkerAcknowledgesOnlyAfterPersistingOutcome(t *testing.T) {
	tests := []struct {
		name        string
		execution   error
		writeErr    error
		completions int
		retries     int
		failures    int
	}{
		{name: "completed", completions: 1},
		{name: "retry persisted", execution: context.DeadlineExceeded, retries: 1},
		{name: "failure persisted", execution: domain.ErrBlankField, failures: 1},
		{name: "completion write failed", writeErr: errors.New("database down")},
		{name: "retry write failed", execution: context.DeadlineExceeded, writeErr: errors.New("database down")},
		{name: "failure write failed", execution: domain.ErrBlankField, writeErr: errors.New("database down")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			queue := &outcomeQueue{fakeJobQueue: newFakeJobQueue(testJob(t, now)), writeErr: tt.writeErr}
			acknowledgements := 0
			broker := &deliveryBrokerFake{acknowledge: func(_ context.Context, receipt string) error {
				acknowledgements++
				if receipt != "receipt" {
					t.Errorf("acknowledged receipt %q", receipt)
				}
				_, completions, retries, failures, _ := queue.snapshot()
				if completions != tt.completions || retries != tt.retries || failures != tt.failures {
					t.Errorf("durable completions=%d retries=%d failures=%d at acknowledgment", completions, retries, failures)
				}
				return nil
			}}
			pool := mustTestSQSPool(t, queue, claimFromQueue(queue), &publicationStoreFake{}, broker, func(context.Context, domain.GenerationJob) error {
				return tt.execution
			}, testWorkerConfig())
			pool.handleSQSMessage(context.Background(), "worker", pool.logger, testDelivery("receipt"))

			want := 1
			if tt.writeErr != nil {
				want = 0
			}
			if acknowledgements != want {
				t.Fatalf("acknowledgements = %d, want %d", acknowledgements, want)
			}
		})
	}
}

func TestSQSWorkerAcknowledgesObsoleteDuplicateWithoutReexecuting(t *testing.T) {
	queue := newFakeJobQueue(testJob(t, time.Now()))
	var receipts []string
	broker := &deliveryBrokerFake{acknowledge: func(_ context.Context, receipt string) error {
		receipts = append(receipts, receipt)
		return nil
	}}
	executions := 0
	deliveries := jobDeliveryStoreFunc(func(ctx context.Context, delivery contract.JobDelivery, worker string, lease time.Duration) (contract.DeliveryClaim, error) {
		if executions > 0 {
			return contract.DeliveryClaim{Disposition: contract.DeliveryObsolete}, nil
		}
		return claimFromQueue(queue).ClaimDelivery(ctx, delivery, worker, lease)
	})
	pool := mustTestSQSPool(t, queue, deliveries, &publicationStoreFake{}, broker, func(context.Context, domain.GenerationJob) error {
		executions++
		return nil
	}, testWorkerConfig())
	message := testDelivery("first")
	pool.handleSQSMessage(context.Background(), "worker", pool.logger, message)
	message.Receipt = "redelivery"
	pool.handleSQSMessage(context.Background(), "worker", pool.logger, message)

	if executions != 1 || len(receipts) != 2 || receipts[1] != "redelivery" {
		t.Fatalf("executions = %d, acknowledged receipts = %v", executions, receipts)
	}
}

func TestSQSWorkerLeavesUncertainAndInvalidDeliveriesUnacknowledged(t *testing.T) {
	tests := []struct {
		name        string
		malformed   bool
		disposition contract.DeliveryDisposition
		claimErr    error
		deferred    bool
	}{
		{name: "malformed body", malformed: true, deferred: true},
		{name: "future sequence", disposition: contract.DeliveryInvalid, deferred: true},
		{name: "already leased", disposition: contract.DeliveryDeferred, deferred: true},
		{name: "claim state unknown", claimErr: errors.New("commit uncertain")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, deferred := 0, 0
			broker := &deliveryBrokerFake{
				acknowledge: func(context.Context, string) error {
					t.Error("acknowledged an invalid or uncertain delivery")
					return nil
				},
				deferDelivery: func(_ context.Context, receipt string, delay time.Duration) error {
					deferred++
					if receipt != "receipt" || delay <= 0 {
						t.Errorf("unexpected deferral %q for %s", receipt, delay)
					}
					return nil
				},
			}
			deliveries := jobDeliveryStoreFunc(func(context.Context, contract.JobDelivery, string, time.Duration) (contract.DeliveryClaim, error) {
				claims++
				return contract.DeliveryClaim{Disposition: tt.disposition}, tt.claimErr
			})
			pool := mustTestSQSPool(t, newFakeJobQueue(), deliveries, &publicationStoreFake{}, broker, func(context.Context, domain.GenerationJob) error {
				t.Error("executed an unclaimed delivery")
				return nil
			}, testWorkerConfig())
			message := testDelivery("receipt")
			message.Invalid = tt.malformed
			pool.handleSQSMessage(context.Background(), "worker", pool.logger, message)
			if (claims == 0) != tt.malformed || (deferred == 1) != tt.deferred {
				t.Fatalf("claims = %d, deferrals = %d", claims, deferred)
			}
		})
	}
}

func TestSQSVisibilityFailureKeepsThePostgresClaim(t *testing.T) {
	queue := newFakeJobQueue(testJob(t, time.Now()))
	heartbeat := make(chan struct{}, 1)
	acknowledged := false
	cfg := testWorkerConfig()
	cfg.JobTimeout = 2 * time.Second
	broker := &deliveryBrokerFake{
		acknowledge: func(context.Context, string) error {
			acknowledged = true
			return nil
		},
		deferDelivery: func(_ context.Context, _ string, delay time.Duration) error {
			if delay != cfg.LeaseDuration {
				t.Errorf("visibility extension = %s, want %s", delay, cfg.LeaseDuration)
			}
			select {
			case heartbeat <- struct{}{}:
			default:
			}
			return errors.New("broker unavailable")
		},
	}
	pool := mustTestSQSPool(t, queue, claimFromQueue(queue), &publicationStoreFake{}, broker, func(ctx context.Context, _ domain.GenerationJob) error {
		select {
		case <-heartbeat:
			return ctx.Err()
		case <-ctx.Done():
			t.Error("visibility renewal did not run")
			return ctx.Err()
		}
	}, cfg)
	pool.handleSQSMessage(context.Background(), "worker", pool.logger, testDelivery("receipt"))
	_, completed, _, _, _ := queue.snapshot()
	if !acknowledged || completed != 1 {
		t.Fatalf("acknowledged = %t, durable completions = %d", acknowledged, completed)
	}
}

func TestSQSWorkerLeavesInterruptedDeliveryForRecovery(t *testing.T) {
	queue := newFakeJobQueue(testJob(t, time.Now()))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	broker := &deliveryBrokerFake{acknowledge: func(context.Context, string) error {
		t.Error("acknowledged an interrupted delivery")
		return nil
	}}
	pool := mustTestSQSPool(t, queue, claimFromQueue(queue), &publicationStoreFake{}, broker, func(context.Context, domain.GenerationJob) error {
		cancel()
		return nil
	}, testWorkerConfig())
	pool.handleSQSMessage(ctx, "worker", pool.logger, testDelivery("receipt"))
	_, completions, retries, failures, _ := queue.snapshot()
	if completions+retries+failures != 0 {
		t.Fatalf("interrupted job disposition = %d", completions+retries+failures)
	}
}

type jobDeliveryStoreFunc func(context.Context, contract.JobDelivery, string, time.Duration) (contract.DeliveryClaim, error)

func (fn jobDeliveryStoreFunc) ClaimDelivery(ctx context.Context, delivery contract.JobDelivery, worker string, lease time.Duration) (contract.DeliveryClaim, error) {
	return fn(ctx, delivery, worker, lease)
}

func claimFromQueue(queue contract.GenerationJobExecutionStore) jobDeliveryStoreFunc {
	return func(ctx context.Context, _ contract.JobDelivery, workerID string, lease time.Duration) (contract.DeliveryClaim, error) {
		job, err := queue.ClaimNext(ctx, workerID, time.Now().Add(lease))
		return contract.DeliveryClaim{Job: job.GenerationJob, Disposition: contract.DeliveryAcquired, TraceParent: job.TraceParent}, err
	}
}

type deliveryBrokerFake struct {
	publish       func(context.Context, contract.JobDelivery) error
	receive       func(context.Context) (*contract.JobMessage, error)
	acknowledge   func(context.Context, string) error
	deferDelivery func(context.Context, string, time.Duration) error
}

func (b *deliveryBrokerFake) Publish(ctx context.Context, delivery contract.JobDelivery) error {
	return b.publish(ctx, delivery)
}

func (b *deliveryBrokerFake) Receive(ctx context.Context) (*contract.JobMessage, error) {
	return b.receive(ctx)
}

func (b *deliveryBrokerFake) Acknowledge(ctx context.Context, receipt string) error {
	return b.acknowledge(ctx, receipt)
}

func (b *deliveryBrokerFake) Defer(ctx context.Context, receipt string, delay time.Duration) error {
	if b.deferDelivery == nil {
		return nil
	}
	return b.deferDelivery(ctx, receipt, delay)
}

type outcomeQueue struct {
	*fakeJobQueue
	writeErr error
}

type legacyPollingCheck struct {
	*fakeJobQueue
	polled atomic.Bool
}

func (q *legacyPollingCheck) ClaimNext(context.Context, string, time.Time) (contract.ClaimedJob, error) {
	q.polled.Store(true)
	return contract.ClaimedJob{}, contract.ErrGenerationJobUnavailable
}

func (q *outcomeQueue) Complete(ctx context.Context, claim domain.JobClaim, at time.Time) error {
	if q.writeErr != nil {
		return q.writeErr
	}
	return q.fakeJobQueue.Complete(ctx, claim, at)
}

func (q *outcomeQueue) Retry(ctx context.Context, claim domain.JobClaim, at time.Time, cause error) error {
	if q.writeErr != nil {
		return q.writeErr
	}
	return q.fakeJobQueue.Retry(ctx, claim, at, cause)
}

func (q *outcomeQueue) Fail(ctx context.Context, claim domain.JobClaim, cause error, at time.Time) error {
	if q.writeErr != nil {
		return q.writeErr
	}
	return q.fakeJobQueue.Fail(ctx, claim, cause, at)
}

func testDelivery(receipt string) contract.JobMessage {
	return contract.JobMessage{Receipt: receipt, Delivery: contract.JobDelivery{JobID: uuid.New(), DispatchSeq: 1}}
}

func mustTestSQSPool(t *testing.T, queue contract.GenerationJobExecutionStore, deliveries contract.JobDeliveryStore, outbox contract.GenerationOutbox, broker contract.JobBroker, executor executorFunc, cfg WorkerConfig) *WorkerPool {
	t.Helper()
	if executor == nil {
		executor = func(context.Context, domain.GenerationJob) error { return nil }
	}
	pool, err := NewSQSWorkerPool(queue, deliveries, outbox, broker, executor, &fixedClock{now: time.Now()}, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return pool
}
