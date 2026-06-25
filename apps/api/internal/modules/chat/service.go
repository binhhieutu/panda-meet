package chat

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/google/uuid"
)

const defaultRoomAccessCacheMaxEntries = 4096

// ServiceConfig contains dependencies for Service.
type ServiceConfig struct {
	Messages           MessageRepository
	Rooms              RoomLookup
	Events             MessagePublisher
	Now                func() time.Time
	NewID              func() uuid.UUID
	RoomAccessCacheTTL time.Duration
	SendMaxConcurrent  int
}

// Service coordinates chat message use cases.
type Service struct {
	messages           MessageRepository
	rooms              RoomLookup
	events             MessagePublisher
	now                func() time.Time
	newID              func() uuid.UUID
	roomAccessCacheTTL time.Duration
	roomAccessMu       sync.Mutex
	roomAccessCache    map[roomAccessCacheKey]time.Time
	sendSlots          chan struct{}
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
	service := &Service{
		messages:           config.Messages,
		rooms:              config.Rooms,
		events:             config.Events,
		now:                now,
		newID:              newID,
		roomAccessCacheTTL: config.RoomAccessCacheTTL,
	}
	if config.SendMaxConcurrent > 0 {
		service.sendSlots = make(chan struct{}, config.SendMaxConcurrent)
	}
	if config.RoomAccessCacheTTL > 0 {
		service.roomAccessCache = make(map[roomAccessCacheKey]time.Time)
	}
	return service, nil
}

// SendMessage validates, authorizes, and persists a chat message.
func (s *Service) SendMessage(ctx context.Context, input SendMessageInput) (Message, error) {
	body := strings.TrimSpace(input.Body)
	if hasNilID(input.WorkspaceID, input.RoomID, input.SenderID) || body == "" {
		return Message{}, ErrInvalidArgument
	}
	release, err := s.acquireSendSlot(ctx)
	if err != nil {
		return Message{}, ErrMessageStoreFailed
	}
	defer release()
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
	if s.roomAccessCacheTTL > 0 {
		key := roomAccessCacheKey{workspaceID: workspaceID, roomID: roomID, userID: userID}
		now := s.now().UTC()
		if s.cachedRoomAccessAllowed(key, now) {
			return nil
		}
		_, err := s.rooms.GetRoomForMember(ctx, workspaceID, roomID, userID)
		mapped := mapRoomLookupError(err)
		if mapped == nil {
			s.cacheRoomAccess(key, now, now.Add(s.roomAccessCacheTTL))
		}
		return mapped
	}
	_, err := s.rooms.GetRoomForMember(ctx, workspaceID, roomID, userID)
	return mapRoomLookupError(err)
}

func (s *Service) acquireSendSlot(ctx context.Context) (func(), error) {
	if s.sendSlots == nil {
		return func() {}, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case s.sendSlots <- struct{}{}:
		return func() { <-s.sendSlots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type roomAccessCacheKey struct {
	workspaceID uuid.UUID
	roomID      uuid.UUID
	userID      uuid.UUID
}

func (s *Service) cachedRoomAccessAllowed(key roomAccessCacheKey, now time.Time) bool {
	s.roomAccessMu.Lock()
	defer s.roomAccessMu.Unlock()
	expiresAt, ok := s.roomAccessCache[key]
	if !ok {
		return false
	}
	if !now.Before(expiresAt) {
		delete(s.roomAccessCache, key)
		return false
	}
	return true
}

func (s *Service) cacheRoomAccess(key roomAccessCacheKey, now, expiresAt time.Time) {
	s.roomAccessMu.Lock()
	defer s.roomAccessMu.Unlock()
	if len(s.roomAccessCache) >= defaultRoomAccessCacheMaxEntries {
		s.pruneExpiredRoomAccessLocked(now)
		if len(s.roomAccessCache) >= defaultRoomAccessCacheMaxEntries {
			return
		}
	}
	s.roomAccessCache[key] = expiresAt
}

func (s *Service) pruneExpiredRoomAccessLocked(now time.Time) {
	for key, expiresAt := range s.roomAccessCache {
		if !now.Before(expiresAt) {
			delete(s.roomAccessCache, key)
		}
	}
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
