package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/config"
)

type processResult struct {
	name string
	err  error
}

func runProcesses(
	processCtx context.Context,
	signalCtx context.Context,
	cancelProcesses context.CancelFunc,
	server *http.Server,
	workerPool interface{ Run(context.Context) error },
	appConfig config.Config,
	logger *slog.Logger,
) error {
	results := make(chan processResult, 2)
	runningProcesses := 2
	go serveHTTP(server, appConfig.Worker.HealthAddress, logger, results)

	go serveWorkers(processCtx, workerPool, appConfig.Worker.Concurrency, logger, results)

	var runErr error
	completedProcesses := 0
	select {
	case <-signalCtx.Done():
		logger.Info("shutdown signal received")
	case result := <-results:
		completedProcesses++
		if signalCtx.Err() == nil {
			runErr = unexpectedProcessError(result)
		} else if result.err != nil {
			runErr = result.err
		}
	}
	cancelProcesses()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), appConfig.Worker.ShutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		runErr = errors.Join(runErr, fmt.Errorf("shutdown http server: %w", err))
	}
	for completedProcesses < runningProcesses {
		select {
		case result := <-results:
			completedProcesses++
			if result.err != nil {
				runErr = errors.Join(runErr, fmt.Errorf("%s: %w", result.name, result.err))
			}
		case <-shutdownCtx.Done():
			return errors.Join(runErr, shutdownCtx.Err())
		}
	}

	logger.Info("application shutdown completed")
	return runErr
}

func serveHTTP(server *http.Server, address string, logger *slog.Logger, results chan<- processResult) {
	logger.Info("http server started", "address", address)
	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	results <- processResult{name: "http server", err: err}
}

func serveWorkers(
	ctx context.Context,
	workerPool interface{ Run(context.Context) error },
	concurrency int,
	logger *slog.Logger,
	results chan<- processResult,
) {
	logger.Info("generation worker pool started", "concurrency", concurrency)
	results <- processResult{name: "generation worker pool", err: workerPool.Run(ctx)}
}

func unexpectedProcessError(result processResult) error {
	if result.err != nil {
		return fmt.Errorf("%s: %w", result.name, result.err)
	}
	return fmt.Errorf("%s stopped unexpectedly", result.name)
}
