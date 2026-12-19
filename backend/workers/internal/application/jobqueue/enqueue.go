package jobqueue

import (
	"context"
	"fmt"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

// Enqueue applies the shared queue capacity and idempotency rules inside the caller’s transaction.
func Enqueue(ctx context.Context, queue contract.GenerationJobStore, job domain.GenerationJob, maxPendingJobs int64, now func() time.Time) (domain.GenerationJob, error) {
	if job.GenerationAttempt > 1 {
		job.IdempotencyKey += fmt.Sprintf(":attempt:%d", job.GenerationAttempt)
	}
	jobs, err := queue.ListByRequestID(ctx, job.RequestID)
	if err != nil {
		return domain.GenerationJob{}, err
	}
	for _, existing := range jobs {
		if existing.IsCurrent && existing.SameOperation(job) {
			if job.Kind != domain.GenerationJobKindAnalysis || existing.IdempotencyKey == job.IdempotencyKey {
				return existing, nil
			}
			// Each answered round needs a new analysis, even in the same attempt.
			// Retire the previous claim atomically with enqueueing its successor.
			if err := queue.RetireAnalysis(ctx, existing.ID, existing.OperationVersion, now()); err != nil {
				return domain.GenerationJob{}, err
			}
			job.OperationVersion = existing.OperationVersion + 1
			job.SupersedesJobID = &existing.ID
			break
		}
	}

	if maxPendingJobs > 0 {
		pending, err := queue.CountPendingWithAdmissionLock(ctx)
		if err != nil {
			return domain.GenerationJob{}, err
		}
		if pending >= maxPendingJobs {
			return domain.GenerationJob{}, contract.ErrGenerationQueueSaturated
		}
	}
	return queue.Enqueue(ctx, job)
}

// RequirementsVersion is the version used in generation job idempotency keys.
func RequirementsVersion(request domain.GenerationRequest) int {
	if request.ConfirmedBrief != nil && request.ConfirmedBrief.Version > 0 {
		return request.ConfirmedBrief.Version
	}
	if request.RequirementsSession != nil {
		return request.RequirementsSession.Version
	}
	return 1
}
