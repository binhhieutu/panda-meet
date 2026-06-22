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

func TestNewRequestIDFallbackIsUnique(t *testing.T) {
	originalReader := randomReader
	randomReader = failingReader{}
	t.Cleanup(func() {
		randomReader = originalReader
	})

	first := newRequestID()
	second := newRequestID()

	assertSafeRequestID(t, first)
	assertSafeRequestID(t, second)
	if first == second {
		t.Fatalf("fallback request ids are not unique: %q", first)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("random reader failed")
}

func assertSafeRequestID(t *testing.T, requestID string) {
	t.Helper()
	if requestID == "" {
		t.Fatal("request id is empty")
	}
	if len(requestID) > 128 {
		t.Fatalf("request id length = %d, want <= 128", len(requestID))
	}
	for _, ch := range requestID {
		if !isSafeRequestIDChar(ch) {
			t.Fatalf("request id %q contains unsafe char %q", requestID, ch)
		}
	}
}

func isSafeRequestIDChar(ch rune) bool {
	return ch >= 'a' && ch <= 'z' ||
		ch >= 'A' && ch <= 'Z' ||
		ch >= '0' && ch <= '9' ||
		ch == '.' ||
		ch == '_' ||
		ch == ':' ||
		ch == '-'
}
