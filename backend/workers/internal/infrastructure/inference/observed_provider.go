package inference

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type observedProvider struct {
	delegate courseai.LLMProvider
	provider string
	model    string
	duration metric.Float64Histogram
}

func Observe(delegate courseai.LLMProvider, provider, model string) courseai.LLMProvider {
	return observedProvider{
		delegate: delegate, provider: provider, model: model,
		duration: observability.DurationHistogram(otel.Meter("courseai.inference"), "courseai.llm.request.duration"),
	}
}

func (p observedProvider) GenerateStructured(ctx context.Context, request courseai.StructuredRequest) (json.RawMessage, error) {
	started := time.Now()
	dimensions := []attribute.KeyValue{
		attribute.String("gen_ai.provider.name", p.provider),
		attribute.String("gen_ai.request.model", p.model),
		attribute.String("courseai.schema.name", request.SchemaName),
	}
	kind := trace.SpanKindClient
	if p.provider == "mock" {
		kind = trace.SpanKindInternal
	}
	ctx, span := otel.Tracer("courseai.inference").Start(ctx, "llm.generate "+request.SchemaName,
		trace.WithSpanKind(kind), trace.WithAttributes(dimensions...))
	defer span.End()
	raw, err := p.delegate.GenerateStructured(ctx, request)
	if code := diagnostic.Code(err); code != "" {
		observability.MarkError(span, code)
		dimensions = append(dimensions, attribute.String("error.type", code))
	}
	p.duration.Record(ctx, observability.SecondsSince(started), metric.WithAttributes(dimensions...))
	return raw, err
}
