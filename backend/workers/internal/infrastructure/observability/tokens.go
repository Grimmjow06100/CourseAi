package observability

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

var tokenUsage = newTokenUsage()

func newTokenUsage() metric.Int64Histogram {
	value, err := otel.Meter("courseai.inference").Int64Histogram("gen_ai.client.token.usage", metric.WithUnit("{token}"))
	if err != nil {
		otel.Handle(err)
	}
	return value
}

func RecordTokens(ctx context.Context, provider, model, direction string, count int64) {
	if count < 0 {
		return
	}
	tokenUsage.Record(ctx, count, metric.WithAttributes(
		attribute.String("gen_ai.provider.name", provider),
		attribute.String("gen_ai.request.model", model),
		attribute.String("gen_ai.operation.name", "chat"),
		attribute.String("gen_ai.token.type", direction),
	))
	trace.SpanFromContext(ctx).SetAttributes(attribute.Int64("gen_ai.usage."+direction+"_tokens", count))
}
