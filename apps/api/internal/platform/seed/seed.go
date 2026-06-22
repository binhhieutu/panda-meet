package seed

import (
	"context"
	"fmt"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entuser "github.com/binhhieutu/panda-meet/apps/api/ent/user"
	entworkspace "github.com/binhhieutu/panda-meet/apps/api/ent/workspace"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"

	"github.com/google/uuid"
)

const demoPassword = "PandaMeet123!"

type Store interface {
	UpsertWorkspace(context.Context, WorkspaceSeed) error
	UpsertUser(context.Context, UserSeed) error
}

type Data struct {
	Workspace WorkspaceSeed
	Users     []UserInput
}

type WorkspaceSeed struct {
	ID   uuid.UUID
	Name string
	Slug string
}

type UserInput struct {
	WorkspaceID uuid.UUID
	Email       string
	DisplayName string
	Password    string
	Role        entuser.Role
}

type UserSeed struct {
	WorkspaceID  uuid.UUID
	Email        string
	DisplayName  string
	PasswordHash string
	Role         entuser.Role
}

type EntStore struct {
	client *ent.Client
}

func NewEntStore(client *ent.Client) *EntStore {
	return &EntStore{client: client}
}

func DemoData() Data {
	workspaceID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	return Data{
		Workspace: WorkspaceSeed{
			ID:   workspaceID,
			Name: "Panda Meet Demo",
			Slug: "panda-meet-demo",
		},
		Users: []UserInput{
			{
				WorkspaceID: workspaceID,
				Email:       "alice@panda.test",
				DisplayName: "Alice Panda",
				Password:    demoPassword,
				Role:        entuser.RoleOwner,
			},
			{
				WorkspaceID: workspaceID,
				Email:       "bob@panda.test",
				DisplayName: "Bob Bamboo",
				Password:    demoPassword,
				Role:        entuser.RoleMember,
			},
			{
				WorkspaceID: workspaceID,
				Email:       "charlie@panda.test",
				DisplayName: "Charlie Call",
				Password:    demoPassword,
				Role:        entuser.RoleMember,
			},
		},
	}
}

func Run(ctx context.Context, store Store) error {
	data := DemoData()
	if err := store.UpsertWorkspace(ctx, data.Workspace); err != nil {
		return fmt.Errorf("seed workspace: %w", err)
	}
	for _, user := range data.Users {
		hash, err := auth.HashPassword(user.Password)
		if err != nil {
			return fmt.Errorf("hash password for %s: %w", user.Email, err)
		}
		if err := store.UpsertUser(ctx, UserSeed{
			WorkspaceID:  user.WorkspaceID,
			Email:        user.Email,
			DisplayName:  user.DisplayName,
			PasswordHash: hash,
			Role:         user.Role,
		}); err != nil {
			return fmt.Errorf("seed user %s: %w", user.Email, err)
		}
	}
	return nil
}

func (s *EntStore) UpsertWorkspace(ctx context.Context, seed WorkspaceSeed) error {
	existing, err := s.client.Workspace.Query().
		Where(entworkspace.Slug(seed.Slug)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return s.client.Workspace.Create().
				SetID(seed.ID).
				SetName(seed.Name).
				SetSlug(seed.Slug).
				Exec(ctx)
		}
		return err
	}
	return s.client.Workspace.UpdateOneID(existing.ID).
		SetName(seed.Name).
		SetSlug(seed.Slug).
		Exec(ctx)
}

func (s *EntStore) UpsertUser(ctx context.Context, seed UserSeed) error {
	existing, err := s.client.User.Query().
		Where(entuser.WorkspaceID(seed.WorkspaceID), entuser.Email(seed.Email)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return s.client.User.Create().
				SetWorkspaceID(seed.WorkspaceID).
				SetEmail(seed.Email).
				SetPasswordHash(seed.PasswordHash).
				SetDisplayName(seed.DisplayName).
				SetRole(seed.Role).
				Exec(ctx)
		}
		return err
	}
	return s.client.User.UpdateOneID(existing.ID).
		SetPasswordHash(seed.PasswordHash).
		SetDisplayName(seed.DisplayName).
		SetRole(seed.Role).
		Exec(ctx)
}
