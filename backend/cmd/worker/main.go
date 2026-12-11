package main

import (
	"log/slog"
	"os"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
)

func main() {
	logger := observability.ConsoleLogger(os.Stdout)
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("worker service stopped", "error", err)
		os.Exit(1)
	}
}
