package jobs

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/google/uuid"
)

func TestOutboxRelaySchedulesFailedSendWithSameDelivery(t *testing.T) {
	publication := contract.OutboxPublication{Delivery: testDelivery("").Delivery, Token: uuid.New(), Attempt: 2}
	store := &publicationStoreFake{available: []contract.OutboxPublication{publication}}
	queue := newFakeJobQueue()
	broker := &deliveryBrokerFake{publish: func(_ context.Context, delivery contract.JobDelivery) error {
		if delivery != publication.Delivery {
			t.Errorf("publish delivery = %+v, want %+v", delivery, publication.Delivery)
		}
		return context.DeadlineExceeded
	}}
	pool := mustTestSQSPool(t, queue, claimFromQueue(queue), store, broker, nil, testWorkerConfig())
	if pool.publishNext(context.Background()) {
		t.Fatal("relay should pause after failing to send")
	}
	if !slices.Equal(store.rescheduled, []contract.OutboxPublication{publication}) || len(store.sent) > 0 {
		t.Fatalf("rescheduled = %+v, sent = %+v", store.rescheduled, store.sent)
	}
	if store.delay < 2*time.Second || store.delay > 3*time.Second {
		t.Fatalf("retry delay = %s", store.delay)
	}
	if store.limit != 1 || store.lease <= publicationTimeout {
		t.Fatalf("lease = %s, limit = %d", store.lease, store.limit)
	}
}

func TestOutboxRelayRecoversUnknownConfirmationWithoutAdvancingSequence(t *testing.T) {
	publication := contract.OutboxPublication{Delivery: testDelivery("").Delivery, Token: uuid.New(), Attempt: 1}
	store := &publicationStoreFake{
		available: []contract.OutboxPublication{publication},
		markErr:   errors.New("connection lost after accepted send"),
	}
	queue := newFakeJobQueue()
	var published []contract.JobDelivery
	broker := &deliveryBrokerFake{publish: func(_ context.Context, delivery contract.JobDelivery) error {
		published = append(published, delivery)
		return nil
	}}
	pool := mustTestSQSPool(t, queue, claimFromQueue(queue), store, broker, nil, testWorkerConfig())
	pool.publishNext(context.Background())
	if len(store.sent) != 0 || len(store.rescheduled) != 0 {
		t.Fatalf("unknown confirmation should leave lease recovery to PostgreSQL, sent = %+v rescheduled = %+v", store.sent, store.rescheduled)
	}
	recovered := publication
	recovered.Token = uuid.New()
	recovered.Attempt++
	store.available = []contract.OutboxPublication{recovered}
	store.markErr = nil
	pool.publishNext(context.Background())
	if !slices.Equal(published, []contract.JobDelivery{publication.Delivery, publication.Delivery}) ||
		!slices.Equal(store.sent, []contract.OutboxPublication{recovered}) {
		t.Fatalf("published = %+v, confirmed = %+v", published, store.sent)
	}
}

func TestOutboxRelayRepairsWithBoundedBatch(t *testing.T) {
	store := &publicationStoreFake{}
	queue := newFakeJobQueue()
	config := testWorkerConfig()
	pool := mustTestSQSPool(t, queue, claimFromQueue(queue), store, &deliveryBrokerFake{}, nil, config)
	pool.repairOutbox(context.Background())
	if store.repairLimit != config.ReconciliationBatch || store.repairAfter != outboxRepairAfter {
		t.Fatalf("repair limit = %d, grace = %s", store.repairLimit, store.repairAfter)
	}
}

type publicationStoreFake struct {
	available   []contract.OutboxPublication
	sent        []contract.OutboxPublication
	rescheduled []contract.OutboxPublication
	markErr     error
	delay       time.Duration
	lease       time.Duration
	limit       int
	repairLimit int
	repairAfter time.Duration
}

func (*publicationStoreFake) GetOutboxMetrics(context.Context) (contract.GenerationOutboxMetrics, error) {
	return contract.GenerationOutboxMetrics{}, nil
}

func (s *publicationStoreFake) AcquirePublications(_ context.Context, limit int, lease time.Duration) ([]contract.OutboxPublication, error) {
	s.limit, s.lease = limit, lease
	publications := s.available
	s.available = nil
	return publications, nil
}

func (s *publicationStoreFake) MarkPublicationSent(_ context.Context, publication contract.OutboxPublication) error {
	if s.markErr != nil {
		return s.markErr
	}
	s.sent = append(s.sent, publication)
	return nil
}

func (s *publicationStoreFake) ReschedulePublication(_ context.Context, publication contract.OutboxPublication, retryAfter time.Duration) error {
	s.rescheduled = append(s.rescheduled, publication)
	s.delay = retryAfter
	return nil
}

func (s *publicationStoreFake) RepairPublications(_ context.Context, limit int, after time.Duration) (int64, error) {
	s.repairLimit, s.repairAfter = limit, after
	return 0, nil
}
