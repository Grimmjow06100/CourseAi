//go:build integration

package sqs_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/application/services"
	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/clock"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/jobs"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/postgres"
	sqsinfra "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/sqs"
	"github.com/Grimmjow06100/course-ai/backend/tests/testkit"
	"github.com/google/uuid"
)

func TestDurableOutboxRetryThroughEmulatedSQS(t *testing.T) {
	if os.Getenv("COURSE_AI_SQS_INTEGRATION_TEST") != "1" {
		t.Skip("set COURSE_AI_SQS_INTEGRATION_TEST=1 with an isolated emulator queue")
	}
	cfg := config.SQSConfig{
		Transport: config.TransportSQS, Region: os.Getenv("GENERATION_SQS_REGION"),
		QueueURL: os.Getenv("GENERATION_SQS_QUEUE_URL"), Endpoint: os.Getenv("GENERATION_SQS_ENDPOINT"),
		CAFile: os.Getenv("GENERATION_SQS_CA_FILE"), CredentialsFile: os.Getenv("GENERATION_SQS_CREDENTIALS_FILE"),
	}
	if cfg.Endpoint == "" {
		t.Fatal("this test requires an explicit loopback emulator endpoint")
	}
	ctx, pool := testkit.OpenPostgres(t, time.Minute)
	workerCfg := config.DefaultWorkerConfig()
	workerCfg.PollInterval = 100 * time.Millisecond
	workerCfg.RetryBaseDelay = 200 * time.Millisecond
	workerCfg.RetryMaxDelay = time.Second
	workerCfg.RetryJitterFraction = 0
	workerCfg.RetentionEnabled = false

	broker, err := sqsinfra.New(ctx, cfg, workerCfg.LeaseDuration)
	if err != nil {
		t.Fatal(err)
	}
	repository := postgres.NewGenerationJobRepository(pool)
	systemClock := clock.NewSystemClock()
	api := services.NewGenerationRequestService(postgres.NewUnitOfWork(pool), systemClock, services.CourseGeneratorConfig{})
	owner := contract.ContextWithPrincipal(ctx, contract.Principal{UserID: "test-outbox-" + uuid.NewString()})
	started, err := api.StartFullCourseGeneration(owner, contract.StartGenerationParams{
		Prompt: "Créer une formation Git", IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(owner), 3*time.Second)
		defer cancel()
		if err := api.DeleteGenerationRequest(cleanup, started.RequestID); err != nil {
			t.Errorf("cleanup generation request: %v", err)
		}
	})

	worker, err := jobs.NewSQSWorkerPool(repository, repository, repository, broker, retryOnceExecutor{}, systemClock,
		workerCfg, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err != nil {
		t.Fatal(err)
	}
	runCtx, stop := context.WithCancel(ctx)
	workerDone := make(chan error, 1)
	go func() { workerDone <- worker.Run(runCtx) }()
	defer func() {
		stop()
		if err := <-workerDone; err != nil {
			t.Errorf("worker shutdown: %v", err)
		}
	}()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		job, err := repository.FindByID(ctx, started.JobID)
		if err != nil {
			t.Fatal(err)
		}
		switch job.Status {
		case domain.GenerationJobStatusFailed, domain.GenerationJobStatusCancelled:
			t.Fatalf("unexpected terminal job status %s after %d attempts", job.Status, job.AttemptCount)
		case domain.GenerationJobStatusCompleted:
			if job.AttemptCount != 2 {
				t.Fatalf("completed job has %d attempts, want 2", job.AttemptCount)
			}
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("job did not complete through the relay and SQS: status=%s attempts=%d", job.Status, job.AttemptCount)
		case <-ticker.C:
		}
	}
}

type retryOnceExecutor struct{}

func (retryOnceExecutor) Execute(_ context.Context, job domain.GenerationJob) error {
	if job.AttemptCount == 1 {
		return context.DeadlineExceeded
	}
	if job.AttemptCount == 2 {
		return nil
	}
	return errors.New("unexpected duplicate execution")
}

func (retryOnceExecutor) HandleTerminalFailure(context.Context, domain.GenerationJob, error) error {
	return nil
}

func (retryOnceExecutor) ReconcileCompletedGenerations(context.Context, int) error { return nil }
