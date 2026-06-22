package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

func TestNewRPCHandlerRejectsMissingDependencies(t *testing.T) {
	var typedNil *fakeAuthService
	cases := []struct {
		name       string
		service    authService
		tokenMaker *platformauth.TokenMaker
	}{
		{name: "nil service", tokenMaker: testTokenMaker(t)},
		{name: "typed nil service", service: typedNil, tokenMaker: testTokenMaker(t)},
		{name: "nil token maker", service: &fakeAuthService{}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := NewRPCHandler(tt.service, tt.tokenMaker); err == nil {
				t.Fatal("NewRPCHandler() error = nil, want error")
			}
		})
	}
}

func TestRPCLoginReturnsSessionWrapperWithoutPasswordHash(t *testing.T) {
	user := testUser()
	service := &fakeAuthService{session: Session{AccessToken: "access", RefreshToken: "refresh", User: user}}
	client := newAuthRPCClient(t, service, testTokenMaker(t))

	resp, err := client.Login(context.Background(), connect.NewRequest(&meetv1.LoginRequest{
		WorkspaceId: user.WorkspaceID.String(), Email: user.Email, Password: "secret",
	}))
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if service.loginInput.WorkspaceID != user.WorkspaceID || service.loginInput.Email != user.Email || service.loginInput.Password != "secret" {
		t.Fatalf("login input = %+v, want workspace/email/password from request", service.loginInput)
	}
	if resp.Msg.Session == nil {
		t.Fatal("session is nil")
	}
	if resp.Msg.Session.AccessToken != "access" || resp.Msg.Session.RefreshToken != "refresh" {
		t.Fatalf("session = %+v, want returned tokens", resp.Msg.Session)
	}
	gotUser := resp.Msg.Session.User
	if gotUser == nil || gotUser.Email != user.Email || gotUser.DisplayName != user.DisplayName || gotUser.Id != user.ID.String() {
		t.Fatalf("user = %+v, want safe auth user", gotUser)
	}
}

func TestRPCLoginRejectsInvalidInput(t *testing.T) {
	user := testUser()
	cases := []struct {
		name, workspaceID, email, password string
	}{
		{name: "invalid workspace", workspaceID: "not-a-uuid", email: user.Email, password: "secret"},
		{name: "blank email", workspaceID: user.WorkspaceID.String(), email: " ", password: "secret"},
		{name: "empty password", workspaceID: user.WorkspaceID.String(), email: user.Email},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeAuthService{}
			client := newAuthRPCClient(t, service, testTokenMaker(t))

			_, err := client.Login(context.Background(), connect.NewRequest(&meetv1.LoginRequest{
				WorkspaceId: tt.workspaceID, Email: tt.email, Password: tt.password,
			}))
			assertRPCCode(t, err, connect.CodeInvalidArgument, "Login()")
			if service.loginCalls != 0 {
				t.Fatalf("login calls = %d, want 0", service.loginCalls)
			}
		})
	}
}

func TestRPCRefreshAndLogoutRejectBlankRefreshToken(t *testing.T) {
	service := &fakeAuthService{}
	client := newAuthRPCClient(t, service, testTokenMaker(t))

	_, err := client.RefreshToken(context.Background(), connect.NewRequest(&meetv1.RefreshTokenRequest{RefreshToken: " "}))
	assertRPCCode(t, err, connect.CodeInvalidArgument, "RefreshToken()")
	if service.refreshCalls != 0 {
		t.Fatalf("refresh calls = %d, want 0", service.refreshCalls)
	}
	_, err = client.Logout(context.Background(), connect.NewRequest(&meetv1.LogoutRequest{}))
	assertRPCCode(t, err, connect.CodeInvalidArgument, "Logout()")
	if service.logoutCalls != 0 {
		t.Fatalf("logout calls = %d, want 0", service.logoutCalls)
	}
}

func TestRPCMeUsesBearerAccessTokenAndReturnsUserWrapper(t *testing.T) {
	user := testUser()
	tokenMaker := testTokenMaker(t)
	token, err := tokenMaker.IssueAccessToken(platformauth.TokenSubject{
		UserID:      user.ID.String(),
		WorkspaceID: user.WorkspaceID.String(),
		Email:       user.Email,
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	service := &fakeAuthService{user: user}
	client := newAuthRPCClient(t, service, tokenMaker)
	req := connect.NewRequest(&meetv1.MeRequest{})
	req.Header().Set("Authorization", "Bearer "+token)

	resp, err := client.Me(context.Background(), req)
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if service.meUserID != user.ID {
		t.Fatalf("me user id = %s, want %s", service.meUserID, user.ID)
	}
	gotUser := resp.Msg.User
	if gotUser == nil || gotUser.Email != user.Email || gotUser.Id != user.ID.String() || gotUser.WorkspaceId != user.WorkspaceID.String() {
		t.Fatalf("user = %+v, want wrapped auth user", gotUser)
	}
}

func TestRPCMeRejectsMissingOrInvalidBearerToken(t *testing.T) {
	cases := []struct {
		name   string
		header string
	}{
		{name: "missing"},
		{name: "wrong scheme", header: "Basic token"},
		{name: "invalid token", header: "Bearer not-a-token"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeAuthService{user: testUser()}
			client := newAuthRPCClient(t, service, testTokenMaker(t))
			req := connect.NewRequest(&meetv1.MeRequest{})
			if tt.header != "" {
				req.Header().Set("Authorization", tt.header)
			}

			_, err := client.Me(context.Background(), req)
			assertRPCCode(t, err, connect.CodeUnauthenticated, "Me()")
			if service.meCalls != 0 {
				t.Fatalf("me calls = %d, want 0", service.meCalls)
			}
		})
	}
}

func TestRPCMeRejectsAccessTokenWithMalformedUserID(t *testing.T) {
	user := testUser()
	tokenMaker := testTokenMaker(t)
	token, err := tokenMaker.IssueAccessToken(platformauth.TokenSubject{
		UserID:      "not-a-uuid",
		WorkspaceID: user.WorkspaceID.String(),
		Email:       user.Email,
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	service := &fakeAuthService{user: user}
	client := newAuthRPCClient(t, service, tokenMaker)
	req := connect.NewRequest(&meetv1.MeRequest{})
	req.Header().Set("Authorization", "Bearer "+token)

	_, err = client.Me(context.Background(), req)
	assertRPCCode(t, err, connect.CodeUnauthenticated, "Me()")
	if service.meCalls != 0 {
		t.Fatalf("me calls = %d, want 0", service.meCalls)
	}
}

func TestRPCMapsAuthErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code connect.Code
	}{
		{name: "invalid credentials", err: ErrInvalidCredentials, code: connect.CodeUnauthenticated},
		{name: "invalid refresh", err: ErrInvalidRefreshToken, code: connect.CodeUnauthenticated},
		{name: "unauthorized", err: ErrUnauthorized, code: connect.CodeUnauthenticated},
		{name: "not found", err: ErrUserNotFound, code: connect.CodeNotFound},
		{name: "internal", err: errors.New("boom-secret"), code: connect.CodeInternal},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := newAuthRPCClient(t, &fakeAuthService{err: tt.err}, testTokenMaker(t))

			_, err := client.RefreshToken(context.Background(), connect.NewRequest(&meetv1.RefreshTokenRequest{RefreshToken: "old"}))
			assertRPCCode(t, err, tt.code, "RefreshToken()")
			if strings.Contains(err.Error(), "boom-secret") {
				t.Fatalf("RefreshToken() error = %q, want internal text redacted", err.Error())
			}
		})
	}
}

func newAuthRPCClient(t *testing.T, service authService, tokenMaker *platformauth.TokenMaker) meetv1connect.AuthServiceClient {
	t.Helper()
	path, handler, err := NewRPCHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewRPCHandler() error = %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return meetv1connect.NewAuthServiceClient(server.Client(), server.URL)
}

func assertRPCCode(t *testing.T, err error, want connect.Code, call string) {
	t.Helper()
	if connect.CodeOf(err) != want {
		t.Fatalf("%s code = %s, want %s (err %v)", call, connect.CodeOf(err), want, err)
	}
}
