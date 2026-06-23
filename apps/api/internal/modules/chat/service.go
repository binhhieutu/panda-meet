package chat

import (
	"context"
	"errors"
	"strings"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/google/uuid"
)

// ServiceConfig contains dependencies for Service.
type ServiceConfig struct {
	Messages MessageRepository
	Rooms    RoomLookup
	Events   MessagePublisher
	Now      func() time.Time
	NewID    func() uuid.UUID
}

// Service coordinates chat message use cases.
type Service struct {
	messages MessageRepository
	rooms    RoomLookup
	events   MessagePublisher
	now      func() time.Time
	newID    func() uuid.UUID
}

// NewService validates dependencies and creates a chat service.
func NewService(config ServiceConfig) (*Service, error) {
	if isNilDependency(config.Messages) {
		return nil, errors.New("chat message repository is required")
	}
	if isNilDependency(config.Rooms) {
		return nil, errors.New("chat room lookup is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	newID := config.NewID
	if newID == nil {
		newID = uuid.New
	}
	return &Service{
		messages: config.Messages,
		rooms:    config.Rooms,
		events:   config.Events,
		now:      now,
		newID:    newID,
	}, nil
}

// SendMessage validates, authorizes, and persists a chat message.
func (s *Service) SendMessage(ctx context.Context, input SendMessageInput) (Message, error) {
	body := strings.TrimSpace(input.Body)
	if hasNilID(input.WorkspaceID, input.RoomID, input.SenderID) || body == "" {
		return Message{}, ErrInvalidArgument
	}
	if err := s.checkRoomAccess(ctx, input.WorkspaceID, input.RoomID, input.SenderID); err != nil {
		return Message{}, err
	}
	messageID := s.newID()
	if messageID == uuid.Nil {
		return Message{}, ErrInvalidArgument
	}
	message, err := s.messages.CreateMessage(ctx, CreateMessageInput{
		ID:          messageID,
		WorkspaceID: input.WorkspaceID,
		RoomID:      input.RoomID,
		SenderID:    input.SenderID,
		Body:        body,
		CreatedAt:   s.now().UTC(),
	})
	if err != nil {
		return Message{}, ErrMessageStoreFailed
	}
	if s.events != nil {
		_ = s.events.PublishMessageCreated(ctx, message)
	}
	return message, nil
}

// ListMessages returns authorized room messages with cursor pagination.
func (s *Service) ListMessages(ctx context.Context, input ListMessagesInput) (MessagePage, error) {
	if hasNilID(input.WorkspaceID, input.RoomID, input.UserID) {
		return MessagePage{}, ErrInvalidArgument
	}
	pageSize, err := normalizePageSize(input.PageSize)
	if err != nil {
		return MessagePage{}, err
	}
	cursor, err := decodePageToken(input.PageToken)
	if err != nil {
		return MessagePage{}, err
	}
	if err := s.checkRoomAccess(ctx, input.WorkspaceID, input.RoomID, input.UserID); err != nil {
		return MessagePage{}, err
	}
	messages, err := s.messages.ListMessages(ctx, ListMessagesQuery{
		WorkspaceID: input.WorkspaceID,
		RoomID:      input.RoomID,
		Limit:       pageSize + 1,
		Cursor:      cursor,
	})
	if err != nil {
		return MessagePage{}, ErrMessageStoreFailed
	}
	return messagePage(messages, pageSize)
}

func (s *Service) checkRoomAccess(ctx context.Context, workspaceID, roomID, userID uuid.UUID) error {
	_, err := s.rooms.GetRoomForMember(ctx, workspaceID, roomID, userID)
	return mapRoomLookupError(err)
}

func messagePage(messages []Message, pageSize int) (MessagePage, error) {
	if len(messages) <= pageSize {
		return MessagePage{Messages: messages}, nil
	}
	page := messages[:pageSize]
	nextToken, err := encodePageToken(page[len(page)-1])
	if err != nil {
		return MessagePage{}, ErrMessageStoreFailed
	}
	return MessagePage{Messages: page, NextPageToken: nextToken}, nil
}

func mapRoomLookupError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, roompkg.ErrInvalidArgument):
		return ErrInvalidArgument
	case errors.Is(err, roompkg.ErrRoomNotFound):
		return ErrRoomNotFound
	case errors.Is(err, roompkg.ErrForbidden):
		return ErrForbidden
	default:
		return ErrRoomLookupFailed
	}
}
