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

var (
	randomReader io.Reader = rand.Reader
)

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
