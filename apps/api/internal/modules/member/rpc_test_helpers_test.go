package member

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

type fakeMemberService struct {
	workspaceID uuid.UUID
	members     []Member
	err         error
	calls       int
}

func (s *fakeMemberService) ListMembers(_ context.Context, workspaceID uuid.UUID) ([]Member, error) {
	s.calls++
	s.workspaceID = workspaceID
	if s.err != nil {
		return nil, s.err
	}
	return s.members, nil
}

func newMemberRPCClient(t *testing.T, service memberService, tokenMaker *platformauth.TokenMaker) meetv1connect.MemberServiceClient {
	t.Helper()
	path, handler, err := NewRPCHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewRPCHandler() error = %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return meetv1connect.NewMemberServiceClient(server.Client(), server.URL)
}

func testTokenMaker(t *testing.T) *platformauth.TokenMaker {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	return maker
}

func issueAccessToken(t *testing.T, maker *platformauth.TokenMaker, userID uuid.UUID, workspaceID uuid.UUID, email string) string {
	t.Helper()
	token, err := maker.IssueAccessToken(platformauth.TokenSubject{
		UserID:      userID.String(),
		WorkspaceID: workspaceID.String(),
		Email:       email,
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	return token
}

func newListMembersRequest(token string) *connect.Request[meetv1.ListMembersRequest] {
	req := connect.NewRequest(&meetv1.ListMembersRequest{})
	if token != "" {
		req.Header().Set("Authorization", "Bearer "+token)
	}
	return req
}

func assertRPCCode(t *testing.T, err error, want connect.Code, call string) {
	t.Helper()
	if connect.CodeOf(err) != want {
		t.Fatalf("%s code = %s, want %s (err %v)", call, connect.CodeOf(err), want, err)
	}
}
