package chat

import (
	"context"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/google/uuid"
)

// MessageRepository persists and loads workspace-scoped chat messages.
type MessageRepository interface {
	CreateMessage(ctx context.Context, input CreateMessageInput) (Message, error)
	ListMessages(ctx context.Context, query ListMessagesQuery) ([]Message, error)
}

// RoomLookup exposes membership checks required before chat access.
type RoomLookup interface {
	GetRoomForMember(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (roompkg.Room, error)
}

// CreateMessageInput carries validated message data to repositories.
type CreateMessageInput struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	RoomID      uuid.UUID
	SenderID    uuid.UUID
	Body        string
	CreatedAt   time.Time
}

// ListMessagesQuery carries scoped list data to repositories.
type ListMessagesQuery struct {
	WorkspaceID uuid.UUID
	RoomID      uuid.UUID
	Limit       int
	Cursor      *MessageCursor
}

// MessageCursor points after a stable (created_at, id) message position.
type MessageCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}
