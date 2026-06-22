package member

import (
	"context"
	"errors"
	"strings"
	"testing"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

func TestNewRPCHandlerRejectsMissingDependencies(t *testing.T) {
	var typedNil *fakeMemberService
	cases := []struct {
		name       string
		service    memberService
		tokenMaker *platformauth.TokenMaker
	}{
		{name: "nil service", tokenMaker: testTokenMaker(t)},
		{name: "typed nil service", service: typedNil, tokenMaker: testTokenMaker(t)},
		{name: "nil token maker", service: &fakeMemberService{}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := NewRPCHandler(tt.service, tt.tokenMaker); err == nil {
				t.Fatal("NewRPCHandler() error = nil, want error")
			}
		})
	}
}

func TestRPCListMembersRejectsMissingBearerWithoutServiceCall(t *testing.T) {
	service := &fakeMemberService{}
	client := newMemberRPCClient(t, service, testTokenMaker(t))

	_, err := client.ListMembers(context.Background(), connect.NewRequest(&meetv1.ListMembersRequest{}))
	assertRPCCode(t, err, connect.CodeUnauthenticated, "ListMembers()")
	if service.calls != 0 {
		t.Fatalf("service calls = %d, want 0", service.calls)
	}
}

func TestRPCListMembersUsesBearerWorkspaceAndReturnsMembers(t *testing.T) {
	workspaceID := uuid.New()
	memberID := uuid.New()
	tokenMaker := testTokenMaker(t)
	token := issueAccessToken(t, tokenMaker, uuid.New(), workspaceID, "caller@panda.test")
	service := &fakeMemberService{members: []Member{{
		ID:          memberID,
		WorkspaceID: workspaceID,
		Email:       "alice@panda.test",
		DisplayName: "Alice Panda",
		Role:        "owner",
		Active:      true,
		Presence:    PresenceOffline,
	}}}
	client := newMemberRPCClient(t, service, tokenMaker)

	resp, err := client.ListMembers(context.Background(), newListMembersRequest(token))
	if err != nil {
		t.Fatalf("ListMembers() error = %v", err)
	}
	if service.workspaceID != workspaceID {
		t.Fatalf("service workspace id = %s, want %s", service.workspaceID, workspaceID)
	}
	got := resp.Msg.GetMembers()
	if len(got) != 1 {
		t.Fatalf("members count = %d, want 1", len(got))
	}
	assertRPCMember(t, got[0], service.members[0])
}

func TestRPCListMembersRedactsUnexpectedServiceErrors(t *testing.T) {
	workspaceID := uuid.New()
	tokenMaker := testTokenMaker(t)
	token := issueAccessToken(t, tokenMaker, uuid.New(), workspaceID, "caller@panda.test")
	service := &fakeMemberService{err: errors.New("database password leaked")}
	client := newMemberRPCClient(t, service, tokenMaker)

	_, err := client.ListMembers(context.Background(), newListMembersRequest(token))
	assertRPCCode(t, err, connect.CodeInternal, "ListMembers()")
	if strings.Contains(err.Error(), "database password leaked") {
		t.Fatalf("ListMembers() error = %q, want redacted internal error", err.Error())
	}
}

func assertRPCMember(t *testing.T, got *meetv1.Member, want Member) {
	t.Helper()
	if got.GetPresence() != want.Presence {
		t.Fatalf("presence = %q, want %q", got.GetPresence(), want.Presence)
	}
	user := got.GetUser()
	if user == nil || user.GetId() != want.ID.String() || user.GetWorkspaceId() != want.WorkspaceID.String() ||
		user.GetEmail() != want.Email || user.GetDisplayName() != want.DisplayName || user.GetRole() != want.Role ||
		user.GetActive() != want.Active {
		t.Fatalf("rpc member = %+v, want safe member %+v", got, want)
	}
}
