package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	chatmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/chat"
	roommodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

func TestComposeAppMountsChatRPCHandlerWithoutRealDatabase(t *testing.T) {
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	rpcCalled := false

	router, cleanup, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
		newChatRPCHandler: func(*chatmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
			return "/panda.meet.v1.ChatService/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	req := httptest.NewRequest(http.MethodPost, "/panda.meet.v1.ChatService/ListMessages", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !rpcCalled {
		t.Fatalf("chat rpc status = %d called = %v, want 204 and called", rec.Code, rpcCalled)
	}
}

func TestComposeAppClosesDatabaseWhenChatRPCHandlerFails(t *testing.T) {
	handlerErr := errors.New("chat rpc handler failed")
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}

	_, _, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
		newChatRPCHandler: func(*chatmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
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

func TestComposeAppMountsChatWSHandlerWithoutRealDatabase(t *testing.T) {
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	wsCalled := false

	router, cleanup, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
		newChatWSHandler: func(hub *chatmodule.Hub, rooms *roommodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
			if hub == nil || rooms == nil || tokenMaker == nil {
				t.Fatalf("chat ws deps = hub %v rooms %v tokenMaker %v, want all set", hub, rooms, tokenMaker)
			}
			return "/ws", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				wsCalled = true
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

	req := httptest.NewRequest(http.MethodGet, "/ws", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !wsCalled {
		t.Fatalf("chat ws status = %d called = %v, want 204 and called", rec.Code, wsCalled)
	}
}

func TestComposeAppClosesDatabaseWhenChatWSHandlerFails(t *testing.T) {
	handlerErr := errors.New("chat ws handler failed")
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}

	_, _, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
		newChatWSHandler: func(*chatmodule.Hub, *roommodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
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
