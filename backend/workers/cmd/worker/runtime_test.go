package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/config"
)

type testRunner struct{ run func(context.Context) error }

func (r testRunner) Run(ctx context.Context) error { return r.run(ctx) }

func TestWorkerStopsOnSignalAndUnexpectedExit(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"signal", false}, {"failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cfg := config.Config{Worker: config.DefaultWorkerConfig()}
			cfg.Worker.HealthAddress = "127.0.0.1:0"
			server := &http.Server{Addr: cfg.Worker.HealthAddress, ReadHeaderTimeout: time.Second}
			runner := testRunner{run: func(ctx context.Context) error {
				if tc.fail {
					return errors.New("executor failed")
				}
				cancel()
				<-ctx.Done()
				return nil
			}}
			err := runProcesses(ctx, ctx, cancel, server, runner, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if tc.fail && (err == nil || !strings.Contains(err.Error(), "executor failed")) {
				t.Fatalf("missing failure: %v", err)
			}
			if !tc.fail && err != nil {
				t.Fatalf("clean shutdown: %v", err)
			}
			if ctx.Err() == nil {
				t.Fatal("process context was not cancelled")
			}
		})
	}
}

func TestWorkerHealthDoesNotExposeDetailsOrBusinessRoutes(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var dependencyErr error
	h := healthHandler(ctx, func(context.Context) error { return dependencyErr })
	check := func(path string, want int) {
		t.Helper()
		recorder := httptest.NewRecorder()
		h.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != want || strings.Contains(recorder.Body.String(), "secret") {
			t.Fatalf("%s: %d %s", path, recorder.Code, recorder.Body.String())
		}
	}
	check("/health/ready", 200)
	check("/api/courses", 404)
	dependencyErr = errors.New("secret dependency error")
	check("/health/ready", 503)
	check("/health/live", 200)
	dependencyErr = nil
	cancel()
	check("/health/ready", 503)
}

func TestHealthServerBindFailureCancelsWorker(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	signalCtx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(signalCtx)
	defer cancel()
	stopped := make(chan struct{})
	runner := testRunner{run: func(ctx context.Context) error { <-ctx.Done(); close(stopped); return nil }}
	cfg := config.Config{Worker: config.DefaultWorkerConfig()}
	cfg.Worker.HealthAddress = listener.Addr().String()
	server := &http.Server{Addr: cfg.Worker.HealthAddress, ReadHeaderTimeout: time.Second}
	if err := runProcesses(ctx, signalCtx, cancel, server, runner, cfg, slog.New(slog.NewTextHandler(io.Discard, nil))); err == nil {
		t.Fatal("bind failure was hidden")
	}
	select {
	case <-stopped:
	default:
		t.Fatal("worker was not stopped with its health server")
	}
}
