package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/config"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/db"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/auth"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/clock"
	httpinfra "github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/http"
	httpmiddlewares "github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/http/middlewares"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/postgres"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/service"
)

func run(logger *slog.Logger) error {
	appConfig, err := config.LoadAPI()
	if err != nil {
		return err
	}
	clerkConfig := auth.ClerkConfig{
		SecretKey:         appConfig.Clerk.SecretKey,
		AuthorizedParties: appConfig.Clerk.AuthorizedParties,
	}
	if err := auth.ConfigureClerk(clerkConfig); err != nil {
		return fmt.Errorf("configure Clerk: %w", err)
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

	unitOfWork := postgres.NewUnitOfWork(pool)
	systemClock := clock.NewSystemClock()
	courseCatalogService := service.NewCourseCatalogService(unitOfWork)
	courseGenerationService := service.NewGenerationRequestService(
		unitOfWork,
		systemClock,
		service.CourseGeneratorConfig{
			QuestionnairePolicy: appConfig.Generation.Requirements.Policy(),
			MaxActivePerUser:    appConfig.Generation.Admission.MaxActivePerUser,
			MaxDailyPerUser:     appConfig.Generation.Admission.MaxDailyPerUser,
			MaxPendingJobs:      appConfig.Generation.Queue.MaxPendingJobs,
		},
	)
	router := httpinfra.NewRouter(httpinfra.RouterConfig{
		CourseCatalogService:      courseCatalogService,
		GenerationCommandService:  courseGenerationService,
		GenerationQueryService:    courseGenerationService,
		GenerationTrackingService: courseGenerationService,
		Authentication:            httpmiddlewares.ClerkAuthentication(appConfig.Clerk.AuthorizedParties),
		AllowedOrigins:            appConfig.HTTP.AllowedOrigins,
		AppEnv:                    appConfig.App.Environment,
		MaxBodyBytes:              appConfig.HTTP.MaxBodyBytes,
		GenerationRateRequests:    appConfig.Generation.Admission.RateLimitRequests,
		GenerationRateWindow:      appConfig.Generation.Admission.RateLimitWindow,
		ReadyCheck:                pool.Ping,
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
