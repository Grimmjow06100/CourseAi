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

	"github.com/Grimmjow06100/course-ai/backend-go/internal/config"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/db"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/clock"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/jobs"
	openaiinfra "github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/openai"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/postgres"
	promptinfra "github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/prompts"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/service"
	openaisdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func run(logger *slog.Logger) error {
	appConfig, err := config.LoadWorker()
	if err != nil {
		return err
	}
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	processCtx, cancelProcesses := context.WithCancel(signalCtx)
	defer cancelProcesses()
	pool, err := db.Open(processCtx, appConfig.Database)
	if err != nil {
		return err
	}
	defer pool.Close()
	promptStore, err := promptinfra.Load(appConfig.OpenAI.PromptsDirectory)
	if err != nil {
		return fmt.Errorf("load worker prompts: %w", err)
	}
	client := openaisdk.NewClient(option.WithAPIKey(appConfig.OpenAI.APIKey), option.WithMaxRetries(appConfig.OpenAI.MaxRetries))
	generator := openaiinfra.NewCourseAIGenerator(&client, promptStore, openaiinfra.Config{
		Model: appConfig.OpenAI.Model, MaxOutputTokens: int64(appConfig.OpenAI.MaxOutputTokens),
	})
	systemClock := clock.NewSystemClock()
	generation := service.NewCourseGeneratorService(generator, postgres.NewUnitOfWork(pool), systemClock, service.CourseGeneratorConfig{MaxPendingJobs: appConfig.Generation.Queue.MaxPendingJobs})
	workers, err := jobs.NewWorkerPool(postgres.NewGenerationJobRepository(pool), service.NewGenerationJobExecutor(generation), systemClock, appConfig.Worker, logger)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: appConfig.Worker.HealthAddress, Handler: healthHandler(processCtx, pool.Ping),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	return runProcesses(processCtx, signalCtx, cancelProcesses, server, workers, appConfig, logger)
}
