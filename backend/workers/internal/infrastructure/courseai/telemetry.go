package courseai

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
)

const meterName = "courseai.inference"

var (
	validationDuration = instrument(otel.Meter(meterName).Float64Histogram("courseai.llm.output_validation.duration", metric.WithUnit("s")))
	mdxValidations     = instrument(otel.Meter(meterName).Int64Counter("courseai.lesson_mdx.validations",
		metric.WithDescription("Generated lessons by validity, before and after the normalization")))
	mdxFixes = instrument(otel.Meter(meterName).Int64Counter("courseai.lesson_mdx.normalization.fixes"))
	mdxSize  = instrument(otel.Meter(meterName).Int64Histogram("courseai.lesson_mdx.size", metric.WithUnit("{character}")))
)

func instrument[T any](value T, err error) T {
	if err != nil {
		otel.Handle(err)
	}
	return value
}

func observeOutputValidation(ctx context.Context, schema string) (context.Context, func(error)) {
	started := time.Now()
	schemaName := attribute.String("courseai.schema.name", schema)
	ctx, span := otel.Tracer(meterName).Start(ctx, "llm.validate "+schema, trace.WithAttributes(schemaName))
	return ctx, func(err error) {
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

// observeLessonMDX measures the share of valid lessons after normalization. The
// attributes are closed vocabularies: the position of the error is on the span.
func observeLessonMDX(ctx context.Context, attempt int, catalog course.MDXCatalog, raw, normalized string, fixes map[course.MDXFix]int, err error) {
	version := attribute.Int("courseai.mdx.catalog_version", catalog.Version)
	attributes := []attribute.KeyValue{version, attribute.Int("courseai.attempt", attempt)}
	var broken course.MDXErrors
	switch {
	case errors.As(err, &broken) && len(broken) > 0:
		first := broken[0]
		attributes = append(attributes, attribute.String("outcome", "invalid"), attribute.String("courseai.mdx.rule", string(first.Rule)))
		trace.SpanFromContext(ctx).SetAttributes(attribute.String("courseai.mdx.rule", string(first.Rule)),
			attribute.Int("courseai.mdx.line", first.Line), attribute.Int("courseai.mdx.column", first.Column))
	case course.ValidateLessonMDX(raw, catalog) == nil:
		attributes = append(attributes, attribute.String("outcome", "valid_raw"))
	default:
		attributes = append(attributes, attribute.String("outcome", "valid_normalized"))
	}
	mdxValidations.Add(ctx, 1, metric.WithAttributes(attributes...))
	mdxSize.Record(ctx, int64(utf8.RuneCountInString(normalized)), metric.WithAttributes(version))
	for kind, count := range fixes {
		mdxFixes.Add(ctx, int64(count), metric.WithAttributes(attribute.String("kind", string(kind))))
	}
}
