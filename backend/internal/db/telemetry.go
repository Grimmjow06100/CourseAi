package db

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

const poolName = "primary"

type pgxTracer struct {
	tracer   trace.Tracer
	duration metric.Float64Histogram
	wait     metric.Float64Histogram
}

func newPGXTracer() pgxTracer {
	meter := otel.Meter("courseai.postgres")
	return pgxTracer{
		tracer:   otel.Tracer("courseai.postgres"),
		duration: observability.DurationHistogram(meter, "db.client.operation.duration"),
		wait:     observability.DurationHistogram(meter, "db.client.connection.wait_time"),
	}
}

type dbSpanKey struct{}

type dbOperation struct {
	start time.Time
	attrs []attribute.KeyValue
}

func (t pgxTracer) start(ctx context.Context, name string, attrs ...attribute.KeyValue) context.Context {
	ctx, _ = t.tracer.Start(ctx, name, trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(attrs...))
	return context.WithValue(ctx, dbSpanKey{}, dbOperation{start: time.Now(), attrs: attrs})
}

func (t pgxTracer) end(ctx context.Context, duration metric.Float64Histogram, err error) {
	op, ok := ctx.Value(dbSpanKey{}).(dbOperation)
	if !ok {
		return
	}
	span := trace.SpanFromContext(ctx)
	defer span.End()
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		code := diagnostic.Code(err)
		observability.MarkError(span, code)
		op.attrs = append(op.attrs, attribute.String("error.type", code))
	}
	duration.Record(ctx, observability.SecondsSince(op.start), metric.WithAttributes(op.attrs...))
}

func (t pgxTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	name := querySummary(data.SQL)
	return t.start(ctx, "postgresql "+name, attribute.String("db.system.name", "postgresql"), attribute.String("db.query.summary", name))
}

func (t pgxTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	t.end(ctx, t.duration, data.Err)
}

func (t pgxTracer) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	return t.start(ctx, "postgresql batch", attribute.String("db.system.name", "postgresql"), attribute.String("db.operation.name", "batch"))
}

func (pgxTracer) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}

func (t pgxTracer) TraceBatchEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceBatchEndData) {
	t.end(ctx, t.duration, data.Err)
}

func (t pgxTracer) TraceAcquireStart(ctx context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireStartData) context.Context {
	return t.start(ctx, "postgresql acquire", attribute.String("db.client.connection.pool.name", poolName))
}

func (t pgxTracer) TraceAcquireEnd(ctx context.Context, _ *pgxpool.Pool, data pgxpool.TraceAcquireEndData) {
	t.end(ctx, t.wait, data.Err)
}

func querySummary(sql string) string {
	line, _, _ := strings.Cut(sql, "\n")
	if name, ok := strings.CutPrefix(line, "-- name: "); ok {
		name, _, _ = strings.Cut(name, " ")
		if name != "" && len(name) <= 64 && strings.IndexFunc(name, func(r rune) bool {
			return !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_')
		}) == -1 {
			return name
		}
	}
	verb, _, _ := strings.Cut(strings.ToUpper(strings.TrimSpace(line)), " ")
	switch verb {
	case "SELECT", "INSERT", "UPDATE", "DELETE", "BEGIN", "COMMIT", "ROLLBACK":
		return verb
	default:
		return "query"
	}
}

// ObservePool registers per-process pool metrics. Unregister before closing the pool.
func ObservePool(pool *pgxpool.Pool) func() {
	meter := otel.Meter("courseai.postgres")
	connections, connectionErr := meter.Int64ObservableUpDownCounter("db.client.connection.count", metric.WithUnit("{connection}"))
	maxConnections, maxErr := meter.Int64ObservableUpDownCounter("db.client.connection.max", metric.WithUnit("{connection}"))
	cancelled, cancelledErr := meter.Int64ObservableCounter("courseai.db.pool.cancelled_acquisitions", metric.WithUnit("{acquisition}"))
	if err := errors.Join(connectionErr, maxErr, cancelledErr); err != nil {
		otel.Handle(err)
		return func() {}
	}
	poolLabel := attribute.String("db.client.connection.pool.name", poolName)
	reg, err := meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		stats := pool.Stat()
		observer.ObserveInt64(connections, int64(stats.AcquiredConns()), metric.WithAttributes(poolLabel, attribute.String("db.client.connection.state", "used")))
		observer.ObserveInt64(connections, int64(stats.IdleConns()), metric.WithAttributes(poolLabel, attribute.String("db.client.connection.state", "idle")))
		observer.ObserveInt64(maxConnections, int64(stats.MaxConns()), metric.WithAttributes(poolLabel))
		observer.ObserveInt64(cancelled, stats.CanceledAcquireCount(), metric.WithAttributes(poolLabel))
		return nil
	}, connections, maxConnections, cancelled)
	if err != nil {
		otel.Handle(err)
		return func() {}
	}
	return func() {
		if err := reg.Unregister(); err != nil {
			otel.Handle(err)
		}
	}
}
