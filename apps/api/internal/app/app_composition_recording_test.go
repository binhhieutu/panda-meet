package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	recordingmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/recording"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

func TestComposeAppMountsRecordingRPCHandlerWithoutRealDatabase(t *testing.T) {
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	rpcCalled := false

	router, cleanup, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
		newRecordingRPCHandler: func(*recordingmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
			return "/panda.meet.v1.RecordingService/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	req := httptest.NewRequest(http.MethodPost, "/panda.meet.v1.RecordingService/ListRecordings", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !rpcCalled {
		t.Fatalf("recording rpc status = %d called = %v, want 204 and called", rec.Code, rpcCalled)
	}
}

func TestComposeAppClosesDatabaseWhenRecordingServiceFails(t *testing.T) {
	cfg := testCompositionConfig()
	cfg.S3PresignTTLSeconds = 0
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}

	_, _, err := composeApp(context.Background(), cfg, testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
	})

	if err == nil {
		t.Fatal("composeApp() error is nil, want recording service error")
	}
	if !strings.Contains(err.Error(), "create recording service") {
		t.Fatalf("composeApp() error = %v, want recording service context", err)
	}
	if fakeDB.closeCalls != 1 {
		t.Fatalf("database close calls = %d, want 1", fakeDB.closeCalls)
	}
}

func TestComposeAppClosesDatabaseWhenRecordingRPCHandlerFails(t *testing.T) {
	handlerErr := errors.New("recording rpc handler failed")
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}

	_, _, err := composeApp(context.Background(), testCompositionConfig(), testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
		newRecordingRPCHandler: func(*recordingmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error) {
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
