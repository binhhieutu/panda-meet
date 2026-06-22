package member

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestServiceListMembersReturnsMembersForWorkspace(t *testing.T) {
	workspaceID := uuid.New()
	members := []Member{
		{
			ID:          uuid.New(),
			WorkspaceID: workspaceID,
			Email:       "alice@panda.test",
			DisplayName: "Alice Panda",
			Role:        "owner",
			Active:      true,
			Presence:    "offline",
		},
	}
	repo := &fakeMemberRepository{members: members}
	service := NewService(repo)

	got, err := service.ListMembers(context.Background(), workspaceID)
	if err != nil {
		t.Fatalf("ListMembers() error = %v", err)
	}
	if repo.workspaceID != workspaceID {
		t.Fatalf("repo workspace id = %s, want %s", repo.workspaceID, workspaceID)
	}
	if len(got) != len(members) || got[0] != members[0] {
		t.Fatalf("ListMembers() = %#v, want %#v", got, members)
	}
}

func TestServiceListMembersReturnsRepositoryErrors(t *testing.T) {
	workspaceID := uuid.New()
	wantErr := errors.New("repository unavailable")
	service := NewService(&fakeMemberRepository{err: wantErr})

	_, err := service.ListMembers(context.Background(), workspaceID)
	if !errors.Is(err, wantErr) {
		t.Fatalf("ListMembers() error = %v, want %v", err, wantErr)
	}
}

type fakeMemberRepository struct {
	workspaceID uuid.UUID
	members     []Member
	err         error
}

func (r *fakeMemberRepository) ListMembers(_ context.Context, workspaceID uuid.UUID) ([]Member, error) {
	r.workspaceID = workspaceID
	if r.err != nil {
		return nil, r.err
	}
	return r.members, nil
}
