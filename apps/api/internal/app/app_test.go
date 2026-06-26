package app

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
)

func testConfig() config.Config {
	return config.Config{
		Env:                      "test",
		HTTPAddr:                 ":0",
		PublicURL:                "http://127.0.0.1:8080",
		DatabaseURL:              "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable",
		DBMaxOpenConns:           70,
		DBMaxIdleConns:           20,
		DBConnMaxLifetimeSeconds: 1800,
		DBConnMaxIdleTimeSeconds: 300,
		RedisURL:                 "redis://localhost:6379/0",
		JWTSecret:                "01234567890123456789012345678901",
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

func TestRouterMountsDBStatsInLocalEnv(t *testing.T) {
	cfg := testConfig()
	cfg.Env = "local"
	router := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), WithDBStats(func() sql.DBStats {
		return sql.DBStats{
			MaxOpenConnections: 70,
			OpenConnections:    8,
			InUse:              5,
			Idle:               3,
			WaitCount:          12,
			WaitDuration:       34 * time.Millisecond,
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/debug/dbstats", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var stats sql.DBStats
	if err := json.NewDecoder(rec.Body).Decode(&stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.MaxOpenConnections != 70 || stats.OpenConnections != 8 || stats.InUse != 5 || stats.Idle != 3 || stats.WaitCount != 12 {
		t.Fatalf("stats = %+v, want configured values", stats)
	}
	if stats.WaitDuration != 34*time.Millisecond {
		t.Fatalf("WaitDuration = %s, want 34ms", stats.WaitDuration)
	}
}

func TestRouterDoesNotMountDBStatsOutsideLocalEnv(t *testing.T) {
	cfg := testConfig()
	cfg.Env = "test"
	router := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), WithDBStats(func() sql.DBStats {
		return sql.DBStats{MaxOpenConnections: 70}
	}))

	req := httptest.NewRequest(http.MethodGet, "/debug/dbstats", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
