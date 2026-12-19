package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadAPIPopulatesNestedConfiguration(t *testing.T) {
	setAPIEnvironment(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "9090")
	t.Setenv("HTTP_READ_TIMEOUT", "12s")
	t.Setenv("CORS_ALLOWED_ORIGINS", " https://app.example.com,https://admin.example.com ")
	t.Setenv("GENERATION_MAX_PENDING_JOBS", "750")

	// Worker-only settings must not be parsed by the API process.
	t.Setenv("LLM_PROVIDER", "invalid-and-unused")
	t.Setenv("OPENAI_MAX_OUTPUT_TOKENS", "invalid-and-unused")
	t.Setenv("BEDROCK_MAX_OUTPUT_TOKENS", "invalid-and-unused")
	t.Setenv("GENERATION_WORKER_CONCURRENCY", "invalid-and-unused")
	t.Setenv("GENERATION_QUEUE_TRANSPORT", "invalid-and-unused")

	cfg, err := LoadAPI()
	if err != nil {
		t.Fatalf("LoadAPI() error = %v", err)
	}
	if cfg.HTTP.Address != ":9090" || cfg.HTTP.ReadTimeout != 12*time.Second {
		t.Fatalf("unexpected HTTP config: %+v", cfg.HTTP)
	}
	if len(cfg.HTTP.AllowedOrigins) != 2 || cfg.Cognito.ClientID != "test-client" {
		t.Fatalf("unexpected API security config: HTTP=%+v Cognito=%+v", cfg.HTTP, cfg.Cognito)
	}
	if cfg.Generation.Queue.MaxPendingJobs != 750 || cfg.Database.MaxConnections != 10 {
		t.Fatalf("unexpected nested config: %+v", cfg)
	}
}

func TestLoadWorkerPopulatesNestedConfiguration(t *testing.T) {
	setWorkerEnvironment(t)
	t.Setenv("PORT", "9010")
	t.Setenv("GENERATION_WORKER_CONCURRENCY", "2")
	t.Setenv("GENERATION_JOB_POLL_INTERVAL", "20ms")
	t.Setenv("GENERATION_JOB_LEASE_DURATION", "2s")
	t.Setenv("GENERATION_JOB_HEARTBEAT_INTERVAL", "200ms")
	t.Setenv("GENERATION_JOB_DEFAULT_TIMEOUT", "4s")
	t.Setenv("GENERATION_JOB_REAPER_INTERVAL", "500ms")
	t.Setenv("GENERATION_JOB_RETRY_BASE_DELAY", "30ms")
	t.Setenv("GENERATION_JOB_RETRY_MAX_DELAY", "1s")

	// API-only settings must not be parsed by the worker process.
	t.Setenv("HTTP_READ_TIMEOUT", "invalid-and-unused")
	t.Setenv("BEDROCK_MAX_OUTPUT_TOKENS", "invalid-and-unused")

	cfg, err := LoadWorker()
	if err != nil {
		t.Fatalf("LoadWorker() error = %v", err)
	}
	if cfg.Worker.HealthAddress != ":9010" || cfg.Worker.Concurrency != 2 || cfg.Worker.PollInterval != 20*time.Millisecond {
		t.Fatalf("unexpected worker config: %+v", cfg.Worker)
	}
	if cfg.LLM.Provider != LLMProviderOpenAI || cfg.OpenAI.Model != "test-model" || cfg.Generation.Queue.MaxPendingJobs != 500 {
		t.Fatalf("unexpected worker provider or queue configuration: provider=%q model=%q", cfg.LLM.Provider, cfg.OpenAI.Model)
	}
}

func TestLoadWorkerMockIgnoresRemoteProviderConfiguration(t *testing.T) {
	setWorkerEnvironment(t)
	t.Setenv("LLM_PROVIDER", " Mock ")
	t.Setenv("PROMPTS_DIR", " ./fixture-prompts ")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("OPENAI_MODEL", "")
	t.Setenv("OPENAI_MAX_OUTPUT_TOKENS", "invalid-and-unused")
	t.Setenv("OPENAI_MAX_RETRIES", "invalid-and-unused")
	t.Setenv("BEDROCK_MAX_OUTPUT_TOKENS", "invalid-and-unused")

	cfg, err := LoadWorker()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LLM != (LLMConfig{Provider: LLMProviderMock, PromptsDirectory: "./fixture-prompts"}) {
		t.Fatalf("LLM configuration = %+v", cfg.LLM)
	}
	if cfg.OpenAI != (OpenAIConfig{}) || cfg.Bedrock != (BedrockConfig{}) {
		t.Fatal("mock mode loaded remote provider configuration")
	}
}

func TestLoadWorkerBedrockUsesOnlySelectedProviderConfiguration(t *testing.T) {
	setWorkerEnvironment(t)
	t.Setenv("LLM_PROVIDER", " Bedrock ")
	t.Setenv("BEDROCK_MODEL_ID", " us.example.inference-profile ")
	t.Setenv("BEDROCK_REGION", " us-east-1 ")
	unsetEnvironment(t, "BEDROCK_MAX_OUTPUT_TOKENS")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("OPENAI_MAX_OUTPUT_TOKENS", "invalid-and-unused")

	cfg, err := LoadWorker()
	if err != nil {
		t.Fatal(err)
	}
	want := BedrockConfig{Region: "us-east-1", ModelID: "us.example.inference-profile", MaxOutputTokens: 12000}
	if cfg.LLM.Provider != LLMProviderBedrock || cfg.Bedrock != want || cfg.OpenAI != (OpenAIConfig{}) {
		t.Fatalf("unexpected worker configuration: provider=%q Bedrock=%+v", cfg.LLM.Provider, cfg.Bedrock)
	}
}

func TestTelemetryConfigurationForBothServices(t *testing.T) {
	setAPIEnvironment(t)
	setWorkerEnvironment(t)
	t.Setenv("TELEMETRY_ENABLED", "true")
	t.Setenv("OTEL_LOGS_EXPORTER", "none")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "0.25")
	for _, load := range []func() (Config, error){LoadAPI, LoadWorker} {
		cfg, err := load()
		if err != nil || cfg.Telemetry != (TelemetryConfig{Enabled: true, LogsExporter: "none", TraceSampleRatio: 0.25}) {
			t.Fatalf("unexpected telemetry configuration: %+v, %v", cfg.Telemetry, err)
		}
	}
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "2")
	if _, err := LoadWorker(); err == nil || !strings.Contains(err.Error(), "OTEL_TRACES_SAMPLER_ARG") {
		t.Fatalf("expected invalid trace sampling ratio: %v", err)
	}
}

func TestLoadWorkerRejectsInvalidBedrockConfiguration(t *testing.T) {
	for _, test := range []struct{ key, value, diagnostic string }{
		{"BEDROCK_MODEL_ID", " ", "BEDROCK_MODEL_ID"},
		{"BEDROCK_MAX_OUTPUT_TOKENS", "0", "BEDROCK_MAX_OUTPUT_TOKENS"},
		{"BEDROCK_MAX_OUTPUT_TOKENS", "many", "parse Bedrock configuration"},
	} {
		t.Run(test.key+test.value, func(t *testing.T) {
			setWorkerEnvironment(t)
			t.Setenv("LLM_PROVIDER", LLMProviderBedrock)
			t.Setenv("BEDROCK_MODEL_ID", "test-model")
			t.Setenv(test.key, test.value)
			if _, err := LoadWorker(); err == nil || !strings.Contains(err.Error(), test.diagnostic) {
				t.Fatalf("LoadWorker() error = %v, want %q", err, test.diagnostic)
			}
		})
	}
}

func TestExplicitAddressesOverridePort(t *testing.T) {
	setAPIEnvironment(t)
	t.Setenv("PORT", "9090")
	t.Setenv("HTTP_ADDR", ":7070")
	apiConfig, err := LoadAPI()
	if err != nil {
		t.Fatal(err)
	}
	if apiConfig.HTTP.Address != ":7070" {
		t.Fatalf("API address = %q, want :7070", apiConfig.HTTP.Address)
	}

	setWorkerEnvironment(t)
	t.Setenv("PORT", "9010")
	t.Setenv("WORKER_HEALTH_ADDR", ":9011")
	workerConfig, err := LoadWorker()
	if err != nil {
		t.Fatal(err)
	}
	if workerConfig.Worker.HealthAddress != ":9011" {
		t.Fatalf("worker health address = %q, want :9011", workerConfig.Worker.HealthAddress)
	}
}

func TestLoadAPIRejectsUnsafeProductionOrigin(t *testing.T) {
	setAPIEnvironment(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")
	if _, err := LoadAPI(); err == nil {
		t.Fatal("expected an HTTP production origin to be rejected")
	}
}

func TestLoadAPIValidatesCognitoIssuer(t *testing.T) {
	for _, test := range []struct {
		name, issuer, environment string
		valid                     bool
	}{
		{"public issuer", "https://issuer.example/pool", "production", true},
		{"development loopback", "http://127.0.0.1:9229/pool", "development", true},
		{"production loopback", "http://localhost:9229/pool", "production", false},
		{"remote cleartext", "http://issuer.example/pool", "development", false},
		{"query", "https://issuer.example/pool?key=other", "development", false},
		{"blank", "", "development", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			setAPIEnvironment(t)
			t.Setenv("APP_ENV", test.environment)
			t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com")
			t.Setenv("COGNITO_ISSUER", test.issuer)
			if _, err := LoadAPI(); (err == nil) != test.valid {
				t.Fatalf("LoadAPI() error = %v, valid = %t", err, test.valid)
			}
		})
	}
}

func TestLoadWorkerRejectsInvalidExecutionConfiguration(t *testing.T) {
	tests := []struct{ key, value string }{
		{"GENERATION_MAX_PENDING_JOBS", "0"},
		{"GENERATION_WORKER_ENABLED", "false"},
		{"GENERATION_WORKER_CONCURRENCY", "0"},
		{"LLM_PROVIDER", "unsupported"},
		{"OPENAI_API_KEY", ""},
		{"OPENAI_MODEL", " "},
		{"PROMPTS_DIR", " "},
		{"OPENAI_MAX_OUTPUT_TOKENS", "255"},
		{"OPENAI_MAX_RETRIES", "2"},
	}
	for _, test := range tests {
		t.Run(test.key+test.value, func(t *testing.T) {
			setWorkerEnvironment(t)
			t.Setenv(test.key, test.value)
			if _, err := LoadWorker(); err == nil {
				t.Fatal("expected configuration rejection")
			}
		})
	}
}

func TestLoadRejectsMalformedTaggedValue(t *testing.T) {
	setAPIEnvironment(t)
	t.Setenv("DB_MAX_CONNS", "many")
	if _, err := LoadAPI(); err == nil || !strings.Contains(err.Error(), "MaxConnections") {
		t.Fatalf("error = %v, want tagged parse error", err)
	}
}

func TestLoadDatabaseRequiresURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := LoadDatabase(); err == nil {
		t.Fatal("expected DATABASE_URL to be required")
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

func TestLoadWorkerUsesSelectedEnvironmentFile(t *testing.T) {
	setWorkerEnvironment(t)
	path := filepath.Join(t.TempDir(), "worker.env")
	if err := os.WriteFile(path, []byte("LLM_PROVIDER=mock\nGENERATION_WORKER_CONCURRENCY=9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("COURSE_AI_ENV_FILE", path)
	t.Setenv("GENERATION_WORKER_CONCURRENCY", "2")

	cfg, err := LoadWorker()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LLM.Provider != LLMProviderMock || cfg.Worker.Concurrency != 2 {
		t.Fatalf("provider = %q, concurrency = %d", cfg.LLM.Provider, cfg.Worker.Concurrency)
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

func setAPIEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgresql://course_ai:secret@localhost:5433/course_ai?sslmode=disable")
	t.Setenv("COGNITO_ISSUER", "https://issuer.example/pool")
	t.Setenv("COGNITO_CLIENT_ID", "test-client")
	for _, key := range []string{"PORT", "HTTP_ADDR", "APP_ENV", "CORS_ALLOWED_ORIGINS"} {
		t.Setenv(key, "")
	}
}

func setWorkerEnvironment(t *testing.T) {
	t.Helper()
	unsetEnvironment(t, "LLM_PROVIDER")
	t.Setenv("GENERATION_QUEUE_TRANSPORT", TransportPostgres)
	t.Setenv("DATABASE_URL", "postgresql://course_ai:secret@localhost:5433/course_ai?sslmode=disable")
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("OPENAI_MODEL", "test-model")
	t.Setenv("OPENAI_MAX_OUTPUT_TOKENS", "12000")
	t.Setenv("PROMPTS_DIR", "./prompts")
	t.Setenv("GENERATION_WORKER_ENABLED", "true")
	for _, key := range []string{"PORT", "WORKER_HEALTH_ADDR"} {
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
