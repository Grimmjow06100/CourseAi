package contract

import (
	"context"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

// GenerationJobStore is the job persistence available inside a business transaction.
type GenerationJobStore interface {
	Enqueue(ctx context.Context, job domain.GenerationJob) (domain.GenerationJob, error)
	FindByID(ctx context.Context, id uuid.UUID) (domain.GenerationJob, error)
	FindByIdempotencyKey(ctx context.Context, key string) (domain.GenerationJob, error)
	ListByRequestID(ctx context.Context, requestID uuid.UUID) ([]domain.GenerationJob, error)
	Cancel(ctx context.Context, id uuid.UUID, cancelledAt time.Time) error
	CountPendingWithAdmissionLock(ctx context.Context) (int64, error)
	LockClaim(ctx context.Context, claim domain.JobClaim) error
	Supersede(ctx context.Context, id uuid.UUID, version int) error
	// RetireAnalysis closes the previous analysis after its questionnaire has been answered. The caller holds the request lock.
	RetireAnalysis(ctx context.Context, id uuid.UUID, version int, now time.Time) error
}

// GenerationJobExecutionStore gives the worker access to delivery state and maintenance.
type GenerationJobExecutionStore interface {
	ClaimNext(ctx context.Context, workerID string, lockedUntil time.Time) (ClaimedJob, error)
	RenewLease(ctx context.Context, claim domain.JobClaim, lockedUntil time.Time) error
	Complete(ctx context.Context, claim domain.JobClaim, completedAt time.Time) error
	Retry(ctx context.Context, claim domain.JobClaim, retryAt time.Time, cause error) error
	Fail(ctx context.Context, claim domain.JobClaim, cause error, failedAt time.Time) error
	RequeueExpired(ctx context.Context, now time.Time) (int64, error)
	ListUnreconciledFailures(ctx context.Context, limit int) ([]domain.GenerationJob, error)
	MarkFailureHandled(ctx context.Context, jobID uuid.UUID, handledAt time.Time) error
	PurgeTerminalBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error)
	PurgeRawOutputsBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error)
	GetQueueMetrics(ctx context.Context) (GenerationQueueMetrics, error)
}

// ClaimedJob keeps transport metadata outside the domain job and its payload.
type ClaimedJob struct {
	domain.GenerationJob
	TraceParent string
}

type GenerationJobExecutor interface {
	Execute(ctx context.Context, job domain.GenerationJob) error
	// HandleTerminalFailure synchronizes application state after a terminal job failure.
	HandleTerminalFailure(ctx context.Context, job domain.GenerationJob, cause error) error
	// ReconcileCompletedGenerations completes persisted content whose finalizer was interrupted.
	ReconcileCompletedGenerations(ctx context.Context, limit int) error
}

type GenerationQueueMetrics struct {
	Queued               int64
	RetryScheduled       int64
	Running              int64
	Completed            int64
	Failed               int64
	Cancelled            int64
	ExpiredLeases        int64
	UnreconciledFailures int64
	Due                  int64
	OldestDueSeconds     float64
}
