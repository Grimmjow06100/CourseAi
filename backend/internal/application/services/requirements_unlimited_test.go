package services

import (
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

func TestUnlimitedCollectionStillRequiresExplicitConfirmationAfterLongPause(t *testing.T) {
	now := time.Date(2026, 10, 19, 10, 0, 0, 0, time.UTC)
	store := newPipelineMemoryStore()
	ai := &pipelineAIStub{}
	s := NewCourseGeneratorService(ai, pipelineMemoryUnitOfWork{store}, fixedClock{now}, CourseGeneratorConfig{})
	started, err := s.StartFullCourseGeneration(authenticatedTestContext(), contract.StartGenerationParams{Prompt: "Learn Linux"})
	if err != nil {
		t.Fatal(err)
	}
	if !store.requests[started.RequestID].RequirementsSession.Policy.UnlimitedCollection {
		t.Fatal("default policy not saved")
	}
	s.clock = fixedClock{now.Add(72 * time.Hour)}
	if err := s.runAnalysisJob(authenticatedTestContext(), pipelineJobByKind(t, store, started.RequestID, domain.GenerationJobKindAnalysis)); err != nil {
		t.Fatal(err)
	}
	ready := store.requests[started.RequestID]
	if ready.RequirementsSession.Status != domain.RequirementsReadyForConfirmation || ready.ConfirmedBrief != nil || ai.architectureCalls != 0 || store.jobs.count() != 1 {
		t.Fatal("unlimited collection bypassed confirmation")
	}
	s.clock = fixedClock{now.Add(7 * 24 * time.Hour)}
	if _, err := s.ConfirmRequirements(authenticatedTestContext(), contract.ConfirmRequirementsParams{RequestID: ready.ID, RequirementsVersion: ready.RequirementsSession.Version}); err != nil {
		t.Fatal(err)
	}
	if store.requests[ready.ID].ConfirmedBrief == nil || store.jobs.count() != 2 {
		t.Fatal("explicit confirmation did not enqueue architecture")
	}
}
