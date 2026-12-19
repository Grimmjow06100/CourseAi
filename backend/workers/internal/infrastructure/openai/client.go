package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/correlation"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/errtrace"
	openaisdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

var ErrMissingClient = errors.New("openai client is missing")

type Config struct {
	Model           string
	MaxOutputTokens int64
}

// Provider translates structured requests to the OpenAI Responses API.
type Provider struct {
	client *openaisdk.Client
	config Config
}

func NewProvider(client *openaisdk.Client, config Config) *Provider {
	return &Provider{client: client, config: config}
}

func (p *Provider) GenerateStructured(ctx context.Context, request courseai.StructuredRequest) (json.RawMessage, error) {
	if p == nil || p.client == nil {
		return nil, errtrace.Capture(ErrMissingClient)
	}
	format := responses.ResponseFormatTextConfigParamOfJSONSchema(request.SchemaName, request.Schema)
	if format.OfJSONSchema != nil {
		format.OfJSONSchema.Strict = openaisdk.Bool(true)
	}

	params := responses.ResponseNewParams{
		Model:        p.config.Model,
		Instructions: openaisdk.String(request.Instructions),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openaisdk.String(string(request.Input)),
		},
		Store: openaisdk.Bool(false),
		Text: responses.ResponseTextConfigParam{
			Format: format,
		},
		MaxOutputTokens: openaisdk.Int(p.config.MaxOutputTokens),
		PromptCacheKey:  openaisdk.String("course-ai:" + p.config.Model + ":" + request.PromptName + ":v1"),
	}

	response, err := p.client.Responses.New(ctx, params)
	if err != nil {
		return nil, errtrace.Capture(classifyProviderRequestError(err))
	}
	if response.Usage.JSON.InputTokens.Valid() {
		observability.RecordTokens(ctx, "openai", p.config.Model, "input", response.Usage.InputTokens)
	}
	if response.Usage.JSON.OutputTokens.Valid() {
		observability.RecordTokens(ctx, "openai", p.config.Model, "output", response.Usage.OutputTokens)
	}
	logArgs := []any{
		"event", "openai_response_completed",
		"prompt", request.PromptName,
		"schema", request.SchemaName,
		"model", p.config.Model,
		"response_id", response.ID,
		"input_tokens", response.Usage.InputTokens,
		"cached_input_tokens", response.Usage.InputTokensDetails.CachedTokens,
		"cache_write_tokens", response.Usage.InputTokensDetails.CacheWriteTokens,
		"output_tokens", response.Usage.OutputTokens,
		"reasoning_tokens", response.Usage.OutputTokensDetails.ReasoningTokens,
		"total_tokens", response.Usage.TotalTokens,
	}
	if job, ok := correlation.JobFromContext(ctx); ok {
		logArgs = append(logArgs,
			"job_id", job.JobID,
			"generation_request_id", job.RequestID,
			"job_kind", job.Kind,
			"attempt", job.Attempt,
		)
	}
	slog.InfoContext(ctx, "OpenAI response completed", logArgs...)

	raw, err := extractJSONPayload(response.OutputText())
	if err != nil {
		return nil, errtrace.Capture(fmt.Errorf("%w: %v", courseai.ErrInvalidModelOutput, err))
	}

	return raw, nil
}
