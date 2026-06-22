package member

import (
	"context"

	"github.com/google/uuid"
)

// Repository loads workspace-scoped member projections.
type Repository interface {
	ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]Member, error)
}
