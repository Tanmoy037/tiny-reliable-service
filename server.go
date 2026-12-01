package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

type app struct {
	version, host string
	crashEnabled  bool
	draining      atomic.Bool
	logger        *slog.Logger
}

func newApp(version, host string, crashEnabled bool, logger *slog.Logger) *app {
	return &app{version: version, host: host, crashEnabled: crashEnabled, logger: logger}
}

func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if a.draining.Load() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "draining"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "world"
		}
		// Truncate by Unicode code points without cutting a UTF-8 sequence.
		if utf8.RuneCountInString(name) > 64 {
			name = string([]rune(name)[:64])
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "hello, " + name, "version": a.version, "host": a.host})
	})
	if a.crashEnabled {
		mux.HandleFunc("POST /crash", func(w http.ResponseWriter, r *http.Request) {
			a.logger.Error("crash requested")
			os.Exit(1)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(wrapped, r)
		a.logger.Info("request", "method", r.Method, "path", r.URL.Path, "status", wrapped.status, "duration_ms", time.Since(start).Milliseconds())
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
