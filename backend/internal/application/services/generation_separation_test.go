package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

func TestAPIEnqueuesWithoutAIAndSeparateWorkerExecutes(t *testing.T) {
	store := newPipelineMemoryStore()
	uow := pipelineMemoryUnitOfWork{store: store}
	clock := fixedClock{now: time.Now()}
	api := NewGenerationRequestService(uow, clock, CourseGeneratorConfig{})
	ctx := authenticatedTestContext()
	params := contract.StartGenerationParams{Prompt: "Build a Linux course", IdempotencyKey: "separated-request"}
	started, err := api.StartFullCourseGeneration(ctx, params)
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := api.StartFullCourseGeneration(ctx, params)
	if err != nil || duplicate.JobID != started.JobID {
		t.Fatalf("idempotent API enqueue: %v", err)
	}
	if _, err := api.StartFullCourseGeneration(context.Background(), params); !errors.Is(err, contract.ErrUnauthenticated) {
		t.Fatalf("ownership still required: %v", err)
	}
	job := pipelineJobByKind(t, store, started.RequestID, domain.GenerationJobKindAnalysis)
	if err := api.runAnalysisJob(ctx, job); !errors.Is(err, ErrCourseGeneratorDependency) {
		t.Fatalf("API cannot execute AI: %v", err)
	}
	ai := &pipelineAIStub{needsClarification: true}
	worker := NewCourseGeneratorService(ai, uow, clock, CourseGeneratorConfig{})
	if err := worker.runAnalysisJob(ctx, job); err != nil {
		t.Fatal(err)
	}
	if ai.analysisCalls != 1 || store.requests[started.RequestID].PipelineStatus != domain.PipelineStatusAwaitingClarification {
		t.Fatal("worker did not persist the analysis")
	}
	if err := NewGenerationJobExecutor(api).Execute(ctx, job); !errors.Is(err, ErrGenerationJobExecutorDependency) {
		t.Fatalf("API cannot construct an executor: %v", err)
	}
}
