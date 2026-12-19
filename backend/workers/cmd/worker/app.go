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

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/inference"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	openaiinfra "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/openai"
	promptinfra "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/prompts"
	sqsinfra "github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/sqs"
	openaisdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func run(logger *slog.Logger) error {
	appConfig, err := config.LoadQueueWorker()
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
	return runResultWorker(processCtx, signalCtx, cancelProcesses, appConfig, logger)
}

func runResultWorker(processCtx, signalCtx context.Context, cancel context.CancelFunc,
	appConfig config.Config, logger *slog.Logger) error {
	generator, err := newCourseAIGenerator(appConfig)
	if err != nil {
		return observability.StartupError("llm_setup_failed", err)
	}
	worker, err := sqsinfra.NewResultWorker(processCtx, appConfig.SQS, appConfig.Worker, generator, logger)
	if err != nil {
		return observability.StartupError("sqs_setup_failed", err)
	}
	server := &http.Server{
		Addr:              appConfig.Worker.HealthAddress,
		Handler:           healthHandler(processCtx, func(ctx context.Context) error { return ctx.Err() }),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	return runProcesses(processCtx, signalCtx, cancel, server, worker, appConfig, logger)
}

func newCourseAIGenerator(cfg config.Config) (*courseai.Generator, error) {
	promptStore, err := promptinfra.Load(cfg.LLM.PromptsDirectory)
	if err != nil {
		return nil, fmt.Errorf("load worker prompts: %w", err)
	}
	provider, system, model := newLLMProvider(cfg.OpenAI)
	return courseai.NewGenerator(inference.Observe(provider, system, model), promptStore), nil
}

// newLLMProvider wires the worker's single LLM provider. Generation code only
// depends on courseai.LLMProvider, so another provider is swapped in here.
// For example, the offline Linux fixtures from mockllm need no API call:
//
//	return mockllm.Provider{}, "mock", "linux-fixture"
func newLLMProvider(cfg config.OpenAIConfig) (provider courseai.LLMProvider, system, model string) {
	client := openaisdk.NewClient(option.WithAPIKey(cfg.APIKey), option.WithMaxRetries(cfg.MaxRetries))
	provider = openaiinfra.NewProvider(&client, openaiinfra.Config{
		Model: cfg.Model, MaxOutputTokens: int64(cfg.MaxOutputTokens),
	})
	return provider, "openai", cfg.Model
}
