package observability

import (
	"context"
	"io"
	"log/slog"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"go.opentelemetry.io/otel/trace"
)

func ConsoleLogger(output io.Writer) *slog.Logger {
	return slog.New(safeHandler{next: slog.NewJSONHandler(output, nil)})
}

type safeHandler struct{ next slog.Handler }

func (h safeHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo && h.next.Enabled(ctx, level)
}

func (h safeHandler) Handle(ctx context.Context, record slog.Record) error {
	safe := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		if attr = safeAttr(attr); attr.Key != "" {
			safe.AddAttrs(attr)
		}
		return true
	})
	if span := trace.SpanContextFromContext(ctx); span.IsValid() {
		safe.AddAttrs(slog.String("trace_id", span.TraceID().String()), slog.String("span_id", span.SpanID().String()))
	}
	return h.next.Handle(ctx, safe)
}

func (h safeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	safe := make([]slog.Attr, 0, len(attrs))
	for _, attr := range attrs {
		if attr = safeAttr(attr); attr.Key != "" {
			safe = append(safe, attr)
		}
	}
	return safeHandler{next: h.next.WithAttrs(safe)}
}

func (h safeHandler) WithGroup(name string) slog.Handler {
	return safeHandler{next: h.next.WithGroup(name)}
}

// Only application-owned metadata is carried into the two log destinations.
func safeAttr(attr slog.Attr) slog.Attr {
	switch attr.Key {
	case "error", "execution_error":
		if err, ok := attr.Value.Any().(error); ok {
			return slog.String(attr.Key, diagnostic.Code(err))
		}
	case "event", "error_code", "error_type", "component", "outcome", "reason",
		"http_request_id", "generation_request_id", "method", "http_route", "status",
		"job_id", "parent_job_id", "job_kind", "target_id", "worker_id", "job_status",
		"attempt", "max_attempts", "generation_attempt", "dispatch_seq", "publish_attempt", "priority",
		"available_at", "started_at", "claim_started_at", "locked_until", "completed_at", "finished_at",
		"duration_ms", "elapsed_ms", "queue_delay_ms", "job_timeout_ms", "lease_duration_ms",
		"retry_at", "retry_delay_ms", "retry_after_ms", "retry_reason", "failure_reason", "stop_reason",
		"queued", "retry_scheduled", "running", "completed", "failed", "cancelled",
		"expired_leases", "unreconciled_failures", "count", "jobs", "events", "raw_outputs",
		"purged_root_jobs", "purged_raw_output_requests", "cutoff",
		"llm_provider", "prompt", "schema", "model", "response_id", "aws_request_id", "bedrock_latency_ms",
		"input_tokens", "cached_input_tokens", "cache_write_tokens", "output_tokens", "reasoning_tokens", "total_tokens",
		"service_name", "logs_exporter", "address", "concurrency", "poll_interval_ms", "heartbeat_interval_ms":
		return attr
	}
	return slog.Attr{}
}
