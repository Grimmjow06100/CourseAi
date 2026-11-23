package db

import (
	"context"
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var postgresEnumTypes = []string{
	"course_generation_status",
	"generation_pipeline_status",
	"course_language",
	"lesson_type",
	"level",
	"activity_difficulty",
	"exercise_type",
	"quiz_type",
	"generation_job_status",
	"generation_job_kind",
}

func Open(ctx context.Context, databaseConfig config.DatabaseConfig) (*pgxpool.Pool, error) {
	if err := databaseConfig.Validate(); err != nil {
		return nil, fmt.Errorf("invalid database configuration: %w", err)
	}
	poolConfig, err := pgxpool.ParseConfig(databaseConfig.URL)
	if err != nil {
		return nil, fmt.Errorf("parse database configuration: %w", err)
	}

	poolConfig.MaxConns = databaseConfig.MaxConnections
	poolConfig.MinConns = databaseConfig.MinConnections
	poolConfig.MaxConnIdleTime = databaseConfig.MaxConnectionIdle
	poolConfig.MaxConnLifetime = databaseConfig.MaxConnectionLife
	poolConfig.HealthCheckPeriod = databaseConfig.HealthCheckPeriod
	previousAfterConnect := poolConfig.AfterConnect
	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		if previousAfterConnect != nil {
			if err := previousAfterConnect(ctx, conn); err != nil {
				return err
			}
		}
		return registerPostgresEnumTypes(ctx, conn)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("échec de création du pool pgx: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("impossible de pinger la BDD: %w", err)
	}

	return pool, nil
}

func registerPostgresEnumTypes(ctx context.Context, conn *pgx.Conn) error {
	if _, err := conn.LoadTypes(ctx, postgresEnumTypes); err != nil {
		return fmt.Errorf("load PostgreSQL enum types: %w", err)
	}
	return nil
}
