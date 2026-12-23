package sqs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

const resultProtocolVersion = 2
const maxPayloadSize = 256 * 1024
const maxPublishDelay = 15 * time.Second

var errUnsupportedVersion = requestError{cause: errors.New("unsupported generation command version"), code: "invalid_command"}

type command struct {
	Version     int                      `json:"version"`
	JobID       uuid.UUID                `json:"jobId"`
	RequestID   uuid.UUID                `json:"requestId"`
	Kind        domain.GenerationJobKind `json:"kind"`
	DispatchSeq int64                    `json:"dispatchSeq"`
	// ExpiresAt is when the API stops waiting for this attempt.
	ExpiresAt time.Time       `json:"expiresAt,omitzero"`
	Input     json.RawMessage `json:"input"`
}

type computationResult struct {
	Version     int                      `json:"version"`
	JobID       uuid.UUID                `json:"jobId"`
	RequestID   uuid.UUID                `json:"requestId"`
	Kind        domain.GenerationJobKind `json:"kind"`
	DispatchSeq int64                    `json:"dispatchSeq"`
	Status      string                   `json:"status"`
	Output      any                      `json:"output,omitempty"`
	ErrorCode   string                   `json:"errorCode,omitempty"`
	Retryable   bool                     `json:"retryable"`
}

// ResultWorker computes independently of the API database.
type ResultWorker struct {
	commands    *Broker
	resultQueue string
	generator   contract.CourseAIGenerator
	config      config.WorkerConfig
	logger      *slog.Logger
}

func NewResultWorker(ctx context.Context, sqsConfig config.SQSConfig, workerConfig config.WorkerConfig,
	generator contract.CourseAIGenerator, logger *slog.Logger) (*ResultWorker, error) {
	resultConfig := sqsConfig
	resultConfig.QueueURL = sqsConfig.ResultQueueURL
	if resultConfig.QueueURL == "" || resultConfig.QueueURL == sqsConfig.QueueURL {
		return nil, errors.New("SQS commands and results require two distinct queue URLs")
	}
	if err := resultConfig.Validate(); err != nil {
		return nil, err
	}
	broker, err := New(ctx, sqsConfig, workerConfig.LeaseDuration)
	if err != nil {
		return nil, err
	}
	return &ResultWorker{commands: broker, resultQueue: resultConfig.QueueURL,
		generator: generator, config: workerConfig, logger: logger}, nil
}

func (w *ResultWorker) Run(ctx context.Context) error {
	var workers sync.WaitGroup
	for range w.config.Concurrency {
		workers.Go(func() {
			for ctx.Err() == nil {
				pollCtx, cancel := context.WithTimeout(ctx, receiveTimeout)
				input := &awssqs.ReceiveMessageInput{
					QueueUrl: w.commands.queueURL, WaitTimeSeconds: longPollSeconds,
					MaxNumberOfMessages: 1, VisibilityTimeout: w.commands.visibility,
					MessageAttributeNames: []string{observability.TraceParentKey},
				}
				output, err := w.commands.client.ReceiveMessage(pollCtx, input)
				cancel()
				if err != nil {
					if ctx.Err() == nil {
						w.logger.WarnContext(ctx, "cannot receive generation command", "error_code", diagnostic.Code(err))
					}
					timer := time.NewTimer(w.config.PollInterval)
					select {
					case <-ctx.Done():
					case <-timer.C:
					}
					timer.Stop()
					continue
				}
				for _, message := range output.Messages {
					w.process(ctx, message)
				}
			}
		})
	}
	workers.Wait()
	return nil
}

func (w *ResultWorker) process(ctx context.Context, message sqstypes.Message) {
	var cmd command
	body, receipt := aws.ToString(message.Body), aws.ToString(message.ReceiptHandle)
	if len(body) > maxPayloadSize || receipt == "" || json.Unmarshal([]byte(body), &cmd) != nil ||
		cmd.JobID == uuid.Nil || cmd.RequestID == uuid.Nil || cmd.DispatchSeq < 1 {
		// No job to answer for: SQS redelivers the message, then moves it to the dead-letter queue.
		w.logger.WarnContext(ctx, "invalid generation command")
		return
	}
	if !cmd.ExpiresAt.IsZero() && !time.Now().Before(cmd.ExpiresAt) {
		w.logger.WarnContext(ctx, "expired generation command dropped", "job_id", cmd.JobID, "dispatch_seq", cmd.DispatchSeq)
		w.acknowledge(ctx, receipt)
		return
	}
	parent := aws.ToString(message.MessageAttributes[observability.TraceParentKey].StringValue)
	ctx, span := otel.Tracer("courseai.sqs").Start(ctx, "compute generation result",
		trace.WithSpanKind(trace.SpanKindConsumer), observability.OriginLinks(parent))
	defer span.End()

	stopHeartbeat := w.keepInvisible(ctx, receipt)
	defer stopHeartbeat()
	var output any
	var workErr error
	if cmd.Version == resultProtocolVersion {
		output, workErr = w.computeInTime(ctx, cmd)
	} else {
		workErr = errUnsupportedVersion
	}
	if ctx.Err() != nil {
		return
	}
	result := computationResult{Version: resultProtocolVersion, JobID: cmd.JobID, RequestID: cmd.RequestID,
		DispatchSeq: cmd.DispatchSeq, Kind: cmd.Kind, Status: "success", Output: output}
	if workErr != nil {
		result.Status, result.Output, result.ErrorCode = "failed", nil, diagnostic.Code(workErr)
		var retryable interface{ Retryable() bool }
		result.Retryable = errors.Is(workErr, context.DeadlineExceeded) ||
			(errors.As(workErr, &retryable) && retryable.Retryable())
	}
	encoded, err := json.Marshal(result)
	if err != nil || len(encoded) > maxPayloadSize {
		result.Status, result.Output, result.ErrorCode, result.Retryable = "failed", nil, "result_too_large", false
		encoded, err = json.Marshal(result)
		if err != nil {
			return
		}
	}
	input := &awssqs.SendMessageInput{QueueUrl: aws.String(w.resultQueue), MessageBody: aws.String(string(encoded))}
	if parent := observability.TraceParent(ctx); parent != "" {
		input.MessageAttributes = map[string]sqstypes.MessageAttributeValue{
			observability.TraceParentKey: {DataType: aws.String("String"), StringValue: aws.String(parent)},
		}
	}
	if err := w.publish(ctx, input); err != nil {
		w.logger.WarnContext(ctx, "cannot publish generation result", "job_id", cmd.JobID, "error_code", diagnostic.Code(err))
		return
	}
	stopHeartbeat()
	w.acknowledge(ctx, receipt)
}

// keepInvisible extends the visibility of a command until the returned function is called, so that no other
// consumer computes it meanwhile.
func (w *ResultWorker) keepInvisible(ctx context.Context, receipt string) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(w.config.HeartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				changeCtx, stopChange := context.WithTimeout(ctx, w.config.CleanupTimeout)
				err := w.commands.Defer(changeCtx, receipt, w.config.LeaseDuration)
				stopChange()
				if err != nil && ctx.Err() == nil {
					w.logger.WarnContext(ctx, "cannot extend generation command visibility", "error_code", diagnostic.Code(err))
				}
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

// publish retries for up to PublishTimeout: losing the result means paying for the computation again. An attempt
// already started survives a shutdown, within CleanupTimeout.
func (w *ResultWorker) publish(ctx context.Context, input *awssqs.SendMessageInput) error {
	deadline := time.Now().Add(w.config.PublishTimeout)
	for delay := w.config.PollInterval; ; delay = min(2*delay, maxPublishDelay) {
		sendCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), w.config.CleanupTimeout)
		_, err := w.commands.client.SendMessage(sendCtx, input)
		stop()
		if err == nil {
			return nil
		}
		if time.Now().Add(delay).After(deadline) {
			return err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return err
		case <-timer.C:
		}
	}
}

func (w *ResultWorker) acknowledge(ctx context.Context, receipt string) {
	ackCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), w.config.CleanupTimeout)
	defer stop()
	if err := w.commands.Acknowledge(ackCtx, receipt); err != nil {
		w.logger.WarnContext(ctx, "cannot acknowledge generation command", "error_code", diagnostic.Code(err))
	}
}

// computeInTime stops at the job timeout, or earlier when the API gives up on this attempt.
func (w *ResultWorker) computeInTime(ctx context.Context, cmd command) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, w.config.JobTimeout)
	defer cancel()
	if !cmd.ExpiresAt.IsZero() {
		var stop context.CancelFunc
		ctx, stop = context.WithDeadline(ctx, cmd.ExpiresAt)
		defer stop()
	}
	return w.compute(ctx, cmd)
}

func (w *ResultWorker) compute(ctx context.Context, cmd command) (any, error) {
	switch cmd.Kind {
	case domain.GenerationJobKindAnalysis:
		var input contract.RequirementsAnalysisInput
		if err := json.Unmarshal(cmd.Input, &input); err != nil {
			return nil, err
		}
		output, err := w.generator.AnalyzeRequirements(ctx, input)
		return output, err
	case domain.GenerationJobKindArchitecture:
		var input contract.ArchitectureInput
		if err := json.Unmarshal(cmd.Input, &input); err != nil {
			return nil, err
		}
		if input.RequestID != cmd.RequestID {
			return nil, errors.New("architecture command request identity mismatch")
		}
		output, err := w.generator.GenerateArchitecture(ctx, input)
		return output, err
	case domain.GenerationJobKindLessonPlan:
		var input contract.LessonPlanInput
		if err := json.Unmarshal(cmd.Input, &input); err != nil {
			return nil, err
		}
		output, err := w.generator.GenerateLessonPlan(ctx, input)
		return output, err
	case domain.GenerationJobKindLessonContent:
		var input contract.LessonContentInput
		if err := json.Unmarshal(cmd.Input, &input); err != nil {
			return nil, err
		}
		output, err := w.generator.GenerateLessonContent(ctx, input)
		return output, err
	default:
		return nil, errors.New("unsupported generation command kind")
	}
}
