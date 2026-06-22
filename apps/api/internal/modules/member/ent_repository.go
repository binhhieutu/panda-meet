package member

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entuser "github.com/binhhieutu/panda-meet/apps/api/ent/user"
	"github.com/google/uuid"
)

// EntRepository loads members from Ent user rows.
type EntRepository struct {
	client *ent.Client
}

// NewEntRepository creates an Ent-backed member repository.
func NewEntRepository(client *ent.Client) *EntRepository {
	return &EntRepository{client: client}
}

// ListMembers returns active users in the workspace as member projections.
func (r *EntRepository) ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]Member, error) {
	users, err := r.client.User.Query().
		Where(entuser.WorkspaceID(workspaceID), entuser.IsActive(true)).
		Select(
			entuser.FieldID,
			entuser.FieldWorkspaceID,
			entuser.FieldEmail,
			entuser.FieldDisplayName,
			entuser.FieldRole,
			entuser.FieldIsActive,
		).
		Order(entuser.ByDisplayName(entsql.OrderAsc()), entuser.ByEmail(entsql.OrderAsc())).
		All(ctx)
	if err != nil {
		return nil, err
	}
	members := make([]Member, 0, len(users))
	for _, user := range users {
		members = append(members, mapEntUser(user))
	}
	return members, nil
}

// mapEntUser converts an Ent user row to a safe member projection.
func mapEntUser(user *ent.User) Member {
	return Member{
		ID:          user.ID,
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        string(user.Role),
		Active:      user.IsActive,
		Presence:    PresenceOffline,
	}
}
