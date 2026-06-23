package call

import (
	"context"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	"github.com/google/uuid"
)

// RoomRepository exposes the room operations required by call use cases.
type RoomRepository interface {
	EnsureDirectRoom(ctx context.Context, workspaceID, userID, peerID uuid.UUID) (roompkg.Room, error)
	GetRoomForMember(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (roompkg.Room, error)
}

// CallRepository persists and loads call sessions and participants.
type CallRepository interface {
	CreateCall(ctx context.Context, input CreateCallInput) (CallSession, error)
	GetActiveCallForMember(ctx context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, error)
	JoinCall(ctx context.Context, input JoinCallInput) (CallSession, error)
	EndCall(ctx context.Context, input EndCallInput) (CallSession, error)
}

// TokenIssuer issues LiveKit join tokens without exposing credentials.
type TokenIssuer interface {
	IssueJoinToken(input livekit.JoinTokenInput) (livekit.JoinToken, error)
}

// CreateCallInput carries call creation data to repositories.
type CreateCallInput struct {
	WorkspaceID uuid.UUID
	RoomID      uuid.UUID
	// LiveKitRoomName may be empty; ID-generating repositories persist the deterministic panda-{workspaceID}-{callID} name.
	LiveKitRoomName string
	Type            string
	StartedBy       uuid.UUID
}

// JoinCallInput carries participant join data to repositories.
type JoinCallInput struct {
	WorkspaceID     uuid.UUID
	CallID          uuid.UUID
	UserID          uuid.UUID
	LiveKitIdentity string
}

// EndCallInput carries call termination data to repositories.
type EndCallInput struct {
	WorkspaceID uuid.UUID
	CallID      uuid.UUID
	UserID      uuid.UUID
	EndedAt     time.Time
}
