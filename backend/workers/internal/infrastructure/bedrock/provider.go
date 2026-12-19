package bedrock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/correlation"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/errtrace"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/middleware"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
)

type Provider struct {
	client          *bedrockruntime.Client
	modelID         string
	maxOutputTokens int32
}

var _ courseai.LLMProvider = (*Provider)(nil)

func New(ctx context.Context, cfg config.BedrockConfig) (*Provider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	sdkConfig, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.Region))
	if err != nil {
		return nil, errors.New("load AWS configuration for Bedrock: check the AWS profile and shared configuration")
	}
	if sdkConfig.Region == "" {
		return nil, errors.New("set BEDROCK_REGION or an AWS region in the environment or profile")
	}
	client := bedrockruntime.NewFromConfig(sdkConfig, func(options *bedrockruntime.Options) {
		// Inference uses the selected AWS region, independently of local SQS endpoints.
		options.BaseEndpoint = nil
		// The durable job owns the attempt budget.
		options.Retryer = aws.NopRetryer{}
	})
	return &Provider{client: client, modelID: cfg.ModelID, maxOutputTokens: cfg.MaxOutputTokens}, nil
}

func (p *Provider) GenerateStructured(ctx context.Context, request courseai.StructuredRequest) (json.RawMessage, error) {
	if p == nil || p.client == nil {
		return nil, errtrace.Capture(errors.New("missing Bedrock client"))
	}
	schema := request.Schema
	instructions := request.Instructions
	analysis := request.SchemaName == courseai.AnalysisSchemaName
	if analysis {
		schema = analysisWireSchema(schema)
		instructions += "\n\n" + analysisNullInstructions
	}
	schemaJSON, err := json.Marshal(schema)
	if err != nil {
		return nil, errtrace.Wrap(err, "encode Bedrock output schema")
	}
	response, err := p.client.Converse(ctx, &bedrockruntime.ConverseInput{
		ModelId: aws.String(p.modelID),
		System:  []types.SystemContentBlock{&types.SystemContentBlockMemberText{Value: instructions}},
		Messages: []types.Message{{
			Role:    types.ConversationRoleUser,
			Content: []types.ContentBlock{&types.ContentBlockMemberText{Value: string(request.Input)}},
		}},
		InferenceConfig: &types.InferenceConfiguration{MaxTokens: aws.Int32(p.maxOutputTokens)},
		OutputConfig: &types.OutputConfig{TextFormat: &types.OutputFormat{
			Type: types.OutputFormatTypeJsonSchema,
			Structure: &types.OutputFormatStructureMemberJsonSchema{Value: types.JsonSchemaDefinition{
				Name:   aws.String(request.SchemaName),
				Schema: aws.String(string(schemaJSON)),
			}},
		}},
	})
	if err != nil {
		return nil, errtrace.Capture(classifyRequestError(err))
	}
	p.logResponse(ctx, request, response)
	raw, err := outputJSON(response)
	if err == nil && analysis {
		raw, err = restoreAnalysisJSON(request.Schema, raw)
	}
	return raw, errtrace.Capture(err)
}

func outputJSON(response *bedrockruntime.ConverseOutput) (json.RawMessage, error) {
	switch response.StopReason {
	case types.StopReasonEndTurn:
	case types.StopReasonContentFiltered, types.StopReasonGuardrailIntervened:
		return nil, providerError{code: "bedrock_content_blocked"}
	case types.StopReasonModelContextWindowExceeded:
		return nil, providerError{code: "bedrock_context_window_exceeded"}
	case types.StopReasonMaxTokens:
		return nil, fmt.Errorf("%w: Bedrock reached BEDROCK_MAX_OUTPUT_TOKENS", courseai.ErrInvalidModelOutput)
	default:
		return nil, fmt.Errorf("%w: Bedrock did not complete the response", courseai.ErrInvalidModelOutput)
	}
	message, ok := response.Output.(*types.ConverseOutputMemberMessage)
	if !ok {
		return nil, fmt.Errorf("%w: Bedrock returned no message", courseai.ErrInvalidModelOutput)
	}
	var text strings.Builder
	for _, block := range message.Value.Content {
		if part, ok := block.(*types.ContentBlockMemberText); ok {
			text.WriteString(part.Value)
		}
	}
	raw := json.RawMessage(strings.TrimSpace(text.String()))
	if len(raw) == 0 || raw[0] != '{' || !json.Valid(raw) {
		return nil, fmt.Errorf("%w: Bedrock returned invalid JSON object", courseai.ErrInvalidModelOutput)
	}
	return raw, nil
}

func (p *Provider) logResponse(ctx context.Context, request courseai.StructuredRequest, response *bedrockruntime.ConverseOutput) {
	requestID, _ := middleware.GetRequestIDMetadata(response.ResultMetadata)
	attributes := []any{
		"event", "bedrock_response_completed",
		"prompt", request.PromptName,
		"schema", request.SchemaName,
		"model", p.modelID,
		"aws_request_id", requestID,
		"stop_reason", string(response.StopReason),
	}
	if response.Metrics != nil {
		attributes = append(attributes, "bedrock_latency_ms", aws.ToInt64(response.Metrics.LatencyMs))
	}
	if usage := response.Usage; usage != nil {
		if usage.InputTokens != nil {
			observability.RecordTokens(ctx, "aws.bedrock", p.modelID, "input", int64(*usage.InputTokens))
		}
		if usage.OutputTokens != nil {
			observability.RecordTokens(ctx, "aws.bedrock", p.modelID, "output", int64(*usage.OutputTokens))
		}
		attributes = append(attributes,
			"input_tokens", aws.ToInt32(usage.InputTokens),
			"cached_input_tokens", aws.ToInt32(usage.CacheReadInputTokens),
			"cache_write_tokens", aws.ToInt32(usage.CacheWriteInputTokens),
			"output_tokens", aws.ToInt32(usage.OutputTokens),
			"total_tokens", aws.ToInt32(usage.TotalTokens),
		)
	}
	if job, ok := correlation.JobFromContext(ctx); ok {
		attributes = append(attributes,
			"job_id", job.JobID, "generation_request_id", job.RequestID,
			"job_kind", job.Kind, "attempt", job.Attempt,
		)
	}
	slog.InfoContext(ctx, "Bedrock response completed", attributes...)
}
