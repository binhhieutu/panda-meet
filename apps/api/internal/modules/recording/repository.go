package recording

import (
	"context"
	"time"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	platformlivekit "github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	"github.com/google/uuid"
)

// Repository persists and loads recordings with workspace/member visibility.
type Repository interface {
	CreateStarting(ctx context.Context, input CreateRecordingInput) (Recording, error)
	MarkActive(ctx context.Context, input MarkRecordingActiveInput) (Recording, error)
	MarkFailed(ctx context.Context, input MarkRecordingFailedInput) error
	Complete(ctx context.Context, input CompleteRecordingInput) (Recording, error)
	GetVisibleRecording(ctx context.Context, workspaceID, recordingID, userID uuid.UUID) (Recording, error)
	ListVisibleRecordings(ctx context.Context, workspaceID, callSessionID, userID uuid.UUID) ([]Recording, error)
}

// CallLookup exposes active call membership checks needed by recording use cases.
type CallLookup interface {
	GetActiveCallForMember(ctx context.Context, workspaceID, callID, userID uuid.UUID) (callpkg.CallSession, error)
	GetCallForMember(ctx context.Context, workspaceID, callID, userID uuid.UUID) (callpkg.CallSession, error)
}

// EgressClient starts and stops LiveKit room recording jobs.
type EgressClient interface {
	StartRoomCompositeRecording(ctx context.Context, input platformlivekit.EgressStartInput) (platformlivekit.EgressStartResult, error)
	StopRecording(ctx context.Context, egressID string) error
}

// StorageSigner generates playback URLs for stored recording objects.
type StorageSigner interface {
	PlaybackURL(ctx context.Context, objectKey string) (string, error)
}

// CreateRecordingInput carries data for creating a starting recording row.
type CreateRecordingInput struct {
	ID            uuid.UUID
	WorkspaceID   uuid.UUID
	CallSessionID uuid.UUID
	ObjectKey     string
	StartedBy     uuid.UUID
	StartedAt     time.Time
}

// MarkRecordingActiveInput carries data for marking a recording active.
type MarkRecordingActiveInput struct {
	WorkspaceID uuid.UUID
	RecordingID uuid.UUID
	EgressID    string
	ActivatedAt time.Time
}

// MarkRecordingFailedInput carries data for marking a recording failed.
type MarkRecordingFailedInput struct {
	WorkspaceID uuid.UUID
	RecordingID uuid.UUID
	EndedAt     time.Time
}

// CompleteRecordingInput carries data for completing a stopped recording.
type CompleteRecordingInput struct {
	WorkspaceID     uuid.UUID
	RecordingID     uuid.UUID
	EndedAt         time.Time
	DurationSeconds int64
}
