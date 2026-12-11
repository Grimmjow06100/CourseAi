//go:build integration

package postgresintegration_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/postgres"
	"github.com/Grimmjow06100/course-ai/backend/tests/testkit"
	"github.com/google/uuid"
)

func TestGenerationOutboxTransactionAndRetry(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
	tx := testkit.BeginRollback(t, ctx, pool)
	now := time.Now().Add(-time.Second)
	requestID := seedOutboxRequest(t, ctx, tx)
	job := newIntegrationGenerationJob(t, requestID, "outbox:"+requestID.String(), now)

	savepoint, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.NewGenerationJobRepository(savepoint).Enqueue(ctx, job); err != nil {
		t.Fatal(err)
	}
	assertOutboxCount(t, ctx, savepoint, job.ID, 1)
	if err := savepoint.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	assertOutboxCount(t, ctx, tx, job.ID, 0)

	repo := postgres.NewGenerationJobRepository(tx)
	if _, err := repo.Enqueue(ctx, job); err != nil {
		t.Fatal(err)
	}
	duplicate := job
	duplicate.ID = uuid.New()
	if replay, err := repo.Enqueue(ctx, duplicate); err != nil || replay.ID != job.ID {
		t.Fatalf("replayed job = %s, error %v", replay.ID, err)
	}
	assertOutboxCount(t, ctx, tx, job.ID, 1)
	assertOutboxCount(t, ctx, tx, duplicate.ID, 0)

	original := contract.JobDelivery{JobID: job.ID, DispatchSeq: 1}
	acquired, err := repo.ClaimDelivery(ctx, original, "outbox-worker", time.Minute)
	if err != nil || acquired.Disposition != contract.DeliveryAcquired {
		t.Fatalf("claim = %+v, error %v", acquired, err)
	}
	assertDeliveryDisposition(t, ctx, repo, original, contract.DeliveryDeferred)
	assertDeliveryDisposition(t, ctx, repo, contract.JobDelivery{JobID: job.ID, DispatchSeq: 3}, contract.DeliveryInvalid)
	claim, err := acquired.Job.Claim()
	if err != nil {
		t.Fatal(err)
	}
	nextAt := time.Now().Add(2 * time.Minute).Truncate(time.Millisecond)
	if err := repo.Retry(ctx, claim, nextAt, errors.New("temporary failure")); err != nil {
		t.Fatal(err)
	}
	assertOutboxCount(t, ctx, tx, job.ID, 2)
	var publishedAfter time.Time
	if err := tx.QueryRow(ctx, "SELECT publish_after FROM generation_job_outbox WHERE job_id = $1 AND dispatch_seq = 2", job.ID).Scan(&publishedAfter); err != nil || !publishedAfter.Equal(nextAt) {
		t.Fatalf("retry publish_after = %s, error %v, want %s", publishedAfter, err, nextAt)
	}
	assertDeliveryDisposition(t, ctx, repo, original, contract.DeliveryObsolete)
	assertDeliveryDisposition(t, ctx, repo, contract.JobDelivery{JobID: job.ID, DispatchSeq: 2}, contract.DeliveryDeferred)
}

func TestGenerationOutboxPublicationLeaseAndRepair(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
	tx := testkit.BeginRollback(t, ctx, pool)
	requestID := seedOutboxRequest(t, ctx, tx)
	job := newIntegrationGenerationJob(t, requestID, "relay:"+requestID.String(), time.Now().Add(-time.Second))
	repo := postgres.NewGenerationJobRepository(tx)
	if _, err := repo.Enqueue(ctx, job); err != nil {
		t.Fatal(err)
	}
	first := acquireOutboxPublication(t, ctx, repo, job.ID)
	if _, err := tx.Exec(ctx, "UPDATE generation_job_outbox SET lease_until = clock_timestamp() - interval '1 second' WHERE job_id = $1", job.ID); err != nil {
		t.Fatal(err)
	}
	second := acquireOutboxPublication(t, ctx, repo, job.ID)
	if first.Delivery != second.Delivery || first.Token == second.Token || second.Attempt != 2 {
		t.Fatalf("publication reacquired = %+v after %+v", second, first)
	}
	if err := repo.MarkPublicationSent(ctx, first); !errors.Is(err, contract.ErrPublicationLeaseLost) {
		t.Fatalf("stale publisher mark = %v", err)
	}
	if err := repo.ReschedulePublication(ctx, second, 0); err != nil {
		t.Fatal(err)
	}
	third := acquireOutboxPublication(t, ctx, repo, job.ID)
	if err := repo.MarkPublicationSent(ctx, third); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "UPDATE generation_job_outbox SET published_at = clock_timestamp() - interval '1 hour' WHERE job_id = $1", job.ID); err != nil {
		t.Fatal(err)
	}
	if count, err := repo.RepairPublications(ctx, 10, time.Minute); err != nil || count != 1 {
		t.Fatalf("repair sent publication = %d, %v", count, err)
	}
	fourth := acquireOutboxPublication(t, ctx, repo, job.ID)
	if fourth.Delivery != first.Delivery || fourth.Attempt != 4 {
		t.Fatalf("repaired publication = %+v, want original delivery %+v", fourth, first.Delivery)
	}
	if _, err := tx.Exec(ctx, "DELETE FROM generation_job_outbox WHERE job_id = $1", job.ID); err != nil {
		t.Fatal(err)
	}
	if count, err := repo.RepairPublications(ctx, 10, time.Minute); err != nil || count != 1 {
		t.Fatalf("repair missing publication = %d, %v", count, err)
	}
	assertOutboxCount(t, ctx, tx, job.ID, 1)
}

func TestGenerationOutboxReaperDoesNotRestartOldAttempt(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
	tx := testkit.BeginRollback(t, ctx, pool)
	requestID := seedOutboxRequest(t, ctx, tx)
	now := time.Now().Add(-time.Second)
	old := newIntegrationGenerationJob(t, requestID, "old:"+requestID.String(), now)
	old.Priority = 100
	repo := postgres.NewGenerationJobRepository(tx)
	if _, err := repo.Enqueue(ctx, old); err != nil {
		t.Fatal(err)
	}
	delivery := contract.JobDelivery{JobID: old.ID, DispatchSeq: 1}
	if result, err := repo.ClaimDelivery(ctx, delivery, "old-worker", time.Minute); err != nil || result.Disposition != contract.DeliveryAcquired {
		t.Fatalf("claim old attempt = %+v, %v", result, err)
	}
	oldQueued := newIntegrationGenerationJob(t, requestID, "old-queued:"+requestID.String(), now)
	oldQueued.Kind = domain.GenerationJobKindArchitecture
	if _, err := repo.Enqueue(ctx, oldQueued); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "UPDATE generation_requests SET generation_attempt = 2 WHERE id = $1", requestID); err != nil {
		t.Fatal(err)
	}
	next := newIntegrationGenerationJob(t, requestID, "next:"+requestID.String(), now)
	next.GenerationAttempt = 2
	if _, err := repo.Enqueue(ctx, next); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "UPDATE generation_jobs SET locked_until = clock_timestamp() - interval '1 second' WHERE id = $1", old.ID); err != nil {
		t.Fatal(err)
	}
	if count, err := repo.RequeueExpired(ctx, time.Now()); err != nil || count != 2 {
		t.Fatalf("reap superseded attempt = %d, %v", count, err)
	}
	assertOutboxCount(t, ctx, tx, old.ID, 1)
	assertOutboxCount(t, ctx, tx, oldQueued.ID, 1)
	assertDeliveryDisposition(t, ctx, repo, delivery, contract.DeliveryObsolete)
	if reaped, err := repo.FindByID(ctx, old.ID); err != nil || reaped.Status != domain.GenerationJobStatusCancelled {
		t.Fatalf("old job after reaping: status=%s, error %v", reaped.Status, err)
	}
	if reaped, err := repo.FindByID(ctx, oldQueued.ID); err != nil || reaped.Status != domain.GenerationJobStatusCancelled {
		t.Fatalf("old queued job after reaping: status=%s, error %v", reaped.Status, err)
	}
	if acquired, err := repo.ClaimNext(ctx, "fallback-worker", time.Now().Add(time.Minute)); err != nil || acquired.ID != next.ID {
		t.Fatalf("fallback claimed %s, %v, want %s", acquired.ID, err, next.ID)
	}
}

func TestGenerationCompletionChecksLeaseAfterWaitForRowLock(t *testing.T) {
	ctx, pool := testkit.OpenPostgres(t, 30*time.Second)
	requestID := seedOutboxRequest(t, ctx, pool)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanup, "DELETE FROM generation_requests WHERE id = $1", requestID); err != nil {
			t.Errorf("clean request: %v", err)
		}
	})
	job := newIntegrationGenerationJob(t, requestID, "lease-fence:"+requestID.String(), time.Now().Add(-time.Second))
	repo := postgres.NewGenerationJobRepository(pool)
	if _, err := repo.Enqueue(ctx, job); err != nil {
		t.Fatal(err)
	}
	acquired, err := repo.ClaimDelivery(ctx, contract.JobDelivery{JobID: job.ID, DispatchSeq: 1}, "fenced-worker", time.Minute)
	if err != nil || acquired.Disposition != contract.DeliveryAcquired {
		t.Fatalf("acquire before lease expiry = %+v, %v", acquired, err)
	}
	claim, err := acquired.Job.Claim()
	if err != nil {
		t.Fatal(err)
	}

	blocker := testkit.BeginRollback(t, ctx, pool)
	if _, err := blocker.Exec(ctx, "SELECT id FROM generation_jobs WHERE id = $1 FOR UPDATE", job.ID); err != nil {
		t.Fatal(err)
	}
	worker, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	workerPID := worker.Conn().PgConn().PID()
	go func() {
		defer worker.Release()
		result <- postgres.NewGenerationJobRepository(worker).Complete(ctx, claim, time.Now())
	}()

	// Observe the second connection waiting on the row, so the lease expires
	// after its statement has started but before it can perform the transition.
	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		var waiting bool
		if err := blocker.QueryRow(waitCtx, "SELECT EXISTS(SELECT 1 FROM pg_locks WHERE pid = $1 AND NOT granted)", workerPID).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := blocker.Exec(ctx, "UPDATE generation_jobs SET locked_until = clock_timestamp() + interval '30 milliseconds' WHERE id = $1", job.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := blocker.Exec(ctx, "SELECT pg_sleep(0.06)"); err != nil {
		t.Fatal(err)
	}
	if err := blocker.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if !errors.Is(err, contract.ErrGenerationJobClaimLost) {
			t.Fatalf("complete after wall-clock expiry = %v, want claim lost", err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if got, err := repo.FindByID(ctx, job.ID); err != nil || got.Status != domain.GenerationJobStatusRunning {
		t.Fatalf("job after fenced transition: status=%s, error %v", got.Status, err)
	}
}

func seedOutboxRequest(t *testing.T, ctx context.Context, db postgres.DBTX) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := db.Exec(ctx, `INSERT INTO generation_requests (id, owner_id, initial_user_prompt, updated_at)
		VALUES ($1, 'user_integration', 'outbox integration test', clock_timestamp())`, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func assertOutboxCount(t *testing.T, ctx context.Context, db postgres.DBTX, id uuid.UUID, want int) {
	t.Helper()
	var count int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM generation_job_outbox WHERE job_id = $1", id).Scan(&count); err != nil || count != want {
		t.Fatalf("outbox rows for %s = %d, %v, want %d", id, count, err, want)
	}
}

func acquireOutboxPublication(t *testing.T, ctx context.Context, repo *postgres.GenerationJobRepository, id uuid.UUID) contract.OutboxPublication {
	t.Helper()
	publications, err := repo.AcquirePublications(ctx, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, publication := range publications {
		if publication.Delivery.JobID == id {
			return publication
		}
	}
	t.Fatalf("no due publication for %s", id)
	return contract.OutboxPublication{}
}

func assertDeliveryDisposition(t *testing.T, ctx context.Context, repo *postgres.GenerationJobRepository, delivery contract.JobDelivery, want contract.DeliveryDisposition) {
	t.Helper()
	result, err := repo.ClaimDelivery(ctx, delivery, "another-worker", time.Minute)
	if err != nil || result.Disposition != want {
		t.Fatalf("delivery %+v: disposition=%v, error=%v, want %v", delivery, result.Disposition, err, want)
	}
}
