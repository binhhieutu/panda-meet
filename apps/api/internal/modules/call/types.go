// Package call contains workspace-scoped call session use cases.
package call

import (
	"errors"
	"fmt"
	"reflect"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/google/uuid"
)

const (
	// CallTypeDirect identifies a one-to-one call.
	CallTypeDirect = "direct"
	// CallTypeGroup identifies a group room call.
	CallTypeGroup = "group"
	// CallStatusActive identifies a joinable call.
	CallStatusActive = "active"
	// CallStatusEnded identifies a call that can no longer be joined.
	CallStatusEnded = "ended"
)

var (
	// ErrInvalidArgument is returned when call input cannot be accepted.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrCallNotFound is returned when a call cannot be found for the caller.
	ErrCallNotFound = errors.New("call not found")
	// ErrForbidden is returned when the caller cannot access a call resource.
	ErrForbidden = errors.New("forbidden")
	// ErrCallEnded is returned when a call is no longer active.
	ErrCallEnded = errors.New("call ended")
)

// CallSession is the domain projection for a LiveKit-backed call.
type CallSession struct {
	ID              uuid.UUID
	WorkspaceID     uuid.UUID
	RoomID          uuid.UUID
	LiveKitRoomName string
	Type            string
	Status          string
	StartedBy       uuid.UUID
	StartedAt       time.Time
	EndedAt         *time.Time
}

// LiveKitJoin contains client data required to join a LiveKit room.
type LiveKitJoin struct {
	RoomName            string
	ParticipantIdentity string
	Token               string
	URL                 string
}

func liveKitRoomName(workspaceID, callID uuid.UUID) string {
	return fmt.Sprintf("panda-%s-%s", workspaceID, callID)
}

func participantIdentity(workspaceID, userID uuid.UUID) string {
	return fmt.Sprintf("%s:%s", workspaceID, userID)
}

func mapRoomError(err error) error {
	switch {
	case errors.Is(err, roompkg.ErrInvalidArgument):
		return ErrInvalidArgument
	case errors.Is(err, roompkg.ErrRoomNotFound), errors.Is(err, roompkg.ErrForbidden):
		return ErrForbidden
	default:
		return err
	}
}

func mapCallError(err error) error {
	switch {
	case errors.Is(err, ErrCallNotFound):
		return ErrCallNotFound
	case errors.Is(err, ErrCallEnded):
		return ErrCallEnded
	case errors.Is(err, ErrForbidden):
		return ErrForbidden
	case errors.Is(err, ErrInvalidArgument):
		return ErrInvalidArgument
	default:
		return err
	}
}

func mapJoinLookupError(err error) error {
	if errors.Is(err, ErrCallNotFound) || errors.Is(err, ErrForbidden) {
		return ErrCallNotFound
	}
	return mapCallError(err)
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
