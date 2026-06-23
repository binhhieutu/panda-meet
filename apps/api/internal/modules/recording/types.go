// Package recording contains workspace-scoped recording use cases.
package recording

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	"github.com/google/uuid"
)

const (
	// RecordingStatusStarting identifies a row created before LiveKit egress starts.
	RecordingStatusStarting = "starting"
	// RecordingStatusActive identifies a recording with an active egress job.
	RecordingStatusActive = "active"
	// RecordingStatusCompleted identifies a recording that has been stopped.
	RecordingStatusCompleted = "completed"
	// RecordingStatusFailed identifies a recording whose egress start failed.
	RecordingStatusFailed = "failed"
)

var (
	// ErrInvalidArgument is returned when recording input cannot be accepted.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrRecordingNotFound is returned when a recording is not visible to the caller.
	ErrRecordingNotFound = errors.New("recording not found")
	// ErrForbidden is returned when the caller cannot access a recording resource.
	ErrForbidden = errors.New("forbidden")
	// ErrCallNotFound is returned when the call cannot be found for the caller.
	ErrCallNotFound = errors.New("call not found")
	// ErrCallEnded is returned when a call is no longer active.
	ErrCallEnded = errors.New("call ended")
	// ErrPlaybackNotReady is returned when a recording does not have a playable object.
	ErrPlaybackNotReady = errors.New("recording not ready for playback")
	// ErrRecordingNotActive is returned when a recording cannot be stopped.
	ErrRecordingNotActive = errors.New("recording is not active")
	// ErrRecordingStoreFailed hides unexpected repository failures.
	ErrRecordingStoreFailed = errors.New("recording store failed")
	// ErrRecordingStartFailed hides unexpected egress start failures.
	ErrRecordingStartFailed = errors.New("recording start failed")
	// ErrRecordingStopFailed hides unexpected egress stop failures.
	ErrRecordingStopFailed = errors.New("recording stop failed")
	// ErrPlaybackSignFailed hides unexpected playback signing failures.
	ErrPlaybackSignFailed = errors.New("recording playback signing failed")
	// ErrCallLookupFailed hides unexpected call lookup failures at the recording boundary.
	ErrCallLookupFailed = errors.New("recording call lookup failed")
)

// Recording is the domain projection for an egress-backed call recording.
type Recording struct {
	ID              uuid.UUID
	WorkspaceID     uuid.UUID
	CallSessionID   uuid.UUID
	EgressID        *string
	Status          string
	ObjectKey       *string
	StartedBy       uuid.UUID
	StartedAt       time.Time
	EndedAt         *time.Time
	DurationSeconds *int64
}

func isNilDependency(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

func recordingObjectKey(workspaceID, callID, recordingID uuid.UUID) string {
	return fmt.Sprintf("recordings/%s/%s/%s.mp4", workspaceID, callID, recordingID)
}

func liveKitRoomName(session callpkg.CallSession, workspaceID, callID uuid.UUID) string {
	roomName := strings.TrimSpace(session.LiveKitRoomName)
	if roomName != "" {
		return roomName
	}
	return fmt.Sprintf("panda-%s-%s", workspaceID, callID)
}

func mapCallLookupError(err error) error {
	switch {
	case errors.Is(err, callpkg.ErrInvalidArgument):
		return ErrInvalidArgument
	case errors.Is(err, callpkg.ErrForbidden):
		return ErrForbidden
	case errors.Is(err, callpkg.ErrCallNotFound):
		return ErrCallNotFound
	case errors.Is(err, callpkg.ErrCallEnded):
		return ErrCallEnded
	default:
		return ErrCallLookupFailed
	}
}

func mapRecordingError(err error) error {
	switch {
	case errors.Is(err, ErrRecordingNotFound), errors.Is(err, ErrForbidden), errors.Is(err, ErrInvalidArgument):
		return err
	default:
		return ErrRecordingStoreFailed
	}
}

func hasNilID(ids ...uuid.UUID) bool {
	for _, id := range ids {
		if id == uuid.Nil {
			return true
		}
	}
	return false
}

func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
