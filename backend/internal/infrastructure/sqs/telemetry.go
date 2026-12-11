package sqs

import (
	"context"
	"errors"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/smithy-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

var operationDuration = observability.DurationHistogram(otel.Meter("courseai.sqs"), "messaging.client.operation.duration")

func (b *Broker) observe(ctx context.Context, operation, operationType string, kind trace.SpanKind) (context.Context, func(error)) {
	started := time.Now()
	queue := path.Base(strings.TrimRight(aws.ToString(b.queueURL), "/"))
	attrs := []attribute.KeyValue{
		attribute.String("messaging.system.name", "aws.sqs"),
		attribute.String("messaging.destination.name", queue),
		attribute.String("messaging.operation.name", operation),
		attribute.String("messaging.operation.type", operationType),
	}
	ctx, span := otel.Tracer("courseai.sqs").Start(ctx, operation+" "+queue,
		trace.WithSpanKind(kind), trace.WithAttributes(attrs...))
	return ctx, func(err error) {
		if code := diagnostic.Code(err); code != "" {
			observability.MarkError(span, code)
			attrs = append(attrs, attribute.String("error.type", code))
		}
		operationDuration.Record(ctx, observability.SecondsSince(started), metric.WithAttributes(attrs...))
		span.End()
	}
}

type requestError struct {
	cause error
	code  string
}

func (e requestError) Error() string     { return "SQS request failed (" + e.code + ")" }
func (e requestError) ErrorCode() string { return e.code }
func (e requestError) Unwrap() error     { return e.cause }

func classifyRequestError(err error) error {
	if err == nil {
		return nil
	}
	code := diagnostic.Code(err)
	var apiError smithy.APIError
	if errors.As(err, &apiError) {
		switch apiError.ErrorCode() {
		case "AccessDenied", "AccessDeniedException":
			code = "sqs_access_denied"
		case "QueueDoesNotExist", "AWS.SimpleQueueService.NonExistentQueue":
			code = "sqs_queue_not_found"
		case "RequestThrottled", "ThrottlingException":
			code = "sqs_throttled"
		}
	}
	var responseError interface{ HTTPStatusCode() int }
	if code == "operation_failed" && errors.As(err, &responseError) {
		code = "sqs_http_" + strconv.Itoa(responseError.HTTPStatusCode())
	}
	return requestError{cause: err, code: code}
}
