package member

import (
	"context"

	"github.com/google/uuid"
)

// Service coordinates workspace member use cases.
type Service struct {
	repository Repository
}

// NewService creates a member service backed by repository.
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// ListMembers returns members visible to the caller's workspace.
func (s *Service) ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]Member, error) {
	return s.repository.ListMembers(ctx, workspaceID)
}
