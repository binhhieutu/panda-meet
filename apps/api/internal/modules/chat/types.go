// Package chat contains workspace-scoped chat message use cases.
package chat

import (
	"errors"
	"reflect"
	"time"

	"github.com/google/uuid"
)

const (
	defaultPageSize = 50
	maxPageSize     = 100
)

var (
	// ErrInvalidArgument is returned when chat input cannot be accepted.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrRoomNotFound is returned when the target room cannot be found.
	ErrRoomNotFound = errors.New("room not found")
	// ErrForbidden is returned when the caller cannot access the target room.
	ErrForbidden = errors.New("forbidden")
	// ErrRoomLookupFailed hides unexpected room lookup failures.
	ErrRoomLookupFailed = errors.New("chat room lookup failed")
	// ErrMessageStoreFailed hides unexpected message persistence failures.
	ErrMessageStoreFailed = errors.New("chat message store failed")
)

// Message is the domain projection for a persisted chat message.
type Message struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	RoomID      uuid.UUID
	SenderID    uuid.UUID
	Body        string
	CreatedAt   time.Time
}

// MessagePage contains a page of messages and an optional next cursor.
type MessagePage struct {
	Messages      []Message
	NextPageToken string
}

// SendMessageInput carries caller-scoped message data to the service.
type SendMessageInput struct {
	WorkspaceID uuid.UUID
	RoomID      uuid.UUID
	SenderID    uuid.UUID
	Body        string
}

// ListMessagesInput carries caller-scoped list arguments to the service.
type ListMessagesInput struct {
	WorkspaceID uuid.UUID
	RoomID      uuid.UUID
	UserID      uuid.UUID
	PageSize    int
	PageToken   string
}

func hasNilID(ids ...uuid.UUID) bool {
	for _, id := range ids {
		if id == uuid.Nil {
			return true
		}
	}
	return false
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
