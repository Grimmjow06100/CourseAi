package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/services"
	"github.com/Grimmjow06100/course-ai/backend/internal/config"
	"github.com/Grimmjow06100/course-ai/backend/internal/db"
	httpdelivery "github.com/Grimmjow06100/course-ai/backend/internal/delivery/http"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/clock"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/cognito"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/postgres"
)

func run(logger *slog.Logger) error {
	appConfig, err := config.LoadAPI()
	if err != nil {
		return observability.StartupError("configuration_failed", err)
	}
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	processCtx, cancelProcesses := context.WithCancel(signalCtx)
	defer cancelProcesses()
	logger, shutdownTelemetry, err := observability.Start(processCtx, "course-ai-api", appConfig.App, appConfig.Telemetry, logger)
	if err != nil {
		return observability.StartupError("telemetry_setup_failed", err)
	}
	defer shutdownTelemetry()
	slog.SetDefault(logger)
	authenticator, err := cognito.NewCognito(processCtx, appConfig.Cognito.Issuer, appConfig.Cognito.ClientID)
	if err != nil {
		return observability.StartupError("cognito_setup_failed", err)
	}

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

	unitOfWork := postgres.NewUnitOfWork(pool)
	systemClock := clock.NewSystemClock()
	courseCatalogService := services.NewCourseCatalogService(unitOfWork)
	courseGenerationService := services.NewGenerationRequestService(
		unitOfWork,
		systemClock,
		services.CourseGeneratorConfig{
			QuestionnairePolicy: appConfig.Generation.Requirements.Policy(),
			MaxActivePerUser:    appConfig.Generation.Admission.MaxActivePerUser,
			MaxDailyPerUser:     appConfig.Generation.Admission.MaxDailyPerUser,
			MaxPendingJobs:      appConfig.Generation.Queue.MaxPendingJobs,
		},
	)
	router := httpdelivery.NewRouter(httpdelivery.RouterConfig{
		Logger:                    logger,
		CourseCatalogService:      courseCatalogService,
		GenerationCommandService:  courseGenerationService,
		GenerationQueryService:    courseGenerationService,
		GenerationTrackingService: courseGenerationService,
		Authenticator:             authenticator,
		AllowedOrigins:            appConfig.HTTP.AllowedOrigins,
		AppEnv:                    appConfig.App.Environment,
		MaxBodyBytes:              appConfig.HTTP.MaxBodyBytes,
		GenerationRateRequests:    appConfig.Generation.Admission.RateLimitRequests,
		GenerationRateWindow:      appConfig.Generation.Admission.RateLimitWindow,
		ReadyCheck:                func(ctx context.Context) error { return db.Ready(ctx, pool) },
	})
	server := &http.Server{
		Addr:              appConfig.HTTP.Address,
		Handler:           router,
		ReadHeaderTimeout: appConfig.HTTP.ReadHeaderTimeout,
		ReadTimeout:       appConfig.HTTP.ReadTimeout,
		WriteTimeout:      appConfig.HTTP.WriteTimeout,
		IdleTimeout:       appConfig.HTTP.IdleTimeout,
	}

	return runHTTP(signalCtx, server, appConfig.HTTP.ShutdownTimeout, logger)
}
