package observability

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const TraceParentKey = "traceparent"

// TraceParent serializes the operation's context without baggage or tracestate.
func TraceParent(ctx context.Context) string {
	carrier := propagation.MapCarrier{}
	(propagation.TraceContext{}).Inject(ctx, carrier)
	return carrier[TraceParentKey]
}

func ParseTraceParent(value string) trace.SpanContext {
	if len(value) != 55 {
		return trace.SpanContext{}
	}
	ctx := (propagation.TraceContext{}).Extract(context.Background(), propagation.MapCarrier{TraceParentKey: value})
	return trace.SpanContextFromContext(ctx)
}

// OriginLinks keeps a new attempt independent of the lifetime of its origins.
func OriginLinks(parents ...string) trace.SpanStartOption {
	links := make([]trace.Link, 0, len(parents))
	for _, value := range parents {
		if parent := ParseTraceParent(value); parent.IsValid() {
			links = append(links, trace.Link{SpanContext: parent})
		}
	}
	return trace.WithLinks(links...)
}

func MarkError(span trace.Span, code string) {
	if code != "" {
		span.SetAttributes(attribute.String("error.type", code))
		span.SetStatus(codes.Error, code)
	}
}

func DurationHistogram(meter metric.Meter, name string) metric.Float64Histogram {
	value, err := meter.Float64Histogram(name, metric.WithUnit("s"))
	if err != nil {
		otel.Handle(err)
	}
	return value
}

func SecondsSince(start time.Time) float64 {
	return max(time.Since(start).Seconds(), 0)
}
