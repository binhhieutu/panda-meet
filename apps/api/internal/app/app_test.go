package app

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
)

func testConfig() config.Config {
	return config.Config{
		Env:         "test",
		HTTPAddr:    ":0",
		PublicURL:   "http://127.0.0.1:8080",
		DatabaseURL: "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable",
		RedisURL:    "redis://localhost:6379/0",
		JWTSecret:   "01234567890123456789012345678901",
	}
}

func TestHealthzReturnsOK(t *testing.T) {
	router := NewRouter(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "ok\n" {
		t.Fatalf("body = %q, want ok newline", rec.Body.String())
	}
}

func TestReadyzReturnsOK(t *testing.T) {
	router := NewRouter(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRouterSetsRequestIDHeader(t *testing.T) {
	router := NewRouter(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatal("X-Request-Id header is empty")
	}
}

func TestRouterLogsRequestID(t *testing.T) {
	var logBuffer bytes.Buffer
	router := NewRouter(testConfig(), slog.New(slog.NewTextHandler(&logBuffer, nil)))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("X-Request-Id", "req-123")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	logOutput := logBuffer.String()
	if !strings.Contains(logOutput, "request_id") {
		t.Fatalf("log output missing request_id field: %q", logOutput)
	}
	if !strings.Contains(logOutput, "req-123") {
		t.Fatalf("log output missing request id value: %q", logOutput)
	}
}
