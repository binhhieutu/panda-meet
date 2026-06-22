package seed

import (
	"context"
	"testing"

	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

func TestDemoData(t *testing.T) {
	data := DemoData()
	if data.Workspace.Name != "Panda Meet Demo" {
		t.Fatalf("workspace name = %q", data.Workspace.Name)
	}
	if len(data.Users) != 3 {
		t.Fatalf("user count = %d, want 3", len(data.Users))
	}
	for _, user := range data.Users {
		if user.Password != "PandaMeet123!" {
			t.Fatalf("unexpected password for %s", user.Email)
		}
	}
}

func TestRunSeedsWorkspaceAndUsers(t *testing.T) {
	store := &fakeStore{}
	if err := Run(context.Background(), store); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if store.workspace.Slug != "panda-meet-demo" {
		t.Fatalf("workspace slug = %q", store.workspace.Slug)
	}
	if len(store.users) != 3 {
		t.Fatalf("seeded users = %d, want 3", len(store.users))
	}
	for _, user := range store.users {
		if err := auth.VerifyPassword(user.PasswordHash, "PandaMeet123!"); err != nil {
			t.Fatalf("password hash for %s does not verify: %v", user.Email, err)
		}
	}
}

type fakeStore struct {
	workspace WorkspaceSeed
	users     []UserSeed
}

func (f *fakeStore) UpsertWorkspace(ctx context.Context, workspace WorkspaceSeed) error {
	f.workspace = workspace
	return nil
}

func (f *fakeStore) UpsertUser(ctx context.Context, user UserSeed) error {
	f.users = append(f.users, user)
	return nil
}
