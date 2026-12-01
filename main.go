package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var version = "dev"

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check the local liveness endpoint")
	flag.Parse()
	port := envOrDefault("PORT", "8080")
	if *healthcheck {
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
		if err != nil {
			os.Exit(1)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	delay, err := time.ParseDuration(envOrDefault("SHUTDOWN_DELAY", "3s"))
	if err != nil || delay < 0 {
		logger.Error("invalid SHUTDOWN_DELAY", "value", os.Getenv("SHUTDOWN_DELAY"))
		os.Exit(1)
	}
	host, err := os.Hostname()
	if err != nil {
		logger.Error("hostname", "error", err)
		os.Exit(1)
	}
	app := newApp(envOrDefault("VERSION", version), host, os.Getenv("ENABLE_CRASH_ENDPOINT") == "true", logger)
	srv := &http.Server{
		Addr: ":" + port, Handler: app.handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	errs := make(chan error, 1)
	go func() { errs <- srv.ListenAndServe() }()
	logger.Info("server starting", "addr", srv.Addr, "version", app.version)
	select {
	case err := <-errs:
		if err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		app.draining.Store(true)
		logger.Info("draining", "delay", delay.String())
		time.Sleep(delay)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown failed", "error", err)
			os.Exit(1)
		}
		logger.Info("server stopped")
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
