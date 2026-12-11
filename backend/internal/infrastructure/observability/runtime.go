package observability

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"github.com/google/uuid"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

const (
	exportTimeout   = 3 * time.Second
	shutdownTimeout = 5 * time.Second
)

// Start is called once at the composition root. The shutdown function drains
// the SDK after the application has stopped accepting and processing work.
func Start(ctx context.Context, service string, app config.AppConfig, cfg config.TelemetryConfig, console *slog.Logger) (*slog.Logger, func(), error) {
	if !cfg.Enabled {
		return console, func() {}, nil
	}
	if err := cfg.Validate(); err != nil {
		return nil, nil, err
	}
	res := serviceResource(service, app)
	traceExporter, err := otlptracehttp.New(ctx, otlptracehttp.WithTimeout(exportTimeout), otlptracehttp.WithRetry(otlptracehttp.RetryConfig{Enabled: false}))
	if err != nil {
		return nil, nil, errors.New("initialize OTLP trace exporter")
	}
	traces := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.TraceSampleRatio))),
		sdktrace.WithBatcher(traceExporter, sdktrace.WithMaxQueueSize(1024), sdktrace.WithExportTimeout(exportTimeout)),
	)
	shutdowns := []func(context.Context) error{traces.Shutdown}
	shutdown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		for _, stop := range shutdowns {
			if err := stop(ctx); err != nil {
				console.Warn("telemetry shutdown incomplete", "event", "telemetry_shutdown_failed", "error_code", diagnostic.Code(err))
			}
		}
	}

	metricExporter, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithTimeout(exportTimeout), otlpmetrichttp.WithRetry(otlpmetrichttp.RetryConfig{Enabled: false}))
	if err != nil {
		shutdown()
		return nil, nil, errors.New("initialize OTLP metric exporter")
	}
	metrics := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter, sdkmetric.WithTimeout(exportTimeout))),
	)
	shutdowns = append(shutdowns, metrics.Shutdown)

	logger := console
	if cfg.LogsExporter == "otlp" {
		exporter, err := otlploghttp.New(ctx, otlploghttp.WithTimeout(exportTimeout), otlploghttp.WithRetry(otlploghttp.RetryConfig{Enabled: false}))
		if err != nil {
			shutdown()
			return nil, nil, errors.New("initialize OTLP log exporter")
		}
		logs := sdklog.NewLoggerProvider(
			sdklog.WithResource(res),
			sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter, sdklog.WithMaxQueueSize(1024), sdklog.WithExportTimeout(exportTimeout))),
		)
		shutdowns = append(shutdowns, logs.Shutdown)
		logger = slog.New(safeHandler{next: otelslog.NewHandler(service, otelslog.WithLoggerProvider(logs))})
	}

	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		console.Warn("telemetry SDK error", "event", "telemetry_sdk_failed", "error_code", diagnostic.Code(err))
	}))
	otel.SetTracerProvider(traces)
	otel.SetMeterProvider(metrics)
	console.Info("telemetry enabled", "event", "telemetry_started", "service_name", service, "logs_exporter", cfg.LogsExporter)
	return logger, shutdown, nil
}

func serviceResource(service string, app config.AppConfig) *resource.Resource {
	version := strings.TrimSpace(app.Version)
	if version == "" {
		version = "development"
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, setting := range info.Settings {
				if setting.Key == "vcs.revision" {
					version = setting.Value
					break
				}
			}
		}
	}
	return resource.NewSchemaless(
		attribute.String("service.name", service),
		attribute.String("service.version", version),
		attribute.String("service.instance.id", uuid.NewString()),
		attribute.String("deployment.environment.name", strings.TrimSpace(app.Environment)),
	)
}
