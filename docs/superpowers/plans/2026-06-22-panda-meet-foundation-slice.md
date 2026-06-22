# Panda Meet Foundation Slice Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create the first runnable reusable Go API skeleton for Panda Meet with config, health/readiness, auth primitives, request helpers, local Docker foundation, and smoke documentation.

**Architecture:** Add a new nested Go module under `apps/api` so the new Panda Meet skeleton can grow beside the existing migration reference without breaking parity code. The first slice uses `net/http`, small platform packages, and focused tests; subsequent plans add Ent/PostgreSQL models, ConnectRPC contracts, realtime, LiveKit/TURN, recording, and the React/Vite demo.

**Tech Stack:** Go 1.26, `net/http`, `log/slog`, `caarlos0/env`, `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, Docker Compose, PostgreSQL, Redis, OpenObserve.

---

## Scope Check

The approved spec spans several independent subsystems. Split it into implementation plans so each plan produces working, testable software.

This plan covers:

- New Panda Meet API module under `apps/api`.
- Config loading and validation.
- HTTP app composition with `/healthz` and `/readyz`.
- Password hashing and JWT access-token primitives.
- Request ID middleware and JSON error responses.
- Root Makefile commands for the new API module.
- Local Docker Compose foundation with API, PostgreSQL, Redis, and OpenObserve.
- A smoke script and foundation runbook.

Separate plans should cover:

- Ent schemas, Atlas migrations, repositories, and seed data.
- ConnectRPC proto contracts and generated clients.
- Auth, workspace, member, room, chat, and call control modules.
- WebSocket realtime fanout through Redis.
- LiveKit, embedded TURN, egress recording, and MinIO storage.
- React/Vite demo app and end-to-end browser smoke flow.

## File Structure

Create:

- `apps/api/go.mod` - nested Go module for the reusable backend skeleton.
- `apps/api/cmd/api/main.go` - API process entrypoint and signal handling.
- `apps/api/internal/app/app.go` - HTTP router and server lifecycle.
- `apps/api/internal/app/app_test.go` - health/readiness handler tests.
- `apps/api/internal/config/config.go` - environment config parsing and validation.
- `apps/api/internal/config/config_test.go` - config validation tests.
- `apps/api/internal/platform/auth/password.go` - password hashing and verification.
- `apps/api/internal/platform/auth/password_test.go` - password behavior tests.
- `apps/api/internal/platform/auth/jwt.go` - JWT access-token issue and verify logic.
- `apps/api/internal/platform/auth/jwt_test.go` - JWT behavior tests.
- `apps/api/internal/platform/httpx/request_id.go` - request correlation middleware.
- `apps/api/internal/platform/httpx/request_id_test.go` - request ID tests.
- `apps/api/internal/platform/httpx/errors.go` - JSON error writer.
- `apps/api/internal/platform/httpx/errors_test.go` - error response tests.
- `apps/api/.env.example` - local API environment sample.
- `apps/api/Dockerfile` - production-shaped API image build.
- `docker-compose.panda.yml` - local foundation stack for the new project.
- `scripts/panda-smoke.ps1` - Windows-friendly health smoke script.
- `docs/panda-meet/foundation-runbook.md` - runbook for the first slice.

Modify:

- `Makefile` - add Panda Meet API targets without removing existing migration targets.

## Task 1: API Module, Config, And Health Endpoints

**Files:**

- Create: `apps/api/go.mod`
- Create: `apps/api/cmd/api/main.go`
- Create: `apps/api/internal/app/app.go`
- Create: `apps/api/internal/app/app_test.go`
- Create: `apps/api/internal/config/config.go`
- Create: `apps/api/internal/config/config_test.go`
- Modify: `Makefile`

- [ ] **Step 1: Write the config tests**

Create `apps/api/internal/config/config_test.go`:

```go
package config

import "testing"

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("PUBLIC_URL", "http://127.0.0.1:9090")
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Env != "test" {
		t.Fatalf("Env = %q, want test", cfg.Env)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("HTTPAddr = %q, want :9090", cfg.HTTPAddr)
	}
	if cfg.PublicURL != "http://127.0.0.1:9090" {
		t.Fatalf("PublicURL = %q", cfg.PublicURL)
	}
}

func TestValidateRejectsShortJWTSecret(t *testing.T) {
	cfg := Config{
		Env:         "test",
		HTTPAddr:    ":8080",
		PublicURL:   "http://127.0.0.1:8080",
		DatabaseURL: "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable",
		RedisURL:    "redis://localhost:6379/0",
		JWTSecret:   "short",
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}
```

- [ ] **Step 2: Write the HTTP app tests**

Create `apps/api/internal/app/app_test.go`:

```go
package app

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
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
```

- [ ] **Step 3: Run the tests and verify they fail**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test ./..."
```

Expected: FAIL because `apps/api/go.mod`, `Load`, and `NewRouter` do not exist.

- [ ] **Step 4: Create the Go module and dependencies**

Run:

```powershell
rtk powershell -NoProfile -Command "New-Item -ItemType Directory -Force apps/api | Out-Null; Set-Location apps/api; go mod init github.com/binhhieutu/panda-meet/apps/api; go get github.com/caarlos0/env/v11"
```

Expected: `apps/api/go.mod` exists and contains module `github.com/binhhieutu/panda-meet/apps/api`.

- [ ] **Step 5: Add config loading**

Create `apps/api/internal/config/config.go`:

```go
package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env         string `env:"APP_ENV" envDefault:"local"`
	HTTPAddr    string `env:"HTTP_ADDR" envDefault:":8080"`
	PublicURL   string `env:"PUBLIC_URL" envDefault:"http://127.0.0.1:8080"`
	DatabaseURL string `env:"DATABASE_URL,required"`
	RedisURL    string `env:"REDIS_URL,required"`
	JWTSecret   string `env:"JWT_SECRET,required"`
}

func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return errors.New("HTTP_ADDR must not be empty")
	}
	if strings.TrimSpace(c.PublicURL) == "" {
		return errors.New("PUBLIC_URL must not be empty")
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return errors.New("DATABASE_URL must not be empty")
	}
	if strings.TrimSpace(c.RedisURL) == "" {
		return errors.New("REDIS_URL must not be empty")
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	return nil
}
```

- [ ] **Step 6: Add the app shell and process entrypoint**

Create `apps/api/internal/app/app.go`:

```go
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
)

func NewRouter(cfg config.Config, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ready\n"))
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	return logRequests(logger, mux)
}

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           NewRouter(cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		logger.Info("api listening", slog.String("addr", cfg.HTTPAddr), slog.String("env", cfg.Env))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
			return
		}
		errc <- nil
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown api server: %w", err)
		}
		return nil
	}
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("duration", time.Since(started)),
		)
	})
}
```

Create `apps/api/cmd/api/main.go`:

```go
package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/binhhieutu/panda-meet/apps/api/internal/app"
	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: cfg.Env != "local",
	}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg, logger); err != nil {
		logger.Error("api exited", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
```

- [ ] **Step 7: Add root Makefile targets**

Append to `Makefile`:

```makefile

PANDA_API_DIR := apps/api

.PHONY: panda-api-test panda-api-run panda-api-tidy

panda-api-test:
	cd $(PANDA_API_DIR) && go test ./...

panda-api-run:
	cd $(PANDA_API_DIR) && go run ./cmd/api

panda-api-tidy:
	cd $(PANDA_API_DIR) && go mod tidy
```

- [ ] **Step 8: Run tests and tidy**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go mod tidy; go test ./..."
```

Expected: PASS for `internal/app` and `internal/config`.

- [ ] **Step 9: Commit**

Run:

```powershell
rtk git add apps/api Makefile
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add panda api foundation shell"
```

Expected: one commit containing the new API module, config, health endpoints, and Makefile targets.

## Task 2: Password And JWT Auth Primitives

**Files:**

- Create: `apps/api/internal/platform/auth/password.go`
- Create: `apps/api/internal/platform/auth/password_test.go`
- Create: `apps/api/internal/platform/auth/jwt.go`
- Create: `apps/api/internal/platform/auth/jwt_test.go`

- [ ] **Step 1: Write password tests**

Create `apps/api/internal/platform/auth/password_test.go`:

```go
package auth

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("PandaMeet123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == "PandaMeet123!" {
		t.Fatal("hash must not equal the plain password")
	}
	if err := VerifyPassword(hash, "PandaMeet123!"); err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
}

func TestHashPasswordRejectsShortPassword(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("HashPassword() error = nil, want error")
	}
}

func TestVerifyPasswordRejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("PandaMeet123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if err := VerifyPassword(hash, "WrongPassword123!"); err == nil {
		t.Fatal("VerifyPassword() error = nil, want error")
	}
}
```

- [ ] **Step 2: Write JWT tests**

Create `apps/api/internal/platform/auth/jwt_test.go`:

```go
package auth

import (
	"testing"
	"time"
)

func TestIssueAndVerifyAccessToken(t *testing.T) {
	maker, err := NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	maker.now = func() time.Time { return time.Unix(1000, 0).UTC() }

	token, err := maker.IssueAccessToken(TokenSubject{
		UserID:      "user-1",
		WorkspaceID: "workspace-1",
		Email:       "alice@panda.test",
	}, time.Hour)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	claims, err := maker.VerifyAccessToken(token)
	if err != nil {
		t.Fatalf("VerifyAccessToken() error = %v", err)
	}
	if claims.UserID != "user-1" || claims.WorkspaceID != "workspace-1" || claims.Email != "alice@panda.test" {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestVerifyAccessTokenRejectsWrongSecret(t *testing.T) {
	maker, err := NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	token, err := maker.IssueAccessToken(TokenSubject{
		UserID:      "user-1",
		WorkspaceID: "workspace-1",
		Email:       "alice@panda.test",
	}, time.Hour)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	other, err := NewTokenMaker("abcdefghijabcdefghijabcdefghijab", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	if _, err := other.VerifyAccessToken(token); err == nil {
		t.Fatal("VerifyAccessToken() error = nil, want error")
	}
}
```

- [ ] **Step 3: Run the tests and verify they fail**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test ./internal/platform/auth"
```

Expected: FAIL because the auth package does not exist.

- [ ] **Step 4: Add auth dependencies**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go get github.com/golang-jwt/jwt/v5 golang.org/x/crypto/bcrypt"
```

Expected: `apps/api/go.mod` includes JWT and bcrypt dependencies.

- [ ] **Step 5: Add password hashing**

Create `apps/api/internal/platform/auth/password.go`:

```go
package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var ErrPasswordTooShort = errors.New("password must be at least 8 characters")

func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", ErrPasswordTooShort
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func VerifyPassword(hash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
```

- [ ] **Step 6: Add JWT access-token logic**

Create `apps/api/internal/platform/auth/jwt.go`:

```go
package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid access token")

type TokenSubject struct {
	UserID      string
	WorkspaceID string
	Email       string
}

type AccessClaims struct {
	UserID      string `json:"uid"`
	WorkspaceID string `json:"wid"`
	Email       string `json:"email"`
	jwt.RegisteredClaims
}

type TokenMaker struct {
	secret []byte
	issuer string
	now    func() time.Time
}

func NewTokenMaker(secret string, issuer string) (*TokenMaker, error) {
	if len(secret) < 32 {
		return nil, errors.New("jwt secret must be at least 32 characters")
	}
	return &TokenMaker{
		secret: []byte(secret),
		issuer: issuer,
		now:    time.Now,
	}, nil
}

func (m *TokenMaker) IssueAccessToken(subject TokenSubject, ttl time.Duration) (string, error) {
	if subject.UserID == "" || subject.WorkspaceID == "" || subject.Email == "" {
		return "", errors.New("token subject fields must not be empty")
	}
	issuedAt := m.now().UTC()
	claims := AccessClaims{
		UserID:      subject.UserID,
		WorkspaceID: subject.WorkspaceID,
		Email:       subject.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   subject.UserID,
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(issuedAt.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *TokenMaker) VerifyAccessToken(raw string) (AccessClaims, error) {
	claims := &AccessClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithExpirationRequired())
	if err != nil {
		return AccessClaims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if !token.Valid {
		return AccessClaims{}, ErrInvalidToken
	}
	return *claims, nil
}
```

- [ ] **Step 7: Run tests and tidy**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go mod tidy; go test ./..."
```

Expected: PASS for all current `apps/api` packages.

- [ ] **Step 8: Commit**

Run:

```powershell
rtk git add apps/api
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add auth primitives"
```

Expected: one commit containing password hashing and JWT access-token primitives.

## Task 3: Request ID Middleware And JSON Error Responses

**Files:**

- Create: `apps/api/internal/platform/httpx/request_id.go`
- Create: `apps/api/internal/platform/httpx/request_id_test.go`
- Create: `apps/api/internal/platform/httpx/errors.go`
- Create: `apps/api/internal/platform/httpx/errors_test.go`
- Modify: `apps/api/internal/app/app.go`
- Modify: `apps/api/internal/app/app_test.go`

- [ ] **Step 1: Write request ID tests**

Create `apps/api/internal/platform/httpx/request_id_test.go`:

```go
package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDMiddlewareKeepsIncomingID(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := RequestIDFromContext(r.Context()); got != "req-123" {
			t.Fatalf("request id = %q, want req-123", got)
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", "req-123")
	rec := httptest.NewRecorder()

	RequestIDMiddleware(next).ServeHTTP(rec, req)

	if rec.Header().Get("X-Request-Id") != "req-123" {
		t.Fatalf("response request id = %q", rec.Header().Get("X-Request-Id"))
	}
}

func TestRequestIDMiddlewareGeneratesID(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RequestIDFromContext(r.Context()) == "" {
			t.Fatal("request id is empty")
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	RequestIDMiddleware(next).ServeHTTP(rec, req)

	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatal("response request id is empty")
	}
}
```

- [ ] **Step 2: Write JSON error tests**

Create `apps/api/internal/platform/httpx/errors_test.go`:

```go
package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()

	WriteError(rec, Error{
		Status:  http.StatusUnauthorized,
		Code:    "unauthorized",
		Message: "login required",
	})

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body["code"] != "unauthorized" || body["message"] != "login required" {
		t.Fatalf("body = %+v", body)
	}
}
```

- [ ] **Step 3: Run the tests and verify they fail**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test ./internal/platform/httpx"
```

Expected: FAIL because the `httpx` package does not exist.

- [ ] **Step 4: Add request ID middleware**

Create `apps/api/internal/platform/httpx/request_id.go`:

```go
package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
)

const (
	requestIDHeader    = "X-Request-Id"
	maxRequestIDLength = 128
)

type requestIDKey struct{}

var randomReader io.Reader = rand.Reader

func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := strings.TrimSpace(r.Header.Get(requestIDHeader))
		if !isValidRequestID(requestID) {
			var err error
			requestID, err = newRequestID()
			if err != nil {
				WriteError(w, Error{
					Status:  http.StatusInternalServerError,
					Code:    "request_id_unavailable",
					Message: "request id generation failed",
				})
				return
			}
		}
		w.Header().Set(requestIDHeader, requestID)
		ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)
	return requestID
}

func newRequestID() (string, error) {
	var b [16]byte
	if _, err := io.ReadFull(randomReader, b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func isValidRequestID(requestID string) bool {
	if requestID == "" || len(requestID) > maxRequestIDLength {
		return false
	}
	for i := 0; i < len(requestID); i++ {
		if !isValidRequestIDByte(requestID[i]) {
			return false
		}
	}
	return true
}

func isValidRequestIDByte(ch byte) bool {
	return ch >= 'a' && ch <= 'z' ||
		ch >= 'A' && ch <= 'Z' ||
		ch >= '0' && ch <= '9' ||
		ch == '.' ||
		ch == '_' ||
		ch == ':' ||
		ch == '-'
}
```

- [ ] **Step 5: Add JSON error writer**

Create `apps/api/internal/platform/httpx/errors.go`:

```go
package httpx

import (
	"encoding/json"
	"net/http"
)

type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteError(w http.ResponseWriter, err Error) {
	status := err.Status
	if status == 0 {
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"code":    err.Code,
		"message": err.Message,
	})
}
```

- [ ] **Step 6: Wire request ID middleware into the app router**

Change `apps/api/internal/app/app.go` imports to include:

```go
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/httpx"
```

Change the return statement in `NewRouter`:

```go
	return httpx.RequestIDMiddleware(logRequests(logger, mux))
```

Change `logRequests` to include request ID:

```go
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("http request",
			slog.String("request_id", httpx.RequestIDFromContext(r.Context())),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("duration", time.Since(started)),
		)
	})
}
```

- [ ] **Step 7: Extend app tests for request ID header**

Add this test to `apps/api/internal/app/app_test.go`:

```go
func TestRouterSetsRequestIDHeader(t *testing.T) {
	router := NewRouter(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatal("X-Request-Id header is empty")
	}
}
```

- [ ] **Step 8: Run tests**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test ./..."
```

Expected: PASS for all current `apps/api` packages.

- [ ] **Step 9: Commit**

Run:

```powershell
rtk git add apps/api
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add api request helpers"
```

Expected: one commit containing request correlation and JSON error helpers.

## Task 4: Local Docker Foundation

**Files:**

- Create: `apps/api/.env.example`
- Create: `apps/api/Dockerfile`
- Create: `docker-compose.panda.yml`

- [ ] **Step 1: Add the API environment sample**

Create `apps/api/.env.example`:

```dotenv
APP_ENV=local
HTTP_ADDR=:8080
PUBLIC_URL=http://127.0.0.1:8080
DATABASE_URL=postgres://postgres:postgres@postgres:5432/panda_meet?sslmode=disable
REDIS_URL=redis://redis:6379/0
JWT_SECRET=local-dev-secret-change-me-32-chars
```

- [ ] **Step 2: Add the API Dockerfile**

Create `apps/api/Dockerfile`:

```dockerfile
FROM golang:1.26-alpine AS build

WORKDIR /src
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/panda-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/panda-api /panda-api
EXPOSE 8080
ENTRYPOINT ["/panda-api"]
```

- [ ] **Step 3: Add the local Compose foundation**

Create `docker-compose.panda.yml`:

```yaml
services:
  panda-api:
    build:
      context: .
      dockerfile: apps/api/Dockerfile
    environment:
      APP_ENV: local
      HTTP_ADDR: :8080
      PUBLIC_URL: http://127.0.0.1:8080
      DATABASE_URL: postgres://postgres:postgres@postgres:5432/panda_meet?sslmode=disable
      REDIS_URL: redis://redis:6379/0
      JWT_SECRET: local-dev-secret-change-me-32-chars
    ports:
      - "127.0.0.1:8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy

  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: panda_meet
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "127.0.0.1:5433:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d panda_meet"]
      interval: 5s
      timeout: 3s
      retries: 10
    volumes:
      - panda_postgres:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "127.0.0.1:6380:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 10

  openobserve:
    image: public.ecr.aws/zinclabs/openobserve:v0.90.3
    environment:
      ZO_ROOT_USER_EMAIL: admin@panda.local
      ZO_ROOT_USER_PASSWORD: PandaMeet123!
    ports:
      - "127.0.0.1:5080:5080"
    volumes:
      - panda_openobserve:/data

volumes:
  panda_postgres:
  panda_openobserve:
```

- [ ] **Step 4: Validate Compose config**

Run:

```powershell
rtk docker compose -f docker-compose.panda.yml config
```

Expected: Docker Compose prints the merged config without validation errors.

- [ ] **Step 5: Build the API image**

Run:

```powershell
rtk docker compose -f docker-compose.panda.yml build panda-api
```

Expected: image build completes and produces the `panda-api` service image.

- [ ] **Step 6: Commit**

Run:

```powershell
rtk git add apps/api/.env.example apps/api/Dockerfile docker-compose.panda.yml
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "chore: add panda local foundation stack"
```

Expected: one commit containing Docker foundation files.

## Task 5: Smoke Script And Foundation Runbook

**Files:**

- Create: `scripts/panda-smoke.ps1`
- Create: `docs/panda-meet/foundation-runbook.md`
- Modify: `Makefile`

- [ ] **Step 1: Add a Windows smoke script**

Create `scripts/panda-smoke.ps1`:

```powershell
$ErrorActionPreference = "Stop"

$baseUrl = $env:PANDA_API_URL
if ([string]::IsNullOrWhiteSpace($baseUrl)) {
  $baseUrl = "http://127.0.0.1:8080"
}

$health = Invoke-WebRequest -Uri "$baseUrl/healthz" -UseBasicParsing
if ($health.StatusCode -ne 200 -or $health.Content -ne "ok`n") {
  throw "healthz failed with status $($health.StatusCode) and body '$($health.Content)'"
}

$ready = Invoke-WebRequest -Uri "$baseUrl/readyz" -UseBasicParsing
if ($ready.StatusCode -ne 200) {
  throw "readyz failed with status $($ready.StatusCode)"
}

Write-Host "panda foundation smoke passed"
```

- [ ] **Step 2: Add Makefile smoke targets**

Append to `Makefile`:

```makefile

.PHONY: panda-compose-config panda-smoke

panda-compose-config:
	docker compose -f docker-compose.panda.yml config

panda-smoke:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

- [ ] **Step 3: Add the foundation runbook**

Create `docs/panda-meet/foundation-runbook.md`:

````markdown
# Panda Meet Foundation Runbook

## Local API

Run tests:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test ./..."
```

Run the API directly:

```powershell
rtk powershell -NoProfile -Command "$env:APP_ENV='local'; $env:HTTP_ADDR=':8080'; $env:PUBLIC_URL='http://127.0.0.1:8080'; $env:DATABASE_URL='postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable'; $env:REDIS_URL='redis://localhost:6380/0'; $env:JWT_SECRET='local-dev-secret-change-me-32-chars'; Set-Location apps/api; go run ./cmd/api"
```

Smoke test:

```powershell
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

## Docker Foundation

Validate Compose:

```powershell
rtk docker compose -f docker-compose.panda.yml config
```

Start the foundation stack:

```powershell
rtk docker compose -f docker-compose.panda.yml up --build
```

OpenObserve is available at `http://127.0.0.1:5080`.

Credentials:

- Email: `admin@panda.local`
- Password: `PandaMeet123!`

## Current Slice

This slice proves the reusable backend skeleton can boot, validate config, expose health/readiness endpoints, hash passwords, issue JWT access tokens, and run inside a local Compose stack.
````

- [ ] **Step 4: Run tests and smoke script**

Run:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test ./..."
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

Expected: Go tests pass. Smoke passes when the API is running at `http://127.0.0.1:8080`; if the API is not running, the smoke script fails with a connection error.

- [ ] **Step 5: Commit**

Run:

```powershell
rtk git add Makefile scripts/panda-smoke.ps1 docs/panda-meet/foundation-runbook.md
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "docs: add panda foundation runbook"
```

Expected: one commit containing the smoke script, runbook, and Makefile smoke targets.

## Plan Review

Spec coverage in this plan:

- Covers reusable Go API shell, config validation, graceful HTTP service shape, auth primitives, request correlation, local Docker foundation, OpenObserve service entrypoint, smoke script, and runbook.
- Splits database modeling, ConnectRPC, WebSocket, LiveKit/TURN, recording/egress, MinIO, and React/Vite demo into separate plans because those are independent subsystems with their own tests and runtime checks.

Type consistency decisions:

- New module import path is `github.com/binhhieutu/panda-meet/apps/api`.
- Local API HTTP address is `:8080`.
- Local host URL is `http://127.0.0.1:8080`.
- Local PostgreSQL host port is `5433` to avoid colliding with the existing migration compose file.
- Local Redis host port is `6380` to avoid colliding with the existing migration compose file.
- Request ID header is `X-Request-Id`.

Verification commands for the whole plan:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test ./..."
rtk docker compose -f docker-compose.panda.yml config
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```
