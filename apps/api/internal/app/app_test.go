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

func TestRouterMountsInjectedAuthHandler(t *testing.T) {
	router := NewRouter(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)), WithAuthHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/login" {
			t.Fatalf("auth path = %s, want /api/auth/login", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})))
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	healthReq := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthRec := httptest.NewRecorder()
	router.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", healthRec.Code, http.StatusOK)
	}
}

func TestRouterMountsInjectedWSHandler(t *testing.T) {
	wsCalled := false
	router := NewRouter(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)), WithWSHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wsCalled = true
		if r.URL.Path != "/ws" {
			t.Fatalf("ws path = %s, want /ws", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})))
	req := httptest.NewRequest(http.MethodGet, "/ws", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !wsCalled {
		t.Fatalf("ws status = %d called = %v, want 204 and called", rec.Code, wsCalled)
	}
}
