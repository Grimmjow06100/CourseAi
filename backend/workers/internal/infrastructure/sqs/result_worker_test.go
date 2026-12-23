package sqs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/job"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/google/uuid"
)

// These tests cover the command/result exchange flagged by the 2026-12-20 audit
// of the generation workflow, with an in-memory SQS client and generator.

const (
	testCommandQueue = "https://sqs.us-east-1.amazonaws.com/000000000000/commands"
	testResultQueue  = "https://sqs.us-east-1.amazonaws.com/000000000000/results"
)

type fakeSQS struct {
	mu      sync.Mutex
	calls   []string
	sent    []*awssqs.SendMessageInput
	deleted []string
	sendErr error
	// sendFailures makes that many sends fail before the next ones succeed.
	sendFailures int
	extensions   int
	extendErr    error
}

func (f *fakeSQS) SendMessage(_ context.Context, input *awssqs.SendMessageInput, _ ...func(*awssqs.Options)) (*awssqs.SendMessageOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "send")
	if f.sendErr != nil {
		return nil, f.sendErr
	}
	if f.sendFailures > 0 {
		f.sendFailures--
		return nil, errors.New("SQS unavailable")
	}
	f.sent = append(f.sent, input)
	return &awssqs.SendMessageOutput{MessageId: aws.String(uuid.NewString())}, nil
}

func (f *fakeSQS) ReceiveMessage(context.Context, *awssqs.ReceiveMessageInput, ...func(*awssqs.Options)) (*awssqs.ReceiveMessageOutput, error) {
	return &awssqs.ReceiveMessageOutput{}, nil
}

func (f *fakeSQS) DeleteMessage(_ context.Context, input *awssqs.DeleteMessageInput, _ ...func(*awssqs.Options)) (*awssqs.DeleteMessageOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "delete")
	f.deleted = append(f.deleted, aws.ToString(input.ReceiptHandle))
	return &awssqs.DeleteMessageOutput{}, nil
}

func (f *fakeSQS) ChangeMessageVisibility(_ context.Context, _ *awssqs.ChangeMessageVisibilityInput, _ ...func(*awssqs.Options)) (*awssqs.ChangeMessageVisibilityOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.extensions++
	return &awssqs.ChangeMessageVisibilityOutput{}, f.extendErr
}

type fakeGenerator struct {
	analysis contract.RequirementsAnalysisOutput
	err      error
	calls    int
	block    bool
}

func (g *fakeGenerator) AnalyzeRequirements(ctx context.Context, _ contract.RequirementsAnalysisInput) (contract.RequirementsAnalysisOutput, error) {
	g.calls++
	if g.block {
		<-ctx.Done()
		return contract.RequirementsAnalysisOutput{}, ctx.Err()
	}
	return g.analysis, g.err
}

func (g *fakeGenerator) GenerateArchitecture(context.Context, contract.ArchitectureInput) (contract.ArchitectureOutput, error) {
	return contract.ArchitectureOutput{}, errors.New("not used")
}

func (g *fakeGenerator) GenerateLessonPlan(context.Context, contract.LessonPlanInput) (contract.LessonPlanOutput, error) {
	return contract.LessonPlanOutput{}, errors.New("not used")
}

func (g *fakeGenerator) GenerateLessonContent(context.Context, contract.LessonContentInput) (contract.LessonContentOutput, error) {
	return contract.LessonContentOutput{}, errors.New("not used")
}

// providerError has the same contract as the OpenAI adapter's classified
// errors (ErrorCode and Retryable), which the worker reads through interfaces.
type providerError struct {
	code      string
	retryable bool
}

func (e providerError) Error() string     { return "provider failed (" + e.code + ")" }
func (e providerError) ErrorCode() string { return e.code }
func (e providerError) Retryable() bool   { return e.retryable }

func newTestWorker(client *fakeSQS, generator contract.CourseAIGenerator) *ResultWorker {
	return &ResultWorker{
		commands:    &Broker{client: client, queueURL: aws.String(testCommandQueue), visibility: 60},
		resultQueue: testResultQueue,
		generator:   generator,
		config: config.WorkerConfig{
			Concurrency: 1, PollInterval: time.Millisecond, LeaseDuration: time.Minute,
			HeartbeatInterval: time.Hour, JobTimeout: 5 * time.Second, CleanupTimeout: time.Second,
			PublishTimeout: 20 * time.Millisecond,
		},
		logger: slog.New(slog.DiscardHandler),
	}
}

func analysisCommand(t *testing.T) (command, sqstypes.Message) {
	t.Helper()
	cmd := command{Version: resultProtocolVersion, JobID: uuid.New(), RequestID: uuid.New(),
		Kind: job.KindAnalysis, DispatchSeq: 3,
		Input: json.RawMessage(`{"initialUserPrompt":"Apprendre Go"}`)}
	return cmd, commandMessage(t, cmd)
}

func commandMessage(t *testing.T, cmd command) sqstypes.Message {
	t.Helper()
	body, err := json.Marshal(cmd)
	if err != nil {
		t.Fatalf("marshal command: %v", err)
	}
	return sqstypes.Message{Body: aws.String(string(body)), ReceiptHandle: aws.String("receipt-1"),
		MessageId: aws.String("message-1")}
}

func publishedResult(t *testing.T, client *fakeSQS) computationResult {
	t.Helper()
	if len(client.sent) != 1 {
		t.Fatalf("published %d results, want 1", len(client.sent))
	}
	if got := aws.ToString(client.sent[0].QueueUrl); got != testResultQueue {
		t.Fatalf("result queue = %q, want %q", got, testResultQueue)
	}
	var result computationResult
	if err := json.Unmarshal([]byte(aws.ToString(client.sent[0].MessageBody)), &result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	return result
}

// Without a job to answer for, the worker leaves the command to SQS, which
// redelivers it and then moves it to the dead-letter queue.
func TestUnreadableCommandIsNeitherAcknowledgedNorAnswered(t *testing.T) {
	for name, body := range map[string]string{
		"invalid JSON":     `{not json`,
		"missing job":      `{"version":2,"requestId":"` + uuid.NewString() + `","kind":"analysis","dispatchSeq":1}`,
		"invalid sequence": `{"version":2,"jobId":"` + uuid.NewString() + `","requestId":"` + uuid.NewString() + `","kind":"analysis","dispatchSeq":0}`,
	} {
		t.Run(name, func(t *testing.T) {
			client, generator := &fakeSQS{}, &fakeGenerator{}
			newTestWorker(client, generator).process(context.Background(),
				sqstypes.Message{Body: aws.String(body), ReceiptHandle: aws.String("receipt-1")})
			if len(client.calls) != 0 || generator.calls != 0 {
				t.Fatalf("calls = %v, generator calls = %d, want none", client.calls, generator.calls)
			}
		})
	}
}

func TestGeneratorErrorPublishesAFailedResultThenAcknowledges(t *testing.T) {
	for _, tt := range []struct {
		name      string
		err       error
		code      string
		retryable bool
	}{
		{"OpenAI rate limit (429)", providerError{"rate_limit_exceeded", true}, "rate_limit_exceeded", true},
		{"OpenAI server error (500)", providerError{"openai_http_500", true}, "openai_http_500", true},
		{"OpenAI invalid key (401)", providerError{"invalid_api_key", false}, "invalid_api_key", false},
		{"wrapped provider error", errors.Join(errors.New("analysis"), providerError{"rate_limit_exceeded", true}), "rate_limit_exceeded", true},
		{"job deadline", context.DeadlineExceeded, "deadline_exceeded", true},
		{"untyped error", errors.New("boom"), "operation_failed", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeSQS{}
			cmd, message := analysisCommand(t)
			newTestWorker(client, &fakeGenerator{err: tt.err}).process(context.Background(), message)

			result := publishedResult(t, client)
			if result.Status != "failed" || result.ErrorCode != tt.code || result.Retryable != tt.retryable || result.Output != nil {
				t.Fatalf("result = %+v, want failed/%s/retryable=%t without output", result, tt.code, tt.retryable)
			}
			if result.JobID != cmd.JobID || result.RequestID != cmd.RequestID || result.DispatchSeq != cmd.DispatchSeq ||
				result.Kind != cmd.Kind || result.Version != resultProtocolVersion {
				t.Fatalf("result identity = %+v, want the command identity %+v", result, cmd)
			}
			if want := []string{"send", "delete"}; !equal(client.calls, want) {
				t.Fatalf("calls = %v, want %v", client.calls, want)
			}
		})
	}
}

func TestSuccessPublishesTheResultThenAcknowledges(t *testing.T) {
	client := &fakeSQS{}
	cmd, message := analysisCommand(t)
	generator := &fakeGenerator{analysis: contract.RequirementsAnalysisOutput{
		Decision: requirements.AnalysisDecision("out_of_scope"), PromptVersion: "test", Raw: json.RawMessage(`{}`)}}

	newTestWorker(client, generator).process(context.Background(), message)

	result := publishedResult(t, client)
	if result.Status != "success" || result.ErrorCode != "" || result.Retryable || result.DispatchSeq != cmd.DispatchSeq {
		t.Fatalf("result = %+v, want a success for dispatch %d", result, cmd.DispatchSeq)
	}
	output, ok := result.Output.(map[string]any)
	if !ok || output["decision"] != "out_of_scope" || output["promptVersion"] != "test" {
		t.Fatalf("output = %#v, want the generator output", result.Output)
	}
	if want := []string{"send", "delete"}; !equal(client.calls, want) {
		t.Fatalf("calls = %v, want %v", client.calls, want)
	}
	if len(client.deleted) != 1 || client.deleted[0] != "receipt-1" {
		t.Fatalf("deleted = %v, want [receipt-1]", client.deleted)
	}
}

func TestFailedResultPublicationDoesNotAcknowledge(t *testing.T) {
	client := &fakeSQS{sendErr: errors.New("SQS unavailable")}
	_, message := analysisCommand(t)

	newTestWorker(client, &fakeGenerator{}).process(context.Background(), message)

	if len(client.calls) < 2 {
		t.Fatalf("calls = %v, want the publication to be retried", client.calls)
	}
	for _, call := range client.calls {
		if call != "send" {
			t.Fatalf("calls = %v, want sends only", client.calls)
		}
	}
}

func TestPublicationIsRetriedWithoutComputingAgain(t *testing.T) {
	client, generator := &fakeSQS{sendFailures: 2}, &fakeGenerator{}
	_, message := analysisCommand(t)

	newTestWorker(client, generator).process(context.Background(), message)

	if want := []string{"send", "send", "send", "delete"}; !equal(client.calls, want) || generator.calls != 1 {
		t.Fatalf("calls = %v, generator calls = %d, want %v and 1", client.calls, generator.calls, want)
	}
}

func TestVisibilityIsExtendedWhileThePublicationIsRetried(t *testing.T) {
	client := &fakeSQS{sendErr: errors.New("SQS unavailable"), extendErr: errors.New("SQS unavailable")}
	_, message := analysisCommand(t)
	worker := newTestWorker(client, &fakeGenerator{})
	var logs bytes.Buffer
	worker.logger = slog.New(slog.NewTextHandler(&logs, nil))
	worker.config.HeartbeatInterval, worker.config.PublishTimeout = 5*time.Millisecond, 100*time.Millisecond

	worker.process(context.Background(), message)

	if client.extensions == 0 || !strings.Contains(logs.String(), "cannot extend generation command visibility") {
		t.Fatalf("extensions = %d, logs = %s", client.extensions, logs.String())
	}
}

func TestExpiredCommandIsAcknowledgedWithoutComputing(t *testing.T) {
	client, generator := &fakeSQS{}, &fakeGenerator{}
	cmd, _ := analysisCommand(t)
	cmd.ExpiresAt = time.Now().Add(-time.Second)

	newTestWorker(client, generator).process(context.Background(), commandMessage(t, cmd))

	if want := []string{"delete"}; !equal(client.calls, want) || generator.calls != 0 {
		t.Fatalf("calls = %v, generator calls = %d, want %v and 0", client.calls, generator.calls, want)
	}
}

func TestComputationStopsWhenTheCommandExpires(t *testing.T) {
	client := &fakeSQS{}
	cmd, _ := analysisCommand(t)
	cmd.ExpiresAt = time.Now().Add(100 * time.Millisecond)

	newTestWorker(client, &fakeGenerator{block: true}).process(context.Background(), commandMessage(t, cmd))

	if result := publishedResult(t, client); result.ErrorCode != "deadline_exceeded" || !result.Retryable {
		t.Fatalf("result = %+v, want a retryable deadline_exceeded", result)
	}
}

func TestUnsupportedVersionPublishesAFailedResult(t *testing.T) {
	client, generator := &fakeSQS{}, &fakeGenerator{}
	cmd, _ := analysisCommand(t)
	cmd.Version = 1

	newTestWorker(client, generator).process(context.Background(), commandMessage(t, cmd))

	result := publishedResult(t, client)
	if result.Status != "failed" || result.ErrorCode != "invalid_command" || result.Retryable || result.JobID != cmd.JobID {
		t.Fatalf("result = %+v, want a terminal invalid_command", result)
	}
	if want := []string{"send", "delete"}; !equal(client.calls, want) || generator.calls != 0 {
		t.Fatalf("calls = %v, generator calls = %d, want %v and 0", client.calls, generator.calls, want)
	}
}

func equal(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
