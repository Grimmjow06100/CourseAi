package sqs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"go.opentelemetry.io/otel/trace"
)

const (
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

func New(ctx context.Context, cfg config.SQSConfig, visibility time.Duration) (*Broker, error) {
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
