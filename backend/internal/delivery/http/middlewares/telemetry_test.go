package middlewares

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestTelemetryUsesRouteTemplatesAndLinksPublicTrace(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	traces := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	reader := sdkmetric.NewManualReader()
	metrics := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() {
		_ = traces.Shutdown(t.Context())
		_ = metrics.Shutdown(t.Context())
	})
	router := gin.New()
	router.Use(RequestID(), Telemetry(traces.Tracer("test.http"), metrics.Meter("test.http")), ErrorHandler())
	router.GET("/jobs/:id", func(c *gin.Context) { AbortWithError(c, contract.ErrGenerationQueueSaturated) })

	const remoteTrace = "939e453687e14806a17b1b2d8d27b889"
	request := httptest.NewRequest(http.MethodGet, "/jobs/opaque-id?payload=private-input", nil)
	request.Header.Set("Traceparent", "00-"+remoteTrace+"-07feda98fb11c611-00")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, request)
	spans := recorder.Ended()
	if w.Code != http.StatusServiceUnavailable || len(spans) != 1 {
		t.Fatalf("HTTP status %d, spans %d", w.Code, len(spans))
	}
	span := spans[0]
	if span.Name() != "GET /jobs/:id" || span.SpanKind() != trace.SpanKindServer ||
		span.Parent().IsValid() || span.SpanContext().TraceID().String() == remoteTrace ||
		len(span.Links()) != 1 || span.Links()[0].SpanContext.TraceID().String() != remoteTrace {
		t.Fatal("expected a local server root and a link to the public context")
	}
	if !slices.Contains(span.Attributes(), attribute.String("http.route", "/jobs/:id")) ||
		!slices.Contains(span.Attributes(), attribute.Int("http.response.status_code", 503)) {
		t.Fatalf("missing HTTP metadata: %v", span.Attributes())
	}
	var result metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &result); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, scope := range result.ScopeMetrics {
		for _, instrument := range scope.Metrics {
			if instrument.Name != "http.server.request.duration" {
				continue
			}
			found = true
			point := instrument.Data.(metricdata.Histogram[float64]).DataPoints[0]
			code, _ := point.Attributes.Value("courseai.http_error_code")
			if point.Count != 1 || !point.Attributes.HasValue("http.route") ||
				point.Attributes.HasValue("courseai.http_request_id") || code.AsString() != "generation_queue_saturated" {
				t.Fatal("unexpected dimensions on HTTP metrics")
			}
		}
	}
	if !found {
		t.Fatal("HTTP duration was not recorded")
	}
}
