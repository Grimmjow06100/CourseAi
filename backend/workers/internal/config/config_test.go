package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadPopulatesWorkerConfiguration(t *testing.T) {
	setWorkerEnvironment(t)
	t.Setenv("PORT", "9010")
	t.Setenv("GENERATION_WORKER_CONCURRENCY", "2")
	t.Setenv("GENERATION_JOB_POLL_INTERVAL", "20ms")
	t.Setenv("GENERATION_JOB_LEASE_DURATION", "2s")
	t.Setenv("GENERATION_JOB_HEARTBEAT_INTERVAL", "200ms")
	t.Setenv("GENERATION_JOB_DEFAULT_TIMEOUT", "4s")

	// Settings of the former PostgreSQL worker are ignored.
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_MAX_CONNS", "invalid-and-unused")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Worker.HealthAddress != ":9010" || cfg.Worker.Concurrency != 2 || cfg.Worker.PollInterval != 20*time.Millisecond {
		t.Fatalf("unexpected worker config: %+v", cfg.Worker)
	}
	if cfg.OpenAI.Model != "test-model" || cfg.SQS.ResultQueueURL == "" {
		t.Fatalf("unexpected provider or queue configuration: %+v", cfg)
	}
}

func TestTelemetryConfiguration(t *testing.T) {
	setWorkerEnvironment(t)
	t.Setenv("TELEMETRY_ENABLED", "true")
	t.Setenv("OTEL_LOGS_EXPORTER", "none")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "0.25")
	cfg, err := Load()
	if err != nil || cfg.Telemetry != (TelemetryConfig{Enabled: true, LogsExporter: "none", TraceSampleRatio: 0.25}) {
		t.Fatalf("unexpected telemetry configuration: %+v, %v", cfg.Telemetry, err)
	}
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "2")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "OTEL_TRACES_SAMPLER_ARG") {
		t.Fatalf("expected invalid trace sampling ratio: %v", err)
	}
}

func TestExplicitHealthAddressOverridesPort(t *testing.T) {
	setWorkerEnvironment(t)
	t.Setenv("PORT", "9010")
	t.Setenv("WORKER_HEALTH_ADDR", ":9011")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Worker.HealthAddress != ":9011" {
		t.Fatalf("worker health address = %q, want :9011", cfg.Worker.HealthAddress)
	}
}

func TestLoadRejectsInvalidExecutionConfiguration(t *testing.T) {
	tests := []struct{ key, value string }{
		{"GENERATION_WORKER_CONCURRENCY", "0"},
		{"GENERATION_WORKER_CONCURRENCY", "many"},
		{"OPENAI_API_KEY", ""},
		{"OPENAI_MODEL", " "},
		{"PROMPTS_DIR", " "},
		{"OPENAI_MAX_OUTPUT_TOKENS", "255"},
		{"OPENAI_MAX_RETRIES", "2"},
		{"GENERATION_SQS_QUEUE_URL", ""},
		{"SQS_RESULT_QUEUE_URL", ""},
		{"SQS_RESULT_QUEUE_URL", "https://sqs.us-east-1.amazonaws.com/123456789012/jobs"},
	}
	for _, test := range tests {
		t.Run(test.key+test.value, func(t *testing.T) {
			setWorkerEnvironment(t)
			t.Setenv(test.key, test.value)
			if _, err := Load(); err == nil {
				t.Fatal("expected configuration rejection")
			}
		})
	}
}

func TestLoadUsesSelectedEnvironmentFile(t *testing.T) {
	setWorkerEnvironment(t)
	path := filepath.Join(t.TempDir(), "worker.env")
	if err := os.WriteFile(path, []byte("OPENAI_MODEL=file-model\nGENERATION_WORKER_CONCURRENCY=9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("COURSE_AI_ENV_FILE", path)
	t.Setenv("GENERATION_WORKER_CONCURRENCY", "2")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OpenAI.Model != "test-model" || cfg.Worker.Concurrency != 2 {
		t.Fatalf("model = %q, concurrency = %d", cfg.OpenAI.Model, cfg.Worker.Concurrency)
	}
}

func TestDefaultWorkerConfigIsValid(t *testing.T) {
	cfg := DefaultWorkerConfig()
	if cfg.HealthAddress != defaultWorkerHealthAddress {
		t.Fatalf("health address = %q", cfg.HealthAddress)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default worker config: %v", err)
	}
}

func TestWorkerConfigRejectsUnsafeHeartbeat(t *testing.T) {
	cfg := DefaultWorkerConfig()
	cfg.HeartbeatInterval = cfg.LeaseDuration / 2
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidWorkerConfig) {
		t.Fatalf("error = %v, want ErrInvalidWorkerConfig", err)
	}
}

func TestLoadDotEnvLoadsValuesWithoutOverwritingEnvironment(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, ".env")
	content := strings.Join([]string{
		"# comment",
		"COURSE_AI_TEST_DOTENV=from-file",
		"COURSE_AI_TEST_QUOTED=\"quoted value\"",
		"COURSE_AI_TEST_EXISTING=from-file",
	}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write dotenv: %v", err)
	}
	unsetEnvironment(t, "COURSE_AI_TEST_DOTENV")
	unsetEnvironment(t, "COURSE_AI_TEST_QUOTED")
	t.Setenv("COURSE_AI_TEST_EXISTING", "process")

	if err := loadDotEnv(path); err != nil {
		t.Fatalf("loadDotEnv() error = %v", err)
	}
	if got := os.Getenv("COURSE_AI_TEST_DOTENV"); got != "from-file" {
		t.Fatalf("loaded value = %q", got)
	}
	if got := os.Getenv("COURSE_AI_TEST_QUOTED"); got != "quoted value" {
		t.Fatalf("quoted value = %q", got)
	}
	if got := os.Getenv("COURSE_AI_TEST_EXISTING"); got != "process" {
		t.Fatalf("existing value was overwritten: %q", got)
	}
}

func TestLoadDotEnvAcceptsMissingFileAndRejectsMalformedLines(t *testing.T) {
	if err := loadDotEnv(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Fatalf("missing dotenv should be optional: %v", err)
	}
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("INVALID"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := loadDotEnv(path); err == nil {
		t.Fatal("expected malformed dotenv error")
	}
}

func TestLoadSectionsUsesServiceFileWhenLocalFileIsAbsent(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	unsetEnvironment(t, "COURSE_AI_ENV_FILE")
	unsetEnvironment(t, "APP_VERSION")
	path := filepath.Join(dir, "worker.env")
	if err := os.WriteFile(path, []byte("APP_VERSION=service-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var app AppConfig
	if err := loadSections(path, &app); err != nil {
		t.Fatal(err)
	}
	if app.Version != "service-file" {
		t.Fatalf("app version = %q, want service-file", app.Version)
	}
}

func setWorkerEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("GENERATION_SQS_REGION", "us-east-1")
	t.Setenv("GENERATION_SQS_QUEUE_URL", "https://sqs.us-east-1.amazonaws.com/123456789012/jobs")
	t.Setenv("SQS_RESULT_QUEUE_URL", "https://sqs.us-east-1.amazonaws.com/123456789012/results")
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("OPENAI_MODEL", "test-model")
	t.Setenv("OPENAI_MAX_OUTPUT_TOKENS", "12000")
	t.Setenv("PROMPTS_DIR", "./prompts")
	for _, key := range []string{"PORT", "WORKER_HEALTH_ADDR", "GENERATION_SQS_ENDPOINT", "GENERATION_SQS_CA_FILE", "GENERATION_SQS_CREDENTIALS_FILE"} {
		t.Setenv(key, "")
	}
}

func unsetEnvironment(t *testing.T, key string) {
	t.Helper()
	previous, exists := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if exists {
			_ = os.Setenv(key, previous)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}
