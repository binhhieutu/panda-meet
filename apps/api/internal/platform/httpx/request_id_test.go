package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestRequestIDMiddlewareReplacesInvalidIncomingID(t *testing.T) {
	const invalidRequestID = "bad request id"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := RequestIDFromContext(r.Context())
		if requestID == "" {
			t.Fatal("request id is empty")
		}
		if requestID == invalidRequestID {
			t.Fatal("invalid request id was stored in context")
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", invalidRequestID)
	rec := httptest.NewRecorder()

	RequestIDMiddleware(next).ServeHTTP(rec, req)

	got := rec.Header().Get("X-Request-Id")
	if got == "" {
		t.Fatal("response request id is empty")
	}
	if got == invalidRequestID {
		t.Fatal("invalid request id was echoed")
	}
}

func TestRequestIDMiddlewareReplacesTooLongIncomingID(t *testing.T) {
	tooLongRequestID := strings.Repeat("a", 129)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := RequestIDFromContext(r.Context())
		if requestID == "" {
			t.Fatal("request id is empty")
		}
		if requestID == tooLongRequestID {
			t.Fatal("too-long request id was stored in context")
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", tooLongRequestID)
	rec := httptest.NewRecorder()

	RequestIDMiddleware(next).ServeHTTP(rec, req)

	got := rec.Header().Get("X-Request-Id")
	if got == "" {
		t.Fatal("response request id is empty")
	}
	if got == tooLongRequestID {
		t.Fatal("too-long request id was echoed")
	}
}

func TestRequestIDMiddlewareFailsWhenRequestIDGenerationFails(t *testing.T) {
	originalReader := randomReader
	randomReader = failingReader{}
	t.Cleanup(func() {
		randomReader = originalReader
	})
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	RequestIDMiddleware(next).ServeHTTP(rec, req)

	if called {
		t.Fatal("next handler was called after request id generation failed")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if rec.Header().Get("X-Request-Id") != "" {
		t.Fatalf("request id header = %q, want empty", rec.Header().Get("X-Request-Id"))
	}
	if !strings.Contains(rec.Body.String(), "request_id_unavailable") {
		t.Fatalf("body = %q, want request_id_unavailable", rec.Body.String())
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("random reader failed")
}
