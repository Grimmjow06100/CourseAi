package sqs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	wireVersion     = 1
	maxMessageBytes = 256
	longPollSeconds = 20
	receiveTimeout  = 25 * time.Second
	maxVisibility   = 12 * time.Hour
)

type client interface {
	SendMessage(context.Context, *awssqs.SendMessageInput, ...func(*awssqs.Options)) (*awssqs.SendMessageOutput, error)
	ReceiveMessage(context.Context, *awssqs.ReceiveMessageInput, ...func(*awssqs.Options)) (*awssqs.ReceiveMessageOutput, error)
	DeleteMessage(context.Context, *awssqs.DeleteMessageInput, ...func(*awssqs.Options)) (*awssqs.DeleteMessageOutput, error)
	ChangeMessageVisibility(context.Context, *awssqs.ChangeMessageVisibilityInput, ...func(*awssqs.Options)) (*awssqs.ChangeMessageVisibilityOutput, error)
}

type Broker struct {
	client     client
	queueURL   *string
	visibility int32
}

var _ contract.JobBroker = (*Broker)(nil)

type envelope struct {
	Version     int       `json:"version"`
	JobID       uuid.UUID `json:"jobId"`
	DispatchSeq int64     `json:"dispatchSeq"`
}

func New(ctx context.Context, cfg config.SQSConfig, visibility time.Duration) (*Broker, error) {
	if cfg.Transport != config.TransportSQS {
		return nil, errors.New("SQS broker requires the sqs transport")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	var sdkConfig aws.Config
	var err error
	if cfg.Endpoint != "" {
		sdkConfig, err = emulatorConfig(ctx, cfg)
	} else {
		sdkConfig, err = awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.Region))
	}
	if err != nil {
		return nil, fmt.Errorf("configure SQS: %w", err)
	}
	sdkClient := awssqs.NewFromConfig(sdkConfig, func(options *awssqs.Options) {
		// Only the explicitly validated local origin may override the AWS endpoint.
		options.BaseEndpoint = nil
		if cfg.Endpoint != "" {
			options.BaseEndpoint = aws.String(cfg.Endpoint)
		}
	})
	return &Broker{client: sdkClient, queueURL: aws.String(cfg.QueueURL), visibility: visibilitySeconds(visibility)}, nil
}

func emulatorConfig(ctx context.Context, cfg config.SQSConfig) (aws.Config, error) {
	ca, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return aws.Config{}, fmt.Errorf("read emulator CA: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return aws.Config{}, errors.New("emulator CA file contains no PEM certificates")
	}

	// With authentication disabled, the emulator accepts a synthetic key pair.
	identity := aws.Credentials{AccessKeyID: "test", SecretAccessKey: "test"}
	if cfg.CredentialsFile != "" {
		shared, err := awsconfig.LoadSharedConfigProfile(ctx, "default", func(o *awsconfig.LoadSharedConfigOptions) {
			o.ConfigFiles = []string{}
			o.CredentialsFiles = []string{cfg.CredentialsFile}
		})
		if err != nil || !shared.Credentials.HasKeys() {
			return aws.Config{}, errors.New("emulator credentials file must contain the emulator keys in [default]")
		}
		identity = shared.Credentials
	}
	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return aws.Config{
		Region:      cfg.Region,
		Credentials: credentials.NewStaticCredentialsProvider(identity.AccessKeyID, identity.SecretAccessKey, identity.SessionToken),
		HTTPClient:  httpClient,
	}, nil
}

func (b *Broker) Publish(ctx context.Context, delivery contract.JobDelivery) (err error) {
	if delivery.JobID == uuid.Nil || delivery.DispatchSeq <= 0 {
		return errors.New("cannot publish an invalid generation delivery")
	}
	body, err := json.Marshal(envelope{Version: wireVersion, JobID: delivery.JobID, DispatchSeq: delivery.DispatchSeq})
	if err != nil {
		return err
	}
	ctx, finish := b.observe(ctx, "send", "send", trace.SpanKindProducer)
	defer func() { finish(err) }()
	input := &awssqs.SendMessageInput{QueueUrl: b.queueURL, MessageBody: aws.String(string(body))}
	if parent := observability.TraceParent(ctx); parent != "" {
		input.MessageAttributes = map[string]sqstypes.MessageAttributeValue{
			observability.TraceParentKey: {DataType: aws.String("String"), StringValue: aws.String(parent)},
		}
	}
	sent, err := b.client.SendMessage(ctx, input)
	if sent != nil && sent.MessageId != nil {
		trace.SpanFromContext(ctx).SetAttributes(attribute.String("messaging.message.id", *sent.MessageId))
	}
	return classifyRequestError(err)
}

func (b *Broker) Receive(ctx context.Context) (_ *contract.JobMessage, err error) {
	ctx, cancel := context.WithTimeout(ctx, receiveTimeout)
	defer cancel()
	ctx, finish := b.observe(ctx, "receive", "receive", trace.SpanKindClient)
	defer func() { finish(err) }()
	result, err := b.client.ReceiveMessage(ctx, &awssqs.ReceiveMessageInput{
		QueueUrl:                    b.queueURL,
		MaxNumberOfMessages:         1,
		VisibilityTimeout:           b.visibility,
		WaitTimeSeconds:             longPollSeconds,
		MessageAttributeNames:       []string{observability.TraceParentKey},
		MessageSystemAttributeNames: []sqstypes.MessageSystemAttributeName{sqstypes.MessageSystemAttributeNameApproximateReceiveCount},
	})
	if err != nil || len(result.Messages) == 0 {
		return nil, classifyRequestError(err)
	}
	message := result.Messages[0]
	receipt := aws.ToString(message.ReceiptHandle)
	if receipt == "" {
		return nil, errors.New("SQS message has no receipt handle")
	}
	delivery, valid := decodeDelivery(aws.ToString(message.Body))
	parent := aws.ToString(message.MessageAttributes[observability.TraceParentKey].StringValue)
	if sc := observability.ParseTraceParent(parent); sc.IsValid() {
		trace.SpanFromContext(ctx).AddLink(trace.Link{SpanContext: sc})
	} else {
		parent = ""
	}
	receiveCount, _ := strconv.Atoi(message.Attributes[string(sqstypes.MessageSystemAttributeNameApproximateReceiveCount)])
	return &contract.JobMessage{Delivery: delivery, Receipt: receipt, Invalid: !valid, TraceParent: parent, ReceiveCount: receiveCount}, nil
}

func decodeDelivery(body string) (contract.JobDelivery, bool) {
	if len(body) > maxMessageBytes {
		return contract.JobDelivery{}, false
	}
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.DisallowUnknownFields()
	var wire envelope
	if err := decoder.Decode(&wire); err != nil || wire.Version != wireVersion ||
		wire.JobID == uuid.Nil || wire.DispatchSeq <= 0 {
		return contract.JobDelivery{}, false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return contract.JobDelivery{}, false
	}
	return contract.JobDelivery{JobID: wire.JobID, DispatchSeq: wire.DispatchSeq}, true
}

func (b *Broker) Acknowledge(ctx context.Context, receipt string) (err error) {
	ctx, finish := b.observe(ctx, "ack", "settle", trace.SpanKindClient)
	defer func() { finish(err) }()
	_, err = b.client.DeleteMessage(ctx, &awssqs.DeleteMessageInput{QueueUrl: b.queueURL, ReceiptHandle: aws.String(receipt)})
	return classifyRequestError(err)
}

func (b *Broker) Defer(ctx context.Context, receipt string, delay time.Duration) (err error) {
	ctx, finish := b.observe(ctx, "change_visibility", "settle", trace.SpanKindClient)
	defer func() { finish(err) }()
	_, err = b.client.ChangeMessageVisibility(ctx, &awssqs.ChangeMessageVisibilityInput{
		QueueUrl:          b.queueURL,
		ReceiptHandle:     aws.String(receipt),
		VisibilityTimeout: visibilitySeconds(delay),
	})
	return classifyRequestError(err)
}

func visibilitySeconds(value time.Duration) int32 {
	bounded := min(max(value, 0), maxVisibility)
	return int32((bounded + time.Second - 1) / time.Second)
}
