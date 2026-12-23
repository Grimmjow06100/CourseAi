package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

const defaultWorkerHealthAddress = ":8081"

var ErrInvalidWorkerConfig = errors.New("invalid generation worker config")

// Config contains every environment-backed setting used by the worker. The
// worker keeps no database connection: it receives commands from SQS, calls the
// LLM and publishes results back to SQS for the API to persist.
type Config struct {
	App       AppConfig
	Telemetry TelemetryConfig
	LLM       LLMConfig
	OpenAI    OpenAIConfig
	Worker    WorkerConfig
	SQS       SQSConfig
}

type AppConfig struct {
	Environment string `env:"APP_ENV" envDefault:"development"`
	Version     string `env:"APP_VERSION"`
}

// WorkerConfig controls the bounded pool of SQS consumers and the visibility of received commands.
type WorkerConfig struct {
	Port              string        `env:"PORT"`
	HealthAddress     string        `env:"WORKER_HEALTH_ADDR"`
	Concurrency       int           `env:"GENERATION_WORKER_CONCURRENCY" envDefault:"1"`
	PollInterval      time.Duration `env:"GENERATION_JOB_POLL_INTERVAL" envDefault:"1s"`
	LeaseDuration     time.Duration `env:"GENERATION_JOB_LEASE_DURATION" envDefault:"5m"`
	HeartbeatInterval time.Duration `env:"GENERATION_JOB_HEARTBEAT_INTERVAL" envDefault:"1m"`
	JobTimeout        time.Duration `env:"GENERATION_JOB_DEFAULT_TIMEOUT" envDefault:"30m"`
	ShutdownTimeout   time.Duration `env:"GENERATION_JOB_SHUTDOWN_TIMEOUT" envDefault:"20s"`
	CleanupTimeout    time.Duration `env:"GENERATION_JOB_CLEANUP_TIMEOUT" envDefault:"5s"`
	PublishTimeout    time.Duration `env:"GENERATION_JOB_PUBLISH_TIMEOUT" envDefault:"2m"`
}

// Load reads the worker configuration from the process environment and an optional .env file.
func Load() (Config, error) {
	var cfg Config
	if err := loadSections("", &cfg.App, &cfg.Telemetry, &cfg.LLM, &cfg.Worker, &cfg.SQS, &cfg.OpenAI); err != nil {
		return Config{}, err
	}
	cfg.App.Environment = strings.TrimSpace(cfg.App.Environment)
	cfg.LLM.normalize()
	cfg.OpenAI.normalize()
	cfg.Worker.normalize()
	cfg.SQS.normalize()
	if err := cfg.validate(); err != nil {
		return Config{}, err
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

func (c *WorkerConfig) normalize() {
	c.Port = strings.TrimSpace(c.Port)
	c.HealthAddress = strings.TrimSpace(c.HealthAddress)
	if c.HealthAddress == "" {
		c.HealthAddress = defaultWorkerHealthAddress
		if c.Port != "" {
			c.HealthAddress = ":" + c.Port
		}
	}
}

func (c Config) validate() error {
	if err := c.Telemetry.Validate(); err != nil {
		return err
	}
	if err := c.LLM.Validate(); err != nil {
		return err
	}
	if err := c.OpenAI.Validate(); err != nil {
		return err
	}
	if err := c.SQS.ValidateWorker(); err != nil {
		return err
	}
	return c.Worker.Validate()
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
		{c.PublishTimeout <= 0, "publish timeout", c.PublishTimeout},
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
	return nil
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
