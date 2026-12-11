package contract

import (
	"context"
	"errors"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

// JobDelivery identifies one scheduling of a durable job.
type JobDelivery struct {
	JobID       uuid.UUID
	DispatchSeq int64
}

type DeliveryDisposition uint8

const (
	DeliveryAcquired DeliveryDisposition = iota + 1
	DeliveryObsolete
	DeliveryDeferred
	DeliveryInvalid
)

type DeliveryClaim struct {
	Job         domain.GenerationJob
	Disposition DeliveryDisposition
	TraceParent string
}

type JobDeliveryStore interface {
	ClaimDelivery(ctx context.Context, delivery JobDelivery, workerID string, lease time.Duration) (DeliveryClaim, error)
}

// OutboxPublication is an acquired intent, fenced by the current publisher's token.
type OutboxPublication struct {
	Delivery    JobDelivery
	Token       uuid.UUID
	Attempt     int
	RequestID   uuid.UUID
	TraceParent string
}

var ErrPublicationLeaseLost = errors.New("generation outbox publication lease is no longer valid")

type GenerationOutbox interface {
	AcquirePublications(ctx context.Context, limit int, lease time.Duration) ([]OutboxPublication, error)
	MarkPublicationSent(ctx context.Context, publication OutboxPublication) error
	ReschedulePublication(ctx context.Context, publication OutboxPublication, retryAfter time.Duration) error
	RepairPublications(ctx context.Context, limit int, after time.Duration) (int64, error)
	GetOutboxMetrics(ctx context.Context) (GenerationOutboxMetrics, error)
}

type GenerationOutboxMetrics struct {
	Pending          int64
	OldestDueSeconds float64
}

type JobMessage struct {
	Delivery     JobDelivery
	Receipt      string
	Invalid      bool
	TraceParent  string
	ReceiveCount int
}

// JobBroker transports delivery notifications. PostgreSQL decides whether a job may run.
type JobBroker interface {
	Publish(ctx context.Context, delivery JobDelivery) error
	// Receive returns nil if the poll found no messages.
	Receive(ctx context.Context) (*JobMessage, error)
	Acknowledge(ctx context.Context, receipt string) error
	Defer(ctx context.Context, receipt string, delay time.Duration) error
}
