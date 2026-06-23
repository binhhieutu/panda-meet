package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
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

	_, _, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return nil, openErr
		},
	})

	if !errors.Is(err, openErr) {
		t.Fatalf("composeApp() error = %v, want %v", err, openErr)
	}
}

func TestComposeAppClosesDatabaseWhenAuthEntClientIsNil(t *testing.T) {
	fakeDB := &fakeAppDatabase{}

	router, cleanup, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return fakeDB, nil
		},
	})

	if err == nil {
		t.Fatal("composeApp() error is nil, want auth ent client error")
	}
	if !strings.Contains(err.Error(), "auth ent client is nil") {
		t.Fatalf("composeApp() error = %v, want auth ent client context", err)
	}
	if fakeDB.closeCalls != 1 {
		t.Fatalf("database close calls = %d, want 1", fakeDB.closeCalls)
	}
	if router != nil {
		t.Fatal("composeApp() returned a handler after auth ent client error")
	}
	if cleanup != nil {
		t.Fatal("composeApp() returned cleanup after auth ent client error")
	}
}

func TestComposeAppClosesDatabaseWhenLiveKitTokenIssuerFails(t *testing.T) {
	cfg := testCompositionConfig()
	cfg.LiveKitURL = "http://127.0.0.1:7880"
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}

	_, _, err := composeApp(context.Background(), cfg, testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return fakeDB, nil
		},
	})

	if err == nil {
		t.Fatal("composeApp() error is nil, want livekit token issuer error")
	}
	if !strings.Contains(err.Error(), "create livekit token issuer") {
		t.Fatalf("composeApp() error = %v, want livekit token issuer context", err)
	}
	if fakeDB.closeCalls != 1 {
		t.Fatalf("database close calls = %d, want 1", fakeDB.closeCalls)
	}
}

func TestComposeAppClosesDatabaseWhenAuthHandlerFails(t *testing.T) {
	handlerErr := errors.New("handler failed")
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}

	_, _, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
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

func TestComposeAppClosesDatabaseWhenAuthRPCHandlerFails(t *testing.T) {
	handlerErr := errors.New("rpc handler failed")
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}

	_, _, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return fakeDB, nil
		},
		newAuthRPCHandler: func(*authmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
			return "", nil, handlerErr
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
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	authHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/me" {
			t.Fatalf("auth path = %s, want /api/auth/me", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	router, cleanup, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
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

func TestComposeAppMountsAuthRPCHandlerWithoutRealDatabase(t *testing.T) {
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	rpcCalled := false

	router, cleanup, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: func(context.Context, database.Config) (appDatabase, error) {
			return fakeDB, nil
		},
		newAuthRPCHandler: func(*authmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
			return "/panda.meet.v1.AuthService/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				rpcCalled = true
				w.WriteHeader(http.StatusNoContent)
			}), nil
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

	req := httptest.NewRequest(http.MethodPost, "/panda.meet.v1.AuthService/Login", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !rpcCalled {
		t.Fatalf("rpc status = %d called = %v, want 204 and called", rec.Code, rpcCalled)
	}
}
