package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

func waitingRequirements(t *testing.T, questions bool) (*CourseGeneratorService, *pipelineMemoryStore, domain.GenerationRequest) {
	t.Helper()
	now := time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC)
	store := newPipelineMemoryStore()
	policy := domain.DefaultQuestionnairePolicy()
	policy.UnlimitedCollection = false
	s := NewCourseGeneratorService(&pipelineAIStub{needsClarification: questions}, pipelineMemoryUnitOfWork{store}, fixedClock{now}, CourseGeneratorConfig{QuestionnairePolicy: policy})
	started, err := s.StartFullCourseGeneration(authenticatedTestContext(), contract.StartGenerationParams{Prompt: "Learn Linux"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.runAnalysisJob(authenticatedTestContext(), pipelineJobByKind(t, store, started.RequestID, domain.GenerationJobKindAnalysis)); err != nil {
		t.Fatal(err)
	}
	return s, store, store.requests[started.RequestID]
}

func TestConfirmationReplayUsesOriginallyConfirmedVersion(t *testing.T) {
	s, store, ready := waitingRequirements(t, false)
	params := contract.ConfirmRequirementsParams{RequestID: ready.ID, RequirementsVersion: ready.RequirementsSession.Version}
	first, err := s.ConfirmRequirements(authenticatedTestContext(), params)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.ConfirmRequirements(authenticatedTestContext(), params)
	if err != nil || again.JobID != first.JobID {
		t.Fatalf("lost-response replay: job=%s error=%v", again.JobID, err)
	}
	if store.jobs.count() != 2 {
		t.Fatalf("replay created extra work: %d jobs", store.jobs.count())
	}
}

func TestRequirementsDeadlineAppliesToUserActions(t *testing.T) {
	for _, questions := range []bool{false, true} {
		name := "confirmation"
		if questions {
			name = "answers"
		}
		t.Run(name, func(t *testing.T) {
			s, store, waiting := waitingRequirements(t, questions)
			s.clock = fixedClock{waiting.RequirementsSession.Usage.StartedAt.Add(waiting.RequirementsSession.Policy.MaxCollectionTime)}
			var err error
			if questions {
				_, err = s.SubmitRequirementsAnswers(authenticatedTestContext(), contract.SubmitRequirementsAnswersParams{
					RequestID: waiting.ID, RequirementsVersion: waiting.RequirementsSession.Version, RoundID: waiting.RequirementsSession.CurrentRound.ID,
					Answers: []domain.QuestionnaireAnswer{{QuestionID: "current-level", SelectedValues: []string{"beginner"}}},
				})
			} else {
				_, err = s.ConfirmRequirements(authenticatedTestContext(), contract.ConfirmRequirementsParams{RequestID: waiting.ID, RequirementsVersion: waiting.RequirementsSession.Version})
			}
			if !errors.Is(err, domain.ErrQuestionnaireTimeout) {
				t.Fatalf("expired action error = %v", err)
			}
			stopped := store.requests[waiting.ID]
			if stopped.RequirementsSession.Status != domain.RequirementsExhausted || stopped.PipelineStatus != domain.PipelineStatusFailed || stopped.ConfirmedBrief != nil {
				t.Fatal("expired collection was not persisted as exhausted")
			}
			if err := stopped.Validate(); err != nil {
				t.Fatalf("invalid exhausted aggregate: %v", err)
			}
			if store.jobs.count() != 1 {
				t.Fatal("expired action enqueued work")
			}
		})
	}
}

func TestWorkerCannotRestartRequestWaitingForUser(t *testing.T) {
	s, store, waiting := waitingRequirements(t, true)
	_, err := s.updateRequestStep(authenticatedTestContext(), waiting.ID, stepAnalysis)
	if !errors.Is(err, errGenerationSuperseded) {
		t.Fatalf("obsolete work should stop without invalid transition: %v", err)
	}
	if store.requests[waiting.ID].PipelineStatus != domain.PipelineStatusAwaitingClarification {
		t.Fatal("worker bypassed user input")
	}
}

func TestAnalysisAcknowledgementReplayAfterExhaustion(t *testing.T) {
	s, store, request := waitingRequirements(t, false)
	// The analysis was durably exhausted, but its queue acknowledgement was lost.
	request.PipelineStatus = domain.PipelineStatusRunning
	request.RequirementsSession.Status = domain.RequirementsCollecting
	request.RequirementsSession.StopReason = nil
	if err := request.ExhaustRequirements(domain.ErrQuestionnaireTimeout, s.now()); err != nil {
		t.Fatal(err)
	}
	store.requests[request.ID] = request
	job := pipelineJobByKind(t, store, request.ID, domain.GenerationJobKindAnalysis)
	if err := s.runAnalysisJob(authenticatedTestContext(), job); err != nil {
		t.Fatalf("acknowledgement replay: %v", err)
	}
}

func TestLessonContentJobCannotWriteAnotherRequestsCourse(t *testing.T) {
	s, store, job := prepareConsistencyPipeline(t)
	foreign, err := domain.NewGenerationRequestAt("Another request", "user_other", s.now())
	if err != nil {
		t.Fatal(err)
	}
	store.requests[foreign.ID] = foreign
	job.RequestID = foreign.ID
	err = s.runLessonContentJob(authenticatedTestContext(), job)
	if !errors.Is(err, domain.ErrInvalidCollection) {
		t.Fatalf("cross-request target error = %v", err)
	}
	if store.lessons[*job.TargetID].HasContent() {
		t.Fatal("foreign lesson was modified")
	}
}

type supersedingAnalysisAI struct {
	pipelineAIStub
	commit func(contract.RequirementsAnalysisOutput)
}

func (a *supersedingAnalysisAI) AnalyzeRequirements(ctx context.Context, input contract.RequirementsAnalysisInput) (contract.RequirementsAnalysisOutput, error) {
	output, err := a.pipelineAIStub.AnalyzeRequirements(ctx, input)
	if err == nil {
		a.commit(output)
	}
	return output, err
}
func TestSupersededAnalysisResultDoesNotFailCurrentPipeline(t *testing.T) {
	now := time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC)
	store := newPipelineMemoryStore()
	ai := &supersedingAnalysisAI{}
	s := NewCourseGeneratorService(ai, pipelineMemoryUnitOfWork{store}, fixedClock{now}, CourseGeneratorConfig{})
	started, err := s.StartFullCourseGeneration(authenticatedTestContext(), contract.StartGenerationParams{Prompt: "Linux"})
	if err != nil {
		t.Fatal(err)
	}
	ai.commit = func(output contract.RequirementsAnalysisOutput) {
		current := store.requests[started.RequestID]
		analysis := domain.GenerationAnalysis{ID: uuid.New(), RequestID: current.ID, Version: 1, BasedOnRequirementsVersion: current.RequirementsSession.Version, Decision: output.Decision, RawOutput: output.Raw, PromptVersion: output.PromptVersion, CompletedAt: now}
		if err := current.ApplyRequirementsAnalysis(analysis, output.Update, output.Questionnaire, now); err != nil {
			t.Fatal(err)
		}
		store.requests[current.ID] = current
	}
	err = s.runAnalysisJob(authenticatedTestContext(), pipelineJobByKind(t, store, started.RequestID, domain.GenerationJobKindAnalysis))
	if !errors.Is(err, errGenerationSuperseded) {
		t.Fatalf("stale result should be harmless: %v", err)
	}
	if store.requests[started.RequestID].PipelineStatus != domain.PipelineStatusAwaitingClarification {
		t.Fatal("newer state changed")
	}
}

func TestAnswersEnqueueANewAnalysisInsteadOfReturningCompletedJob(t *testing.T) {
	s, store, waiting := waitingRequirements(t, true)
	first := pipelineJobByKind(t, store, waiting.ID, domain.GenerationJobKindAnalysis)
	first.Status = domain.GenerationJobStatusCompleted
	store.jobs.jobs[first.ID] = first
	next, err := s.SubmitRequirementsAnswers(authenticatedTestContext(), contract.SubmitRequirementsAnswersParams{
		RequestID: waiting.ID, RoundID: waiting.RequirementsSession.CurrentRound.ID, RequirementsVersion: waiting.RequirementsSession.Version,
		Answers: []domain.QuestionnaireAnswer{{QuestionID: "current-level", SelectedValues: []string{"beginner"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if next.JobID == first.ID || next.JobStatus != domain.GenerationJobStatusQueued {
		t.Fatalf("answers reused finished work: %+v", next)
	}
	if store.jobs.jobs[first.ID].IsCurrent {
		t.Fatal("old analysis is still current")
	}
	if err := s.runAnalysisJob(authenticatedTestContext(), store.jobs.jobs[next.JobID]); err != nil {
		t.Fatal(err)
	}
	if store.requests[waiting.ID].RequirementsSession.Status != domain.RequirementsReadyForConfirmation {
		t.Fatal("new analysis did not reach confirmation")
	}
}
