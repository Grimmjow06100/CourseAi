package courseai

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

var validationDuration = newValidationDuration()

func newValidationDuration() metric.Float64Histogram {
	value, err := otel.Meter("courseai.inference").Float64Histogram("courseai.llm.output_validation.duration", metric.WithUnit("s"))
	if err != nil {
		otel.Handle(err)
	}
	return value
}

func observeOutputValidation(ctx context.Context, schema string) func(error) {
	started := time.Now()
	schemaName := attribute.String("courseai.schema.name", schema)
	ctx, span := otel.Tracer("courseai.inference").Start(ctx, "llm.validate "+schema, trace.WithAttributes(schemaName))
	return func(err error) {
		outcome := "success"
		if err != nil {
			outcome = "invalid_output"
			span.SetStatus(codes.Error, outcome)
			span.SetAttributes(attribute.String("error.type", outcome))
		}
		validationDuration.Record(ctx, time.Since(started).Seconds(), metric.WithAttributes(schemaName, attribute.String("outcome", outcome)))
		span.End()
	}
}
