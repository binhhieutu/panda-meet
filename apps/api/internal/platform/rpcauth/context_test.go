package rpcauth

import (
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

func TestAuthenticateReturnsClaimsFromValidBearerToken(t *testing.T) {
	tokenMaker := testTokenMaker(t)
	userID := uuid.New()
	workspaceID := uuid.New()
	email := "alice@panda.test"
	token := issueAccessToken(t, tokenMaker, platformauth.TokenSubject{
		UserID:      userID.String(),
		WorkspaceID: workspaceID.String(),
		Email:       email,
	})

	claims, err := Authenticate(authHeader("Bearer "+token), tokenMaker)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if claims.UserID != userID || claims.WorkspaceID != workspaceID || claims.Email != email {
		t.Fatalf("claims = %+v, want user/workspace/email from token", claims)
	}
}

func TestAuthenticateRejectsMissingWrongOrInvalidBearerToken(t *testing.T) {
	tokenMaker := testTokenMaker(t)
	validToken := issueAccessToken(t, tokenMaker, platformauth.TokenSubject{
		UserID:      uuid.New().String(),
		WorkspaceID: uuid.New().String(),
		Email:       "alice@panda.test",
	})
	cases := []struct {
		name       string
		headers    http.Header
		tokenMaker *platformauth.TokenMaker
	}{
		{name: "missing", headers: http.Header{}, tokenMaker: tokenMaker},
		{name: "wrong scheme", headers: authHeader("Basic " + validToken), tokenMaker: tokenMaker},
		{name: "missing token", headers: authHeader("Bearer"), tokenMaker: tokenMaker},
		{name: "invalid token", headers: authHeader("Bearer not-a-token"), tokenMaker: tokenMaker},
		{name: "nil token maker", headers: authHeader("Bearer " + validToken)},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Authenticate(tt.headers, tt.tokenMaker)
			assertUnauthenticated(t, err)
		})
	}
}

func TestAuthenticateRejectsTokenWithMalformedUserID(t *testing.T) {
	tokenMaker := testTokenMaker(t)
	token := issueAccessToken(t, tokenMaker, platformauth.TokenSubject{
		UserID:      "not-a-uuid",
		WorkspaceID: uuid.New().String(),
		Email:       "alice@panda.test",
	})

	_, err := Authenticate(authHeader("Bearer "+token), tokenMaker)
	assertUnauthenticated(t, err)
}

func TestAuthenticateRejectsTokenWithMalformedWorkspaceID(t *testing.T) {
	tokenMaker := testTokenMaker(t)
	token := issueAccessToken(t, tokenMaker, platformauth.TokenSubject{
		UserID:      uuid.New().String(),
		WorkspaceID: "not-a-uuid",
		Email:       "alice@panda.test",
	})

	_, err := Authenticate(authHeader("Bearer "+token), tokenMaker)
	assertUnauthenticated(t, err)
}

func testTokenMaker(t *testing.T) *platformauth.TokenMaker {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	return maker
}

func issueAccessToken(t *testing.T, maker *platformauth.TokenMaker, subject platformauth.TokenSubject) string {
	t.Helper()
	token, err := maker.IssueAccessToken(subject, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	return token
}

func authHeader(value string) http.Header {
	headers := http.Header{}
	headers.Set("Authorization", value)
	return headers
}

func assertUnauthenticated(t *testing.T, err error) {
	t.Helper()
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("Authenticate() code = %s, want %s (err %v)", connect.CodeOf(err), connect.CodeUnauthenticated, err)
	}
}
