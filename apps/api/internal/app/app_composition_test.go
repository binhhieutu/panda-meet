package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/auth"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/database"
)

func TestComposeAppRejectsInvalidTokenMaker(t *testing.T) {
	cfg := testConfig()
	cfg.JWTSecret = "short"
	opened := false

	_, _, err := composeApp(context.Background(), cfg, testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			opened = true
			return &fakeAppDatabase{}, nil
		},
	})

	if err == nil {
		t.Fatal("composeApp() error is nil, want token maker error")
	}
	if !strings.Contains(err.Error(), "token maker") {
		t.Fatalf("composeApp() error = %v, want token maker context", err)
	}
	if opened {
		t.Fatal("database opened before invalid token maker was rejected")
	}
}

func TestComposeAppReturnsDatabaseOpenError(t *testing.T) {
	openErr := errors.New("open failed")

	_, _, err := composeApp(context.Background(), testConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return nil, openErr
		},
	})

	if !errors.Is(err, openErr) {
		t.Fatalf("composeApp() error = %v, want %v", err, openErr)
	}
}

func TestComposeAppClosesDatabaseWhenAuthHandlerFails(t *testing.T) {
	handlerErr := errors.New("handler failed")
	fakeDB := &fakeAppDatabase{}

	_, _, err := composeApp(context.Background(), testConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return fakeDB, nil
		},
		newAuthHandler: func(*authmodule.Service, *platformauth.TokenMaker) (http.Handler, error) {
			return nil, handlerErr
		},
	})

	if !errors.Is(err, handlerErr) {
		t.Fatalf("composeApp() error = %v, want %v", err, handlerErr)
	}
	if fakeDB.closeCalls != 1 {
		t.Fatalf("database close calls = %d, want 1", fakeDB.closeCalls)
	}
}

func TestComposeAppMountsAuthHandlerWithoutRealDatabase(t *testing.T) {
	fakeDB := &fakeAppDatabase{}
	authHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/me" {
			t.Fatalf("auth path = %s, want /api/auth/me", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	router, cleanup, err := composeApp(context.Background(), testConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return fakeDB, nil
		},
		newAuthHandler: func(*authmodule.Service, *platformauth.TokenMaker) (http.Handler, error) {
			return authHandler, nil
		},
	})
	if err != nil {
		t.Fatalf("composeApp() error = %v", err)
	}
	defer func() {
		if err := cleanup(); err != nil {
			t.Fatalf("cleanup() error = %v", err)
		}
	}()

	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type fakeAppDatabase struct {
	closeCalls int
}

func (d *fakeAppDatabase) authClient() authEntClient {
	return nil
}

func (d *fakeAppDatabase) Close() error {
	d.closeCalls++
	return nil
}
