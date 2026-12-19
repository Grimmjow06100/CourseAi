package sqs

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

func TestBrokerCarriesTraceInAnSQSAttribute(t *testing.T) {
	const traceParent = "00-939e453687e14806a17b1b2d8d27b889-07feda98fb11c611-01"
	ctx := trace.ContextWithSpanContext(t.Context(), observability.ParseTraceParent(traceParent))
	store := &traceMessageClient{}
	broker := &Broker{client: store, queueURL: aws.String("https://sqs.example.test/000000000000/jobs")}
	delivery := contract.JobDelivery{JobID: uuid.New(), DispatchSeq: 4}
	if err := broker.Publish(ctx, delivery); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(aws.ToString(store.sent.MessageBody), "trace") {
		t.Fatal("trace metadata entered the delivery body")
	}
	message, err := broker.Receive(t.Context())
	if err != nil || message == nil || message.Invalid || message.Delivery != delivery || message.TraceParent != traceParent || message.ReceiveCount != 2 {
		t.Fatalf("unexpected received message: %+v, %v", message, err)
	}
	delete(store.sent.MessageAttributes, observability.TraceParentKey)
	message, err = broker.Receive(t.Context())
	if err != nil || message == nil || message.Invalid || message.TraceParent != "" || message.Delivery != delivery {
		t.Fatalf("older messages must remain readable: %+v, %v", message, err)
	}
}

type traceMessageClient struct {
	client
	sent *awssqs.SendMessageInput
}

func (c *traceMessageClient) SendMessage(_ context.Context, input *awssqs.SendMessageInput, _ ...func(*awssqs.Options)) (*awssqs.SendMessageOutput, error) {
	c.sent = input
	return &awssqs.SendMessageOutput{}, nil
}

func (c *traceMessageClient) ReceiveMessage(_ context.Context, input *awssqs.ReceiveMessageInput, _ ...func(*awssqs.Options)) (*awssqs.ReceiveMessageOutput, error) {
	message := sqstypes.Message{Body: c.sent.MessageBody, ReceiptHandle: aws.String("test-receipt")}
	for _, name := range input.MessageAttributeNames {
		if value, ok := c.sent.MessageAttributes[name]; ok {
			message.MessageAttributes = map[string]sqstypes.MessageAttributeValue{name: value}
		}
	}
	for _, name := range input.MessageSystemAttributeNames {
		if name == sqstypes.MessageSystemAttributeNameApproximateReceiveCount {
			message.Attributes = map[string]string{string(name): "2"}
		}
	}
	return &awssqs.ReceiveMessageOutput{Messages: []sqstypes.Message{message}}, nil
}

func TestDecodeDelivery(t *testing.T) {
	validID := "9cb7ffed-ac98-42cd-9bb9-74a0322a0a9e"
	good := `{"version":1,"jobId":"` + validID + `","dispatchSeq":2}`
	delivery, valid := decodeDelivery(good)
	if !valid || delivery.JobID != uuid.MustParse(validID) || delivery.DispatchSeq != 2 {
		t.Fatalf("valid delivery = %+v, %v", delivery, valid)
	}
	for _, body := range []string{
		`{}`,
		strings.Replace(good, `"version":1`, `"version":2`, 1),
		strings.Replace(good, `"dispatchSeq":2`, `"dispatchSeq":0`, 1),
		strings.Replace(good, validID, uuid.Nil.String(), 1),
		good + `{}`,
		strings.TrimSuffix(good, "}") + `,"prompt":"private"}`,
		strings.Repeat(" ", maxMessageBytes) + good,
	} {
		if got, valid := decodeDelivery(body); valid {
			t.Errorf("accepted an invalid delivery %+v", got)
		}
	}
}

func TestVisibilitySeconds(t *testing.T) {
	for _, tt := range []struct {
		duration time.Duration
		seconds  int32
	}{{-time.Second, 0}, {0, 0}, {100 * time.Millisecond, 1}, {time.Minute, 60}, {13 * time.Hour, 43200}} {
		if got := visibilitySeconds(tt.duration); got != tt.seconds {
			t.Errorf("visibilitySeconds(%s) = %d, want %d", tt.duration, got, tt.seconds)
		}
	}
}
