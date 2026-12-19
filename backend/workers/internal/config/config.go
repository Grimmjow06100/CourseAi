package config

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

const (
	defaultAPIAddress          = ":8080"
	defaultWorkerHealthAddress = ":8081"
)

var ErrInvalidWorkerConfig = errors.New("invalid generation worker config")

// Config contains every environment-backed setting used by the backend.
// Loaders parse only the sections needed by their executable so the API does
// not depend on worker/LLM configuration and the worker does not depend on
// identity-provider or public HTTP configuration.
type Config struct {
	App        AppConfig
	Telemetry  TelemetryConfig
	HTTP       HTTPConfig
	LLM        LLMConfig
	OpenAI     OpenAIConfig
	Bedrock    BedrockConfig
	Database   DatabaseConfig
	Cognito    CognitoConfig
	Generation GenerationConfig
	Worker     WorkerConfig
	SQS        SQSConfig
}

type AppConfig struct {
	Environment string `env:"APP_ENV" envDefault:"development"`
	Version     string `env:"APP_VERSION"`
}

type HTTPConfig struct {
	Port              string        `env:"PORT"`
	Address           string        `env:"HTTP_ADDR"`
	ReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"30s"`
	WriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"2m"`
	IdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"20s"`
	MaxBodyBytes      int64         `env:"HTTP_MAX_BODY_BYTES" envDefault:"65536"`
	AllowedOrigins    []string      `env:"CORS_ALLOWED_ORIGINS" envDefault:"http://localhost:5173" envSeparator:","`
}

type DatabaseConfig struct {
	URL               string        `env:"DATABASE_URL"`
	MaxConnections    int32         `env:"DB_MAX_CONNS" envDefault:"10"`
	MinConnections    int32         `env:"DB_MIN_CONNS" envDefault:"1"`
	MaxConnectionIdle time.Duration `env:"DB_MAX_CONN_IDLE_TIME" envDefault:"30m"`
	MaxConnectionLife time.Duration `env:"DB_MAX_CONN_LIFETIME" envDefault:"1h"`
	HealthCheckPeriod time.Duration `env:"DB_HEALTH_CHECK_PERIOD" envDefault:"1m"`
}

type CognitoConfig struct {
	Issuer   string `env:"COGNITO_ISSUER"`
	ClientID string `env:"COGNITO_CLIENT_ID"`
}

type GenerationConfig struct {
	Requirements RequirementsConfig
	Admission    GenerationAdmissionConfig
	Queue        GenerationQueueConfig
}

type GenerationAdmissionConfig struct {
	RateLimitRequests int           `env:"GENERATION_RATE_LIMIT_REQUESTS" envDefault:"10"`
	RateLimitWindow   time.Duration `env:"GENERATION_RATE_LIMIT_WINDOW" envDefault:"1m"`
	MaxActivePerUser  int64         `env:"GENERATION_MAX_ACTIVE_PER_USER" envDefault:"2"`
	MaxDailyPerUser   int64         `env:"GENERATION_MAX_DAILY_PER_USER" envDefault:"10"`
}

type GenerationQueueConfig struct {
	MaxPendingJobs int64 `env:"GENERATION_MAX_PENDING_JOBS" envDefault:"500"`
}

// WorkerConfig controls the bounded worker pool and the lifecycle of claimed jobs.
type WorkerConfig struct {
	Port                string        `env:"PORT"`
	HealthAddress       string        `env:"WORKER_HEALTH_ADDR"`
	Enabled             bool          `env:"GENERATION_WORKER_ENABLED" envDefault:"true"`
	Concurrency         int           `env:"GENERATION_WORKER_CONCURRENCY" envDefault:"1"`
	PollInterval        time.Duration `env:"GENERATION_JOB_POLL_INTERVAL" envDefault:"1s"`
	LeaseDuration       time.Duration `env:"GENERATION_JOB_LEASE_DURATION" envDefault:"5m"`
	HeartbeatInterval   time.Duration `env:"GENERATION_JOB_HEARTBEAT_INTERVAL" envDefault:"1m"`
	JobTimeout          time.Duration `env:"GENERATION_JOB_DEFAULT_TIMEOUT" envDefault:"30m"`
	ShutdownTimeout     time.Duration `env:"GENERATION_JOB_SHUTDOWN_TIMEOUT" envDefault:"20s"`
	CleanupTimeout      time.Duration `env:"GENERATION_JOB_CLEANUP_TIMEOUT" envDefault:"5s"`
	ReaperInterval      time.Duration `env:"GENERATION_JOB_REAPER_INTERVAL" envDefault:"30s"`
	ReconciliationBatch int           `env:"GENERATION_JOB_RECONCILIATION_BATCH" envDefault:"100"`
	RetentionEnabled    bool          `env:"GENERATION_RETENTION_ENABLED" envDefault:"true"`
	RetentionPeriod     time.Duration `env:"GENERATION_RETENTION_PERIOD" envDefault:"720h"`
	RetentionInterval   time.Duration `env:"GENERATION_RETENTION_INTERVAL" envDefault:"6h"`
	RetentionBatch      int           `env:"GENERATION_RETENTION_BATCH" envDefault:"100"`
	MetricsInterval     time.Duration `env:"GENERATION_METRICS_INTERVAL" envDefault:"1m"`
	DefaultMaxAttempts  int           `env:"GENERATION_JOB_MAX_ATTEMPTS" envDefault:"3"`
	RetryBaseDelay      time.Duration `env:"GENERATION_JOB_RETRY_BASE_DELAY" envDefault:"5s"`
	RetryMaxDelay       time.Duration `env:"GENERATION_JOB_RETRY_MAX_DELAY" envDefault:"2m"`
	RetryJitterFraction float64       `env:"GENERATION_JOB_RETRY_JITTER_FRACTION" envDefault:"0.2"`
	WorkerIDPrefix      string        `env:"GENERATION_WORKER_ID_PREFIX" envDefault:"course-ai"`
}

func LoadAPI() (Config, error) {
	var cfg Config
	if err := loadSections("../backend/api/.env", &cfg.App, &cfg.Telemetry, &cfg.HTTP, &cfg.Database, &cfg.Cognito, &cfg.Generation.Admission, &cfg.Generation.Queue, &cfg.Generation.Requirements); err != nil {
		return Config{}, err
	}
	cfg.normalizeAPI()
	if err := cfg.validateAPI(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func LoadWorker() (Config, error) {
	return loadWorker(true)
}

func LoadQueueWorker() (Config, error) {
	return loadWorker(false)
}

func loadWorker(loadDatabase bool) (Config, error) {
	var cfg Config
	sections := []any{&cfg.App, &cfg.Telemetry, &cfg.LLM, &cfg.Worker, &cfg.SQS}
	if loadDatabase {
		sections = append(sections, &cfg.Database, &cfg.Generation.Queue)
	}
	if err := loadSections("", sections...); err != nil {
		return Config{}, err
	}
	cfg.normalizeWorker()
	switch cfg.LLM.Provider {
	case LLMProviderOpenAI:
		if err := env.Parse(&cfg.OpenAI); err != nil {
			return Config{}, fmt.Errorf("parse OpenAI configuration: %w", err)
		}
		cfg.OpenAI.normalize()
	case LLMProviderBedrock:
		if err := env.Parse(&cfg.Bedrock); err != nil {
			return Config{}, fmt.Errorf("parse Bedrock configuration: %w", err)
		}
		cfg.Bedrock.normalize()
	}
	if err := cfg.validateWorker(loadDatabase); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func LoadDatabase() (DatabaseConfig, error) {
	var cfg DatabaseConfig
	if err := loadSections("", &cfg); err != nil {
		return DatabaseConfig{}, err
	}
	cfg.normalize()
	if err := cfg.Validate(); err != nil {
		return DatabaseConfig{}, err
	}
	return cfg, nil
}

func DefaultWorkerConfig() WorkerConfig {
	var cfg WorkerConfig
	if err := env.ParseWithOptions(&cfg, env.Options{Environment: map[string]string{}}); err != nil {
		panic(fmt.Sprintf("parse static worker defaults: %v", err))
	}
	cfg.normalize()
	return cfg
}

func loadSections(serviceEnvPath string, sections ...any) error {
	path := os.Getenv("COURSE_AI_ENV_FILE")
	if path == "" {
		path = ".env"
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) && serviceEnvPath != "" {
			path = serviceEnvPath
		}
	}
	if err := loadDotEnv(path); err != nil {
		return fmt.Errorf("load .env: %w", err)
	}
	for _, section := range sections {
		if err := env.Parse(section); err != nil {
			return fmt.Errorf("parse environment configuration: %w", err)
		}
	}
	return nil
}

func (c *Config) normalizeAPI() {
	c.App.Environment = strings.TrimSpace(c.App.Environment)
	c.HTTP.normalize()
	c.Database.normalize()
	c.Cognito.Issuer = strings.TrimRight(strings.TrimSpace(c.Cognito.Issuer), "/")
	c.Cognito.ClientID = strings.TrimSpace(c.Cognito.ClientID)
}

func (c *Config) normalizeWorker() {
	c.Database.normalize()
	c.LLM.normalize()
	c.Worker.normalize()
	c.SQS.normalize()
}

func (c *HTTPConfig) normalize() {
	c.Port = strings.TrimSpace(c.Port)
	c.Address = strings.TrimSpace(c.Address)
	if c.Address == "" {
		c.Address = defaultAPIAddress
		if c.Port != "" {
			c.Address = ":" + c.Port
		}
	}
	c.AllowedOrigins = normalizedStrings(c.AllowedOrigins)
}

func (c *DatabaseConfig) normalize() {
	c.URL = strings.TrimSpace(c.URL)
}

func (c *WorkerConfig) normalize() {
	c.Port = strings.TrimSpace(c.Port)
	c.HealthAddress = strings.TrimSpace(c.HealthAddress)
	if c.HealthAddress == "" {
		c.HealthAddress = defaultWorkerHealthAddress
		if c.Port != "" {
			c.HealthAddress = ":" + c.Port
		}
	}
	c.WorkerIDPrefix = strings.TrimSpace(c.WorkerIDPrefix)
}

func (c Config) validateAPI() error {
	if err := c.Telemetry.Validate(); err != nil {
		return err
	}
	if err := c.HTTP.Validate(); err != nil {
		return err
	}
	if err := c.Database.Validate(); err != nil {
		return err
	}
	if err := c.Generation.ValidateAPI(); err != nil {
		return err
	}
	if err := c.Cognito.validate(strings.EqualFold(c.App.Environment, "development")); err != nil {
		return err
	}
	if strings.EqualFold(c.App.Environment, "production") {
		for _, origin := range c.HTTP.AllowedOrigins {
			if !strings.HasPrefix(strings.ToLower(origin), "https://") {
				return fmt.Errorf("CORS_ALLOWED_ORIGINS contains a non-HTTPS production origin: %s", origin)
			}
		}
		if c.HTTP.MaxBodyBytes > 1024*1024 {
			return errors.New("HTTP_MAX_BODY_BYTES must not exceed 1 MiB in production")
		}
	}
	return nil
}

func (c CognitoConfig) validate(development bool) error {
	if c.ClientID == "" {
		return errors.New("COGNITO_CLIENT_ID must not be blank")
	}
	issuer, err := url.Parse(c.Issuer)
	if err != nil || issuer.Hostname() == "" || issuer.User != nil || issuer.ForceQuery || issuer.RawQuery != "" || strings.Contains(c.Issuer, "#") {
		return errors.New("COGNITO_ISSUER must be an absolute URL without credentials, query, or fragment")
	}
	host := issuer.Hostname()
	loopback := strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
	if issuer.Scheme != "https" && !(development && issuer.Scheme == "http" && loopback) {
		return errors.New("COGNITO_ISSUER requires HTTPS except on development loopback")
	}
	return nil
}

func (c Config) validateWorker(loadDatabase bool) error {
	if err := c.Telemetry.Validate(); err != nil {
		return err
	}
	if loadDatabase && c.SQS.ResultQueueURL == "" {
		if err := c.Database.Validate(); err != nil {
			return err
		}
	} else if c.SQS.Transport != TransportSQS || c.SQS.ResultQueueURL == "" {
		return errors.New("worker requires SQS command and result queues")
	}
	if loadDatabase {
		if err := c.Generation.Queue.Validate(); err != nil {
			return err
		}
	}
	if err := c.LLM.Validate(); err != nil {
		return err
	}
	switch c.LLM.Provider {
	case LLMProviderOpenAI:
		if err := c.OpenAI.Validate(); err != nil {
			return err
		}
	case LLMProviderBedrock:
		if err := c.Bedrock.Validate(); err != nil {
			return err
		}
	}
	if !c.Worker.Enabled {
		return errors.New("standalone worker requires GENERATION_WORKER_ENABLED=true")
	}
	if err := c.SQS.Validate(); err != nil {
		return err
	}
	return c.Worker.Validate()
}

func (c HTTPConfig) Validate() error {
	checks := []struct {
		name    string
		invalid bool
	}{
		{name: "HTTP_ADDR", invalid: c.Address == ""},
		{name: "HTTP_READ_HEADER_TIMEOUT", invalid: c.ReadHeaderTimeout <= 0},
		{name: "HTTP_READ_TIMEOUT", invalid: c.ReadTimeout <= 0},
		{name: "HTTP_WRITE_TIMEOUT", invalid: c.WriteTimeout <= 0},
		{name: "HTTP_IDLE_TIMEOUT", invalid: c.IdleTimeout <= 0},
		{name: "HTTP_SHUTDOWN_TIMEOUT", invalid: c.ShutdownTimeout <= 0},
		{name: "HTTP_MAX_BODY_BYTES", invalid: c.MaxBodyBytes <= 0},
	}
	for _, check := range checks {
		if check.invalid {
			return fmt.Errorf("%s must be positive or non-blank", check.name)
		}
	}
	if len(c.AllowedOrigins) == 0 {
		return errors.New("CORS_ALLOWED_ORIGINS must contain at least one origin")
	}
	return nil
}

func (c DatabaseConfig) Validate() error {
	if c.URL == "" {
		return errors.New("DATABASE_URL must not be blank")
	}
	if c.MaxConnections <= 0 || c.MinConnections < 0 || c.MinConnections > c.MaxConnections {
		return fmt.Errorf("invalid database pool size: min=%d max=%d", c.MinConnections, c.MaxConnections)
	}
	if c.MaxConnectionIdle <= 0 || c.MaxConnectionLife <= 0 || c.HealthCheckPeriod <= 0 {
		return errors.New("database pool durations must be positive")
	}
	return nil
}

func (c GenerationConfig) ValidateAPI() error {
	if err := c.Requirements.Policy().Validate(); err != nil {
		return fmt.Errorf("requirements configuration: %w", err)
	}
	if c.Admission.RateLimitRequests <= 0 || c.Admission.RateLimitWindow <= 0 ||
		c.Admission.MaxActivePerUser <= 0 || c.Admission.MaxDailyPerUser <= 0 {
		return errors.New("generation admission limits must be positive")
	}
	return c.Queue.Validate()
}

func (c GenerationQueueConfig) Validate() error {
	if c.MaxPendingJobs <= 0 {
		return errors.New("GENERATION_MAX_PENDING_JOBS must be positive")
	}
	return nil
}

func (c WorkerConfig) Validate() error {
	checks := []struct {
		invalid bool
		field   string
		value   any
	}{
		{c.HealthAddress == "", "health address", c.HealthAddress},
		{c.Concurrency <= 0, "concurrency", c.Concurrency},
		{c.PollInterval <= 0, "poll interval", c.PollInterval},
		{c.LeaseDuration <= 0, "lease duration", c.LeaseDuration},
		{c.HeartbeatInterval <= 0, "heartbeat interval", c.HeartbeatInterval},
		{c.JobTimeout <= 0, "job timeout", c.JobTimeout},
		{c.ShutdownTimeout <= 0, "shutdown timeout", c.ShutdownTimeout},
		{c.CleanupTimeout <= 0, "cleanup timeout", c.CleanupTimeout},
		{c.ReaperInterval <= 0, "reaper interval", c.ReaperInterval},
		{c.ReconciliationBatch <= 0, "reconciliation batch", c.ReconciliationBatch},
		{c.RetentionPeriod <= 0, "retention period", c.RetentionPeriod},
		{c.RetentionInterval <= 0, "retention interval", c.RetentionInterval},
		{c.RetentionBatch <= 0, "retention batch", c.RetentionBatch},
		{c.MetricsInterval <= 0, "metrics interval", c.MetricsInterval},
		{c.DefaultMaxAttempts <= 0, "default max attempts", c.DefaultMaxAttempts},
		{c.RetryBaseDelay <= 0, "retry base delay", c.RetryBaseDelay},
		{c.RetryMaxDelay <= 0, "retry max delay", c.RetryMaxDelay},
		{c.RetryJitterFraction < 0 || c.RetryJitterFraction > 1, "retry jitter fraction", c.RetryJitterFraction},
		{c.WorkerIDPrefix == "", "worker id prefix", c.WorkerIDPrefix},
	}
	for _, check := range checks {
		if check.invalid {
			return fmt.Errorf("%w: %s=%v", ErrInvalidWorkerConfig, check.field, check.value)
		}
	}
	if c.HeartbeatInterval >= c.LeaseDuration/2 {
		return fmt.Errorf("%w: heartbeat interval must be less than half the lease duration", ErrInvalidWorkerConfig)
	}
	if c.JobTimeout <= c.HeartbeatInterval {
		return fmt.Errorf("%w: job timeout must exceed the heartbeat interval", ErrInvalidWorkerConfig)
	}
	if c.CleanupTimeout > c.ShutdownTimeout {
		return fmt.Errorf("%w: cleanup timeout must not exceed shutdown timeout", ErrInvalidWorkerConfig)
	}
	if c.ReaperInterval > c.LeaseDuration {
		return fmt.Errorf("%w: reaper interval must not exceed lease duration", ErrInvalidWorkerConfig)
	}
	if c.RetryMaxDelay < c.RetryBaseDelay {
		return fmt.Errorf("%w: retry max delay must be greater than or equal to retry base delay", ErrInvalidWorkerConfig)
	}
	return nil
}

func normalizedStrings(values []string) []string {
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			normalized = append(normalized, value)
		}
	}
	return normalized
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("invalid line %d", lineNumber)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("empty key at line %d", lineNumber)
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, strings.Trim(strings.TrimSpace(value), "\"'")); err != nil {
			return fmt.Errorf("set env %s: %w", key, err)
		}
	}
	return scanner.Err()
}
