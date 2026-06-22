package member

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestEntRepositoryListMembersMapsActiveWorkspaceUsers(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	aliceID := uuid.New()
	bobID := uuid.New()

	mock.ExpectQuery(`SELECT "users"\."id", "users"\."workspace_id", "users"\."email", "users"\."display_name", "users"\."role", "users"\."is_active" FROM "users" WHERE .*"workspace_id".* AND "users"\."is_active" ORDER BY .*"display_name".*, .*"email"`).
		WithArgs(workspaceID).
		WillReturnRows(expectMemberUserRows().
			AddRow(aliceID, workspaceID, "alice@panda.test", "Alice Panda", "owner", true).
			AddRow(bobID, workspaceID, "bob@panda.test", "Bob Panda", "member", true))

	got, err := repo.ListMembers(context.Background(), workspaceID)
	if err != nil {
		t.Fatalf("ListMembers() error = %v", err)
	}
	want := []Member{
		{ID: aliceID, WorkspaceID: workspaceID, Email: "alice@panda.test", DisplayName: "Alice Panda", Role: "owner", Active: true, Presence: "offline"},
		{ID: bobID, WorkspaceID: workspaceID, Email: "bob@panda.test", DisplayName: "Bob Panda", Role: "member", Active: true, Presence: "offline"},
	}
	if len(got) != len(want) {
		t.Fatalf("ListMembers() count = %d, want %d (%#v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ListMembers()[%d] = %#v, want %#v", i, got[i], want[i])
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
