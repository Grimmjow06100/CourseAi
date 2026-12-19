package sqs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/config"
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

type command struct {
	Version     int                      `json:"version"`
	JobID       uuid.UUID                `json:"jobId"`
	RequestID   uuid.UUID                `json:"requestId"`
	Kind        domain.GenerationJobKind `json:"kind"`
	DispatchSeq int64                    `json:"dispatchSeq"`
	Input       json.RawMessage          `json:"input"`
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
		cmd.Version != resultProtocolVersion || cmd.JobID == uuid.Nil || cmd.RequestID == uuid.Nil || cmd.DispatchSeq < 1 {
		w.logger.WarnContext(ctx, "invalid generation command")
		return
	}
	parent := aws.ToString(message.MessageAttributes[observability.TraceParentKey].StringValue)
	ctx, span := otel.Tracer("courseai.sqs").Start(ctx, "compute generation result",
		trace.WithSpanKind(trace.SpanKindConsumer), observability.OriginLinks(parent))
	defer span.End()

	jobCtx, cancel := context.WithTimeout(ctx, w.config.JobTimeout)
	defer cancel()
	visibilityDone := make(chan struct{})
	go func() {
		defer close(visibilityDone)
		ticker := time.NewTicker(w.config.HeartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-jobCtx.Done():
				return
			case <-ticker.C:
				changeCtx, stop := context.WithTimeout(jobCtx, w.config.CleanupTimeout)
				_ = w.commands.Defer(changeCtx, receipt, w.config.LeaseDuration)
				stop()
			}
		}
	}()
	output, workErr := w.compute(jobCtx, cmd)
	cancel()
	<-visibilityDone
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
	publishCtx, stop := context.WithTimeout(ctx, w.config.CleanupTimeout)
	defer stop()
	input := &awssqs.SendMessageInput{QueueUrl: aws.String(w.resultQueue), MessageBody: aws.String(string(encoded))}
	if parent := observability.TraceParent(ctx); parent != "" {
		input.MessageAttributes = map[string]sqstypes.MessageAttributeValue{
			observability.TraceParentKey: {DataType: aws.String("String"), StringValue: aws.String(parent)},
		}
	}
	if _, err := w.commands.client.SendMessage(publishCtx, input); err != nil {
		w.logger.WarnContext(ctx, "cannot publish generation result", "error_code", diagnostic.Code(err))
		return
	}
	ackCtx, stopAck := context.WithTimeout(ctx, w.config.CleanupTimeout)
	defer stopAck()
	if err := w.commands.Acknowledge(ackCtx, receipt); err != nil {
		w.logger.WarnContext(ctx, "cannot acknowledge generation command", "error_code", diagnostic.Code(err))
	}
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
