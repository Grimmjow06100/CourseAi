package testkit

import (
	"context"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/google/uuid"
)

// AcquireOutboxPublication acquires the due publication for a job in an integration test.
func AcquireOutboxPublication(t *testing.T, ctx context.Context, outbox contract.GenerationOutbox, jobID uuid.UUID) contract.OutboxPublication {
	t.Helper()
	publications, err := outbox.AcquirePublications(ctx, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, publication := range publications {
		if publication.Delivery.JobID == jobID {
			return publication
		}
	}
	t.Fatalf("no due publication for %s", jobID)
	return contract.OutboxPublication{}
}
