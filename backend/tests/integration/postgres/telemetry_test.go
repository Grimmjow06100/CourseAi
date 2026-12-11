//go:build integration

package postgresintegration_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/application/services"
	httpdelivery "github.com/Grimmjow06100/course-ai/backend/internal/delivery/http"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/postgres"
	"github.com/Grimmjow06100/course-ai/backend/tests/testkit"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestHTTPOriginPersistsThroughOutboxAndRetry(t *testing.T) {
	ctx, apiPool := testkit.OpenPostgres(t, 30*time.Second)
	workerCtx, workerPool := testkit.OpenPostgres(t, 30*time.Second)
	recorder := tracetest.NewSpanRecorder()
	traces := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(traces)
	defer func() {
		otel.SetTracerProvider(previous)
		_ = traces.Shutdown(context.Background())
	}()
	api := services.NewGenerationRequestService(postgres.NewUnitOfWork(apiPool), consistencyClock{}, services.CourseGeneratorConfig{})
	router := httpdelivery.NewRouter(httpdelivery.RouterConfig{
		GenerationCommandService: api,
		Authenticator:            telemetryAuthenticator{owner: "test-telemetry-" + uuid.NewString()},
	})
	request := httptest.NewRequest(http.MethodPost, "/api/generations", strings.NewReader(`{"prompt":"Teach me Linux"}`)).WithContext(ctx)
	request.Header.Set("Authorization", "Bearer synthetic-test")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", uuid.NewString())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("admission status %d, want 202", response.Code)
	}
	var started struct {
		JobID     uuid.UUID `json:"jobId"`
		RequestID uuid.UUID `json:"requestId"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &started); err != nil || started.JobID == uuid.Nil || started.RequestID == uuid.Nil {
		t.Fatalf("decode admission: %v", err)
	}
	t.Cleanup(func() {
		if _, err := workerPool.Exec(context.Background(), "DELETE FROM generation_requests WHERE id = $1", started.RequestID); err != nil {
			t.Error(err)
		}
	})
	apiPool.Close()
	var httpTraceID string
	for _, span := range recorder.Ended() {
		if span.Name() == "POST /api/generations" {
			httpTraceID = span.SpanContext().TraceID().String()
		}
	}
	if httpTraceID == "" {
		t.Fatal("no exported server span for admission")
	}
	repo := postgres.NewGenerationJobRepository(workerPool)
	first := acquireOutboxPublication(t, workerCtx, repo, started.JobID)
	source := observability.ParseTraceParent(first.TraceParent)
	if !source.IsValid() || source.TraceID().String() != httpTraceID || first.RequestID != started.RequestID {
		t.Fatal("the outbox lost the admission context")
	}
	if err := repo.MarkPublicationSent(workerCtx, first); err != nil {
		t.Fatal(err)
	}
	claim, err := repo.ClaimDelivery(workerCtx, first.Delivery, "otel-first-attempt", time.Minute)
	if err != nil || claim.Disposition != contract.DeliveryAcquired || claim.TraceParent != first.TraceParent {
		t.Fatalf("delivery did not keep its origin: %v", err)
	}
	lease, err := claim.Job.Claim()
	if err != nil {
		t.Fatal(err)
	}
	const marker = "private_provider_error_body"
	if err := repo.Retry(workerCtx, lease, time.Now().Add(-time.Second), errors.New(marker)); err != nil {
		t.Fatal(err)
	}
	retried, err := repo.FindByID(workerCtx, started.JobID)
	if err != nil || retried.LastErrorMessage == nil || strings.Contains(*retried.LastErrorMessage, marker) {
		t.Fatal("raw provider failure reached the database")
	}
	// A new repository reads the next dispatch with the original context.
	restarted := postgres.NewGenerationJobRepository(workerPool)
	next := acquireOutboxPublication(t, workerCtx, restarted, started.JobID)
	if next.Delivery.DispatchSeq != first.Delivery.DispatchSeq+1 || next.TraceParent != first.TraceParent {
		t.Fatal("the retry lost its origin after rebuilding the worker")
	}
	local, err := restarted.ClaimNext(workerCtx, "otel-postgres-fallback", time.Now().Add(time.Minute))
	if err != nil || local.ID != started.JobID || local.TraceParent != first.TraceParent || local.AttemptCount != 2 {
		t.Fatalf("postgres fallback did not recover the same trace origin: %v", err)
	}
}

type telemetryAuthenticator struct{ owner string }

func (a telemetryAuthenticator) Authenticate(context.Context, string) (contract.Principal, error) {
	return contract.Principal{UserID: a.owner}, nil
}
