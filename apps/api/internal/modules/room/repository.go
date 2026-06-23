package room

import (
	"context"

	"github.com/google/uuid"
)

// Repository persists and loads workspace-scoped room data.
type Repository interface {
	ListRooms(ctx context.Context, workspaceID, userID uuid.UUID) ([]Room, error)
	GetRoomForMember(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (Room, error)
	EnsureDirectRoom(ctx context.Context, workspaceID, userID, peerID uuid.UUID) (Room, error)
	CreateGroupRoom(ctx context.Context, input CreateGroupRoomInput) (Room, error)
}
