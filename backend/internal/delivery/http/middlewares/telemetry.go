package middlewares

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const (
	httpErrorCodeKey = "http_error_code"
	generationIDKey  = "generation_request_id"
)

func Telemetry(tracer trace.Tracer, meter metric.Meter) gin.HandlerFunc {
	duration, err := meter.Float64Histogram("http.server.request.duration", metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10))
	if err != nil {
		otel.Handle(err)
	}
	active, err := meter.Int64UpDownCounter("http.server.active_requests", metric.WithUnit("{request}"))
	if err != nil {
		otel.Handle(err)
	}
	return func(c *gin.Context) {
		start := time.Now()
		method := httpMethod(c.Request.Method)
		dimensions := []attribute.KeyValue{attribute.String("http.request.method", method)}
		spanName := method
		if route := c.FullPath(); route != "" {
			spanName += " " + route
			dimensions = append(dimensions, attribute.String("http.route", route))
		}
		// Public clients can link their trace, but cannot select our sampling decision.
		remote := (propagation.TraceContext{}).Extract(c.Request.Context(), propagation.MapCarrier{"traceparent": c.GetHeader("Traceparent")})
		ctx, span := tracer.Start(c.Request.Context(), spanName, trace.WithNewRoot(), trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(dimensions...), trace.WithLinks(trace.Link{SpanContext: trace.SpanContextFromContext(remote)}))
		defer span.End()
		c.Request = c.Request.WithContext(ctx)
		span.SetAttributes(attribute.String("courseai.http_request_id", RequestIDFromContext(ctx)))
		active.Add(ctx, 1, metric.WithAttributes(dimensions...))
		defer active.Add(ctx, -1, metric.WithAttributes(dimensions...))

		c.Next()

		status := c.Writer.Status()
		statusAttribute := attribute.Int("http.response.status_code", status)
		span.SetAttributes(statusAttribute)
		dimensions = append(dimensions, statusAttribute)
		if status >= 500 {
			errorType := attribute.String("error.type", strconv.Itoa(status))
			span.SetAttributes(errorType)
			span.SetStatus(codes.Error, "")
			dimensions = append(dimensions, errorType)
		}
		if code := c.GetString(httpErrorCodeKey); code != "" {
			rejection := attribute.String("courseai.http_error_code", code)
			span.SetAttributes(rejection)
			dimensions = append(dimensions, rejection)
		}
		if id := generationRequestID(c); id != "" {
			span.SetAttributes(attribute.String("courseai.generation_request_id", id))
		}
		duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(dimensions...))
	}
}

func SetGenerationRequestID(c *gin.Context, id uuid.UUID) {
	c.Set(generationIDKey, id.String())
}

func generationRequestID(c *gin.Context) string {
	if id := c.GetString(generationIDKey); id != "" {
		return id
	}
	if id, err := uuid.Parse(c.Param("requestID")); err == nil {
		return id.String()
	}
	return ""
}

func httpMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodConnect, http.MethodOptions, http.MethodTrace:
		return method
	default:
		return "_OTHER"
	}
}
