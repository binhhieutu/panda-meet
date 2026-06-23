// Package room contains workspace-scoped room use cases.
package room

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	// RoomTypeDirect identifies a one-to-one room.
	RoomTypeDirect = "direct"
	// RoomTypeGroup identifies a named multi-member room.
	RoomTypeGroup = "group"
)

var (
	// ErrInvalidArgument is returned when room input cannot be accepted.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrRoomNotFound is returned when a room cannot be found.
	ErrRoomNotFound = errors.New("room not found")
	// ErrForbidden is returned when the caller cannot access a room.
	ErrForbidden = errors.New("forbidden")
)

// Room is the domain projection used by room use cases and RPC mapping.
type Room struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	Name        string
	Type        string
	CreatedBy   uuid.UUID
	CreatedAt   time.Time
}

// CreateGroupRoomInput carries validated group-room data to repositories.
type CreateGroupRoomInput struct {
	WorkspaceID   uuid.UUID
	CreatorUserID uuid.UUID
	Name          string
	MemberUserIDs []uuid.UUID
}
