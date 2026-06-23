package chat

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

const defaultHubBuffer = 16

// MessagePublisher publishes chat message lifecycle events.
type MessagePublisher interface {
	PublishMessageCreated(ctx context.Context, message Message) error
}

// MessageCreatedEvent is the JSON payload sent to realtime subscribers.
type MessageCreatedEvent struct {
	Type        string              `json:"type"`
	WorkspaceID string              `json:"workspaceId"`
	RoomID      string              `json:"roomId"`
	Message     MessageEventPayload `json:"message"`
}

// MessageEventPayload is the stable camelCase chat message event body.
type MessageEventPayload struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspaceId"`
	RoomID      string `json:"roomId"`
	SenderID    string `json:"senderId"`
	Body        string `json:"body"`
	CreatedAt   string `json:"createdAt"`
}

// Hub fans chat events out to in-process room subscribers.
type Hub struct {
	mu          sync.RWMutex
	buffer      int
	subscribers map[uuid.UUID]map[*Subscription]struct{}
}

// Subscription owns one client's buffered realtime event stream.
type Subscription struct {
	hub       *Hub
	events    chan MessageCreatedEvent
	roomIDs   []uuid.UUID
	closeOnce sync.Once
}

// NewHub creates a realtime hub with a default per-subscriber event buffer.
func NewHub() *Hub {
	return newHub(defaultHubBuffer)
}

func newHub(buffer int) *Hub {
	if buffer < 1 {
		buffer = 1
	}
	return &Hub{
		buffer:      buffer,
		subscribers: make(map[uuid.UUID]map[*Subscription]struct{}),
	}
}

// Subscribe registers a client for the given room IDs until Close is called.
func (h *Hub) Subscribe(roomIDs []uuid.UUID) *Subscription {
	subscription := &Subscription{
		hub:     h,
		events:  make(chan MessageCreatedEvent, h.buffer),
		roomIDs: uniqueRoomIDs(roomIDs),
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, roomID := range subscription.roomIDs {
		if h.subscribers[roomID] == nil {
			h.subscribers[roomID] = make(map[*Subscription]struct{})
		}
		h.subscribers[roomID][subscription] = struct{}{}
	}
	return subscription
}

// PublishMessageCreated fans a persisted chat message to current room subscribers.
func (h *Hub) PublishMessageCreated(_ context.Context, message Message) error {
	event := newMessageCreatedEvent(message)
	h.mu.RLock()
	defer h.mu.RUnlock()
	for subscription := range h.subscribers[message.RoomID] {
		select {
		case subscription.events <- event:
		default:
		}
	}
	return nil
}

// Events returns the subscription's readable event channel.
func (s *Subscription) Events() <-chan MessageCreatedEvent {
	return s.events
}

// Close unregisters the subscription and closes its event channel.
func (s *Subscription) Close() {
	s.closeOnce.Do(func() {
		s.hub.mu.Lock()
		defer s.hub.mu.Unlock()
		for _, roomID := range s.roomIDs {
			delete(s.hub.subscribers[roomID], s)
			if len(s.hub.subscribers[roomID]) == 0 {
				delete(s.hub.subscribers, roomID)
			}
		}
		close(s.events)
	})
}

func newMessageCreatedEvent(message Message) MessageCreatedEvent {
	return MessageCreatedEvent{
		Type:        "chat.message.created",
		WorkspaceID: message.WorkspaceID.String(),
		RoomID:      message.RoomID.String(),
		Message: MessageEventPayload{
			ID:          message.ID.String(),
			WorkspaceID: message.WorkspaceID.String(),
			RoomID:      message.RoomID.String(),
			SenderID:    message.SenderID.String(),
			Body:        message.Body,
			CreatedAt:   message.CreatedAt.UTC().Format(time.RFC3339Nano),
		},
	}
}

func uniqueRoomIDs(roomIDs []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(roomIDs))
	unique := make([]uuid.UUID, 0, len(roomIDs))
	for _, roomID := range roomIDs {
		if roomID == uuid.Nil {
			continue
		}
		if _, ok := seen[roomID]; ok {
			continue
		}
		seen[roomID] = struct{}{}
		unique = append(unique, roomID)
	}
	return unique
}
