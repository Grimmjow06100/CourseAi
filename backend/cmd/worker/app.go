package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/services"
	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/db"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/bedrock"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/clock"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/inference"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/jobs"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/mockllm"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	openaiinfra "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/openai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/postgres"
	promptinfra "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/prompts"
	sqsinfra "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/sqs"
	openaisdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func run(logger *slog.Logger) error {
	appConfig, err := config.LoadWorker()
	if err != nil {
		return observability.StartupError("configuration_failed", err)
	}
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	processCtx, cancelProcesses := context.WithCancel(signalCtx)
	defer cancelProcesses()
	logger, shutdownTelemetry, err := observability.Start(processCtx, "course-ai-worker", appConfig.App, appConfig.Telemetry, logger)
	if err != nil {
		return observability.StartupError("telemetry_setup_failed", err)
	}
	defer shutdownTelemetry()
	slog.SetDefault(logger)
	pool, err := db.Open(processCtx, appConfig.Database)
	if err != nil {
		return observability.StartupError("database_connection_failed", err)
	}
	defer pool.Close()
	if err := db.Ready(processCtx, pool); err != nil {
		return observability.StartupError("database_schema_check_failed", err)
	}
	if appConfig.Telemetry.Enabled {
		defer db.ObservePool(pool)()
	}
	generator, err := newCourseAIGenerator(processCtx, appConfig)
	if err != nil {
		return observability.StartupError("llm_setup_failed", err)
	}
	logger.Info("configured course generation", "llm_provider", appConfig.LLM.Provider)
	systemClock := clock.NewSystemClock()
	generation := services.NewCourseGeneratorService(generator, postgres.NewUnitOfWork(pool), systemClock, services.CourseGeneratorConfig{MaxPendingJobs: appConfig.Generation.Queue.MaxPendingJobs})
	repository := postgres.NewGenerationJobRepository(pool)
	executor := services.NewGenerationJobExecutor(generation)
	var workers *jobs.WorkerPool
	if appConfig.SQS.Transport == config.TransportSQS {
		broker, brokerErr := sqsinfra.New(processCtx, appConfig.SQS, appConfig.Worker.LeaseDuration)
		if brokerErr != nil {
			return observability.StartupError("sqs_setup_failed", brokerErr)
		}
		workers, err = jobs.NewSQSWorkerPool(repository, repository, repository, broker, executor, systemClock, appConfig.Worker, logger)
	} else {
		workers, err = jobs.NewWorkerPool(repository, executor, systemClock, appConfig.Worker, logger)
	}
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: appConfig.Worker.HealthAddress, Handler: healthHandler(processCtx, func(ctx context.Context) error { return db.Ready(ctx, pool) }),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	return runProcesses(processCtx, signalCtx, cancelProcesses, server, workers, appConfig, logger)
}

func newCourseAIGenerator(ctx context.Context, cfg config.Config) (*courseai.Generator, error) {
	promptStore, err := promptinfra.Load(cfg.LLM.PromptsDirectory)
	if err != nil {
		return nil, fmt.Errorf("load worker prompts: %w", err)
	}
	var provider courseai.LLMProvider
	var system, model string
	switch cfg.LLM.Provider {
	case config.LLMProviderOpenAI:
		client := openaisdk.NewClient(option.WithAPIKey(cfg.OpenAI.APIKey), option.WithMaxRetries(cfg.OpenAI.MaxRetries))
		provider = openaiinfra.NewProvider(&client, openaiinfra.Config{
			Model: cfg.OpenAI.Model, MaxOutputTokens: int64(cfg.OpenAI.MaxOutputTokens),
		})
		system, model = "openai", cfg.OpenAI.Model
	case config.LLMProviderBedrock:
		provider, err = bedrock.New(ctx, cfg.Bedrock)
		if err != nil {
			return nil, err
		}
		system, model = "aws.bedrock", cfg.Bedrock.ModelID
	case config.LLMProviderMock:
		provider = mockllm.Provider{}
		system, model = "mock", "linux-fixture"
	default:
		return nil, fmt.Errorf("unsupported LLM provider %q", cfg.LLM.Provider)
	}
	return courseai.NewGenerator(inference.Observe(provider, system, model), promptStore), nil
}
