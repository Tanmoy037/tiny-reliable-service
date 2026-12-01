package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpoints(t *testing.T) {
	a := newApp("test", "host", false, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := a.handler()
	for _, tc := range []struct{ path, message string }{
		{"/hello", "hello, world"},
		{"/hello?name=Ada", "hello, Ada"},
		{"/hello?name=" + strings.Repeat("a", 65), "hello, " + strings.Repeat("a", 64)},
	} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, tc.path, nil))
		var body map[string]string
		if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil || r.Code != http.StatusOK || body["message"] != tc.message || body["version"] != "test" || body["host"] != "host" {
			t.Errorf("%s: status=%d body=%s error=%v", tc.path, r.Code, r.Body.String(), err)
		}
	}
	for _, tc := range []struct {
		method, path string
		status       int
		body         string
	}{
		{http.MethodGet, "/healthz", 200, `{"status":"ok"}`},
		{http.MethodGet, "/readyz", 200, `{"status":"ready"}`},
		{http.MethodPost, "/crash", 404, ""},
	} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(tc.method, tc.path, nil))
		if r.Code != tc.status || (tc.body != "" && strings.TrimSpace(r.Body.String()) != tc.body) {
			t.Errorf("%s: status=%d body=%s", tc.path, r.Code, r.Body.String())
		}
	}
	a.draining.Store(true)
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if r.Code != 503 || strings.TrimSpace(r.Body.String()) != `{"status":"draining"}` {
		t.Errorf("draining: status=%d body=%s", r.Code, r.Body.String())
	}
}
