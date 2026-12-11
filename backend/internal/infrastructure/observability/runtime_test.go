package observability

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"go.opentelemetry.io/otel"
	logspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracespb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"
)

func TestRuntimeFlushesAllSignalsWithSafeCorrelatedLogs(t *testing.T) {
	const private = "PRIVATE_PAYLOAD_FOR_REDACTION_CHECK"
	var mu sync.Mutex
	received := map[string][]byte{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read OTLP %s: %v", r.URL.Path, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		received[r.URL.Path] = body
		mu.Unlock()
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
	for _, signal := range []string{"TRACES", "METRICS", "LOGS"} {
		t.Setenv("OTEL_EXPORTER_OTLP_"+signal+"_ENDPOINT", "")
		t.Setenv("OTEL_EXPORTER_OTLP_"+signal+"_HEADERS", "")
		t.Setenv("OTEL_EXPORTER_OTLP_"+signal+"_COMPRESSION", "none")
	}
	t.Setenv("OTEL_EXPORTER_OTLP_HEADERS", "")
	t.Setenv("OTEL_EXPORTER_OTLP_COMPRESSION", "none")

	var console bytes.Buffer
	logger, shutdown, err := Start(t.Context(), "course-ai-test", config.AppConfig{Environment: "test", Version: "test-build"},
		config.TelemetryConfig{Enabled: true, LogsExporter: "otlp", TraceSampleRatio: 1}, ConsoleLogger(&console))
	if err != nil {
		t.Fatal(err)
	}
	ctx, span := otel.Tracer("courseai.test").Start(t.Context(), "verify export")
	spanContext := span.SpanContext()
	logger.With("owner_id", private).InfoContext(ctx, "correlated event",
		"event", "test_event", "job_id", "synthetic-job", "prompt_text", private, "error", errors.New(private))
	counter, err := otel.Meter("courseai.test").Int64Counter("courseai.test.operations")
	if err != nil {
		span.End()
		shutdown()
		t.Fatal(err)
	}
	counter.Add(ctx, 1)
	span.End()
	shutdown()

	mu.Lock()
	defer mu.Unlock()
	messages := map[string]proto.Message{
		"/v1/traces":  &tracespb.ExportTraceServiceRequest{},
		"/v1/metrics": &metricspb.ExportMetricsServiceRequest{},
		"/v1/logs":    &logspb.ExportLogsServiceRequest{},
	}
	for path, message := range messages {
		body := received[path]
		if len(body) == 0 || bytes.Contains(body, []byte(private)) {
			t.Fatalf("missing or unsafe signal from %s", path)
		}
		if err := proto.Unmarshal(body, message); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
	}
	logRequest := messages["/v1/logs"].(*logspb.ExportLogsServiceRequest)
	var correlated bool
	for _, resource := range logRequest.ResourceLogs {
		for _, scope := range resource.ScopeLogs {
			for _, record := range scope.LogRecords {
				traceID, spanID := spanContext.TraceID(), spanContext.SpanID()
				if record.Body.GetStringValue() == "correlated event" &&
					bytes.Equal(record.TraceId, traceID[:]) && bytes.Equal(record.SpanId, spanID[:]) {
					correlated = true
				}
			}
		}
	}
	if !correlated || bytes.Contains(console.Bytes(), []byte("correlated event")) {
		t.Fatal("expected correlated OTLP log and a console without a duplicate")
	}
}
