package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

type fakeAuthService struct {
	loginInput   LoginInput
	refreshToken string
	logoutToken  string
	meUserID     uuid.UUID
	loginCalls   int
	refreshCalls int
	logoutCalls  int
	meCalls      int
	session      Session
	user         User
	err          error
}

func (s *fakeAuthService) Login(_ context.Context, input LoginInput) (Session, error) {
	s.loginCalls++
	s.loginInput = input
	return s.session, s.err
}

func (s *fakeAuthService) Refresh(_ context.Context, token string) (Session, error) {
	s.refreshCalls++
	s.refreshToken = token
	return s.session, s.err
}

func (s *fakeAuthService) Logout(_ context.Context, token string) error {
	s.logoutCalls++
	s.logoutToken = token
	return s.err
}

func (s *fakeAuthService) Me(_ context.Context, userID uuid.UUID) (User, error) {
	s.meCalls++
	s.meUserID = userID
	return s.user, s.err
}

func serveAuth(t *testing.T, service authService, method string, path string, body any, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAuthWithTokenMaker(t, service, testTokenMaker(t), method, path, body, bearer)
}

func serveAuthWithTokenMaker(t *testing.T, service authService, tokenMaker *platformauth.TokenMaker, method string, path string, body any, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	reader := bytes.NewReader(nil)
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, reader)
	if bearer != "" {
		req.Header.Set("Authorization", bearer)
	}
	rec := httptest.NewRecorder()
	newTestHandler(t, service, tokenMaker).ServeHTTP(rec, req)
	return rec
}

func newTestHandler(t *testing.T, service authService, tokenMaker *platformauth.TokenMaker) *Handler {
	t.Helper()
	handler, err := NewHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}
	return handler
}

func testTokenMaker(t *testing.T) *platformauth.TokenMaker {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	return maker
}

func testUser() User {
	return User{
		ID:           uuid.New(),
		WorkspaceID:  uuid.New(),
		Email:        "alice@panda.test",
		DisplayName:  "Alice Panda",
		PasswordHash: "hash-secret",
		Role:         "owner",
		Active:       true,
	}
}

func assertSessionBody(t *testing.T, body string, user User) {
	t.Helper()
	var got struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		User         struct {
			ID          uuid.UUID `json:"id"`
			WorkspaceID uuid.UUID `json:"workspace_id"`
			Email       string    `json:"email"`
		} `json:"user"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.AccessToken == "" || got.RefreshToken == "" || got.User.ID != user.ID || got.User.WorkspaceID != user.WorkspaceID || got.User.Email != user.Email {
		t.Fatalf("session body = %+v, want token and safe user fields", got)
	}
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, status, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"`+code+`"`) {
		t.Fatalf("body = %s, want code %q", rec.Body.String(), code)
	}
}
