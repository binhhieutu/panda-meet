package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

func TestHandlerLoginReturnsSessionWithoutPasswordHash(t *testing.T) {
	user := testUser()
	service := &fakeAuthService{session: Session{AccessToken: "access", RefreshToken: "refresh", User: user}}
	rec := serveAuth(t, service, http.MethodPost, "/api/auth/login", map[string]string{
		"workspace_id": user.WorkspaceID.String(),
		"email":        user.Email,
		"password":     "secret",
	}, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if service.loginInput.WorkspaceID != user.WorkspaceID || service.loginInput.Email != user.Email {
		t.Fatalf("login input = %+v, want workspace/email from request", service.loginInput)
	}
	body := rec.Body.String()
	if strings.Contains(body, user.PasswordHash) || strings.Contains(strings.ToLower(body), "password") {
		t.Fatalf("response exposed password data: %s", body)
	}
	assertSessionBody(t, body, user)
}

func TestHandlerLoginInvalidCredentialsReturnsJSONError(t *testing.T) {
	rec := serveAuth(t, &fakeAuthService{err: ErrInvalidCredentials}, http.MethodPost, "/api/auth/login", map[string]string{
		"workspace_id": uuid.New().String(), "email": "alice@panda.test", "password": "wrong",
	}, "")

	assertError(t, rec, http.StatusUnauthorized, "invalid_credentials")
}

func TestHandlerLoginOverloadedReturnsTooManyRequests(t *testing.T) {
	rec := serveAuth(t, &fakeAuthService{err: ErrLoginOverloaded}, http.MethodPost, "/api/auth/login", map[string]string{
		"workspace_id": uuid.New().String(), "email": "alice@panda.test", "password": "secret",
	}, "")

	assertError(t, rec, http.StatusTooManyRequests, "login_overloaded")
}

func TestHandlerRefreshReturnsSession(t *testing.T) {
	user := testUser()
	service := &fakeAuthService{session: Session{AccessToken: "access", RefreshToken: "next", User: user}}
	rec := serveAuth(t, service, http.MethodPost, "/api/auth/refresh", map[string]string{"refresh_token": "old"}, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if service.refreshToken != "old" {
		t.Fatalf("refresh token = %q, want old", service.refreshToken)
	}
	assertSessionBody(t, rec.Body.String(), user)
}

func TestHandlerLogoutReturnsNoContent(t *testing.T) {
	service := &fakeAuthService{}
	rec := serveAuth(t, service, http.MethodPost, "/api/auth/logout", map[string]string{"refresh_token": "bye"}, "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if service.logoutToken != "bye" {
		t.Fatalf("logout token = %q, want bye", service.logoutToken)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", rec.Body.String())
	}
}

func TestHandlerMeReturnsUserWithoutPasswordHash(t *testing.T) {
	user := testUser()
	tokenMaker := testTokenMaker(t)
	token, err := tokenMaker.IssueAccessToken(platformauth.TokenSubject{
		UserID: user.ID.String(), WorkspaceID: user.WorkspaceID.String(), Email: user.Email,
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	service := &fakeAuthService{user: user}
	rec := serveAuthWithTokenMaker(t, service, tokenMaker, http.MethodGet, "/api/auth/me", nil, "Bearer "+token)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if service.meUserID != user.ID {
		t.Fatalf("me user id = %s, want %s", service.meUserID, user.ID)
	}
	if strings.Contains(rec.Body.String(), user.PasswordHash) || strings.Contains(strings.ToLower(rec.Body.String()), "password") {
		t.Fatalf("response exposed password data: %s", rec.Body.String())
	}
}

func TestHandlerMeMissingOrInvalidBearerReturnsUnauthorized(t *testing.T) {
	for _, bearer := range []string{"", "Basic token", "Bearer garbage"} {
		rec := serveAuth(t, &fakeAuthService{}, http.MethodGet, "/api/auth/me", nil, bearer)
		assertError(t, rec, http.StatusUnauthorized, "unauthorized")
	}
}

func TestHandlerMeMalformedUserIDClaimReturnsUnauthorized(t *testing.T) {
	user := testUser()
	tokenMaker := testTokenMaker(t)
	token, err := tokenMaker.IssueAccessToken(platformauth.TokenSubject{
		UserID: "not-a-uuid", WorkspaceID: user.WorkspaceID.String(), Email: user.Email,
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	rec := serveAuthWithTokenMaker(t, &fakeAuthService{}, tokenMaker, http.MethodGet, "/api/auth/me", nil, "Bearer "+token)

	assertError(t, rec, http.StatusUnauthorized, "unauthorized")
}

func TestHandlerMalformedJSONReturnsBadRequest(t *testing.T) {
	handler := newTestHandler(t, &fakeAuthService{}, testTokenMaker(t))
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader("{"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assertError(t, rec, http.StatusBadRequest, "bad_request")
}

func TestHandlerTrailingJSONReturnsBadRequestWithoutCallingService(t *testing.T) {
	cases := []string{
		`{"refresh_token":"old"} garbage`,
		`{"refresh_token":"old"} {"refresh_token":"next"}`,
	}
	for _, body := range cases {
		service := &fakeAuthService{}
		handler := newTestHandler(t, service, testTokenMaker(t))
		req := httptest.NewRequest(http.MethodPost, "/api/auth/refresh", strings.NewReader(body))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assertError(t, rec, http.StatusBadRequest, "bad_request")
		if service.refreshToken != "" {
			t.Fatalf("Refresh() token = %q, want service not called", service.refreshToken)
		}
	}
}

func TestHandlerMapsServiceErrors(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{ErrInvalidRefreshToken, http.StatusUnauthorized, "invalid_refresh_token"},
		{ErrUnauthorized, http.StatusUnauthorized, "unauthorized"},
		{ErrUserNotFound, http.StatusNotFound, "user_not_found"},
		{errors.New("boom"), http.StatusInternalServerError, "internal_error"},
	}
	for _, tt := range cases {
		rec := serveAuth(t, &fakeAuthService{err: tt.err}, http.MethodPost, "/api/auth/refresh", map[string]string{"refresh_token": "old"}, "")
		assertError(t, rec, tt.status, tt.code)
	}
}
