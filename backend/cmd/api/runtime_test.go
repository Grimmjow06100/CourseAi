package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestHTTPRuntimeCancellationAndBindFailure(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runHTTP(ctx, &http.Server{Addr: "127.0.0.1:0", ReadHeaderTimeout: time.Second}, time.Second, logger); err != nil {
		t.Fatalf("cancelled API: %v", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := runHTTP(ctx, &http.Server{Addr: listener.Addr().String(), ReadHeaderTimeout: time.Second}, time.Second, logger); err == nil {
		t.Fatal("bind failure was hidden")
	}
}
