package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewHandlerRejectsNilDependencies(t *testing.T) {
	cases := []struct {
		name       string
		service    authService
		tokenMaker bool
	}{
		{name: "service", service: nil, tokenMaker: true},
		{name: "token maker", service: &fakeAuthService{}, tokenMaker: false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var maker = testTokenMaker(t)
			if !tt.tokenMaker {
				maker = nil
			}

			handler, err := NewHandler(tt.service, maker)

			if err == nil {
				t.Fatalf("NewHandler() error = nil, want dependency validation error")
			}
			if handler != nil {
				t.Fatalf("NewHandler() handler = %#v, want nil", handler)
			}
		})
	}
}

func TestHandlerOversizedJSONReturnsBadRequestWithoutCallingService(t *testing.T) {
	service := &fakeAuthService{}
	handler := newTestHandler(t, service, testTokenMaker(t))
	body := `{"refresh_token":"` + strings.Repeat("x", maxAuthJSONBodyBytes) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/refresh", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assertError(t, rec, http.StatusBadRequest, "bad_request")
	if service.refreshToken != "" {
		t.Fatalf("Refresh() token = %q, want service not called", service.refreshToken)
	}
}

func TestHandlerLoginMissingFieldsReturnsBadRequestWithoutCallingService(t *testing.T) {
	user := testUser()
	cases := []struct {
		name string
		body map[string]string
	}{
		{name: "missing workspace_id", body: map[string]string{"email": user.Email, "password": "secret"}},
		{name: "blank workspace_id", body: map[string]string{"workspace_id": "", "email": user.Email, "password": "secret"}},
		{name: "missing email", body: map[string]string{"workspace_id": user.WorkspaceID.String(), "password": "secret"}},
		{name: "blank email", body: map[string]string{"workspace_id": user.WorkspaceID.String(), "email": " \t", "password": "secret"}},
		{name: "missing password", body: map[string]string{"workspace_id": user.WorkspaceID.String(), "email": user.Email}},
		{name: "blank password", body: map[string]string{"workspace_id": user.WorkspaceID.String(), "email": user.Email, "password": ""}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeAuthService{}
			rec := serveAuth(t, service, http.MethodPost, "/api/auth/login", tt.body, "")

			assertError(t, rec, http.StatusBadRequest, "bad_request")
			if service.loginInput.WorkspaceID != uuid.Nil {
				t.Fatalf("Login() input = %+v, want service not called", service.loginInput)
			}
		})
	}
}

func TestHandlerRefreshAndLogoutBlankTokenReturnsBadRequestWithoutCallingService(t *testing.T) {
	for _, path := range []string{"/api/auth/refresh", "/api/auth/logout"} {
		t.Run(path, func(t *testing.T) {
			for _, body := range []map[string]string{
				{},
				{"refresh_token": ""},
				{"refresh_token": " \t\n"},
			} {
				service := &fakeAuthService{}
				rec := serveAuth(t, service, http.MethodPost, path, body, "")

				assertError(t, rec, http.StatusBadRequest, "bad_request")
				if service.refreshToken != "" || service.logoutToken != "" {
					t.Fatalf("service tokens = refresh %q logout %q, want service not called", service.refreshToken, service.logoutToken)
				}
			}
		})
	}
}
