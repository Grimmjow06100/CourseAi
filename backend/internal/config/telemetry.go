package config

import (
	"errors"
	"math"
)

type TelemetryConfig struct {
	Enabled          bool    `env:"TELEMETRY_ENABLED" envDefault:"false"`
	LogsExporter     string  `env:"OTEL_LOGS_EXPORTER" envDefault:"otlp"`
	TraceSampleRatio float64 `env:"OTEL_TRACES_SAMPLER_ARG" envDefault:"1"`
}

func (c TelemetryConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.LogsExporter != "otlp" && c.LogsExporter != "none" {
		return errors.New("OTEL_LOGS_EXPORTER must be otlp or none")
	}
	if math.IsNaN(c.TraceSampleRatio) || c.TraceSampleRatio < 0 || c.TraceSampleRatio > 1 {
		return errors.New("OTEL_TRACES_SAMPLER_ARG must be between 0 and 1")
	}
	return nil
}
