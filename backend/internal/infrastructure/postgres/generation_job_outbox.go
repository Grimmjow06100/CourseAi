package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	dbsqlc "github.com/Grimmjow06100/course-ai/backend/internal/db/sqlc"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/pointer"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	_ contract.JobDeliveryStore = (*GenerationJobRepository)(nil)
	_ contract.GenerationOutbox = (*GenerationJobRepository)(nil)
)

func (r *GenerationJobRepository) ClaimDelivery(ctx context.Context, delivery contract.JobDelivery, workerID string, lease time.Duration) (contract.DeliveryClaim, error) {
	workerID = strings.TrimSpace(workerID)
	if !validJobDelivery(delivery) || workerID == "" || lease < time.Millisecond {
		return contract.DeliveryClaim{}, fmt.Errorf("%w: generation delivery claim", domain.ErrInvalidCollection)
	}
	row, err := r.queries.ClaimGenerationJobDelivery(ctx, dbsqlc.ClaimGenerationJobDeliveryParams{
		Column1:  delivery.JobID,
		Column2:  delivery.DispatchSeq,
		LockedBy: &workerID,
		Column4:  float64(lease.Microseconds()),
	})
	if err == nil {
		job, err := generationJobFromSQLC(row)
		if err != nil {
			return contract.DeliveryClaim{}, err
		}
		return contract.DeliveryClaim{Job: job, Disposition: contract.DeliveryAcquired, TraceParent: pointer.Value(row.TraceParent)}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return contract.DeliveryClaim{}, err
	}

	// This second read only classifies an unsuccessful claim. An ACK is safe
	// for a confirmed terminal or obsolete delivery. Anything active can return.
	state, err := r.queries.InspectGenerationJobDelivery(ctx, delivery.JobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return contract.DeliveryClaim{Disposition: contract.DeliveryObsolete}, nil
	}
	if err != nil {
		return contract.DeliveryClaim{}, err
	}
	if delivery.DispatchSeq > state.DispatchSeq {
		return contract.DeliveryClaim{Disposition: contract.DeliveryInvalid}, nil
	}
	if delivery.DispatchSeq < state.DispatchSeq ||
		!state.IsCurrent || state.GenerationAttempt != state.RequestAttempt ||
		domain.GenerationJobStatus(state.Status).IsTerminal() {
		return contract.DeliveryClaim{Disposition: contract.DeliveryObsolete}, nil
	}
	return contract.DeliveryClaim{Disposition: contract.DeliveryDeferred}, nil
}

func (r *GenerationJobRepository) AcquirePublications(ctx context.Context, limit int, lease time.Duration) ([]contract.OutboxPublication, error) {
	if limit <= 0 || limit > math.MaxInt32 || lease < time.Microsecond {
		return nil, fmt.Errorf("%w: generation outbox acquisition", domain.ErrInvalidCollection)
	}
	rows, err := r.queries.AcquireGenerationJobPublications(ctx, dbsqlc.AcquireGenerationJobPublicationsParams{
		Column1: int32(limit),
		Column2: float64(lease.Microseconds()),
	})
	if err != nil {
		return nil, err
	}
	publications := make([]contract.OutboxPublication, 0, len(rows))
	for _, row := range rows {
		publications = append(publications, contract.OutboxPublication{
			Delivery:    contract.JobDelivery{JobID: row.JobID, DispatchSeq: row.DispatchSeq},
			Token:       row.Token,
			Attempt:     int(row.Attempts),
			RequestID:   row.RequestID,
			TraceParent: pointer.Value(row.TraceParent),
		})
	}
	return publications, nil
}

func (r *GenerationJobRepository) GetOutboxMetrics(ctx context.Context) (contract.GenerationOutboxMetrics, error) {
	row, err := r.queries.GetGenerationOutboxMetrics(ctx)
	return contract.GenerationOutboxMetrics{Pending: row.Pending, OldestDueSeconds: row.OldestDueSeconds}, err
}

func (r *GenerationJobRepository) MarkPublicationSent(ctx context.Context, publication contract.OutboxPublication) error {
	if !validJobDelivery(publication.Delivery) || publication.Token == uuid.Nil {
		return fmt.Errorf("%w: generation outbox publication", domain.ErrInvalidCollection)
	}
	rows, err := r.queries.MarkGenerationJobPublicationSent(ctx, dbsqlc.MarkGenerationJobPublicationSentParams{
		Column1: publication.Delivery.JobID,
		Column2: publication.Delivery.DispatchSeq,
		Column3: publication.Token,
	})
	return requirePublicationLease(rows, err)
}

func (r *GenerationJobRepository) ReschedulePublication(ctx context.Context, publication contract.OutboxPublication, retryAfter time.Duration) error {
	if !validJobDelivery(publication.Delivery) || publication.Token == uuid.Nil || retryAfter < 0 {
		return fmt.Errorf("%w: generation outbox rescheduling", domain.ErrInvalidCollection)
	}
	rows, err := r.queries.RescheduleGenerationJobPublication(ctx, dbsqlc.RescheduleGenerationJobPublicationParams{
		Column1: publication.Delivery.JobID,
		Column2: publication.Delivery.DispatchSeq,
		Column3: publication.Token,
		Column4: float64(retryAfter.Microseconds()),
	})
	return requirePublicationLease(rows, err)
}

func (r *GenerationJobRepository) RepairPublications(ctx context.Context, limit int, after time.Duration) (int64, error) {
	if limit <= 0 || limit > math.MaxInt32 || after < time.Microsecond {
		return 0, fmt.Errorf("%w: generation outbox repair", domain.ErrInvalidCollection)
	}
	return r.queries.RepairGenerationJobPublications(ctx, dbsqlc.RepairGenerationJobPublicationsParams{
		Column1: float64(after.Microseconds()),
		Column2: int32(limit),
	})
}

func validJobDelivery(delivery contract.JobDelivery) bool {
	return delivery.JobID != uuid.Nil && delivery.DispatchSeq > 0
}

func requirePublicationLease(rows int64, err error) error {
	if err != nil {
		return err
	}
	if rows != 1 {
		return contract.ErrPublicationLeaseLost
	}
	return nil
}
