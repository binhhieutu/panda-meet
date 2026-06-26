package chat

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/google/uuid"
)

var (
	testWorkspaceID       = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testRoomID            = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testUserID            = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	testMessageID         = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	testSecondMessageID   = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	testMessageCreatedAt  = time.Date(2026, 6, 23, 10, 0, 0, 0, time.UTC)
	errRoomUnavailable    = errors.New("room database secret")
	errMessageUnavailable = errors.New("message database secret")
)

type fakeMessageRepository struct {
	createInput CreateMessageInput
	listQuery   ListMessagesQuery
	messages    []Message
	createErr   error
	listErr     error
	createCalls int
	listCalls   int
}

func (r *fakeMessageRepository) CreateMessage(_ context.Context, input CreateMessageInput) (Message, error) {
	r.createCalls++
	r.createInput = input
	if r.createErr != nil {
		return Message{}, r.createErr
	}
	return Message{
		ID: input.ID, WorkspaceID: input.WorkspaceID, RoomID: input.RoomID,
		SenderID: input.SenderID, Body: input.Body, CreatedAt: input.CreatedAt,
	}, nil
}

func (r *fakeMessageRepository) ListMessages(_ context.Context, query ListMessagesQuery) ([]Message, error) {
	r.listCalls++
	r.listQuery = query
	if r.listErr != nil {
		return nil, r.listErr
	}
	return r.messages, nil
}

type blockingMessageRepository struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (r *blockingMessageRepository) CreateMessage(_ context.Context, input CreateMessageInput) (Message, error) {
	r.once.Do(func() { close(r.started) })
	<-r.release
	return Message{
		ID: input.ID, WorkspaceID: input.WorkspaceID, RoomID: input.RoomID,
		SenderID: input.SenderID, Body: input.Body, CreatedAt: input.CreatedAt,
	}, nil
}

func (r *blockingMessageRepository) ListMessages(context.Context, ListMessagesQuery) ([]Message, error) {
	return nil, nil
}

type fakeRoomLookup struct {
	workspaceID uuid.UUID
	roomID      uuid.UUID
	userID      uuid.UUID
	err         error
	calls       int
}

func (r *fakeRoomLookup) GetRoomForMember(_ context.Context, workspaceID, roomID, userID uuid.UUID) (roompkg.Room, error) {
	r.calls++
	r.workspaceID = workspaceID
	r.roomID = roomID
	r.userID = userID
	if r.err != nil {
		return roompkg.Room{}, r.err
	}
	return roompkg.Room{ID: roomID, WorkspaceID: workspaceID, Type: roompkg.RoomTypeGroup}, nil
}

type fakeMessagePublisher struct {
	message   Message
	err       error
	onPublish func()
	calls     int
}

func (p *fakeMessagePublisher) PublishMessageCreated(_ context.Context, message Message) error {
	p.calls++
	p.message = message
	if p.onPublish != nil {
		p.onPublish()
	}
	return p.err
}

func newChatServiceForTest(t *testing.T, messages MessageRepository, rooms RoomLookup) *Service {
	t.Helper()
	return newChatServiceForTestWithEvents(t, messages, rooms, nil)
}

func newChatServiceForTestWithEvents(
	t *testing.T,
	messages MessageRepository,
	rooms RoomLookup,
	events MessagePublisher,
) *Service {
	t.Helper()
	service, err := NewService(ServiceConfig{
		Messages: messages,
		Rooms:    rooms,
		Now:      func() time.Time { return testMessageCreatedAt },
		NewID:    func() uuid.UUID { return testMessageID },
		Events:   events,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	return service
}

func newChatServiceForTestWithRoomAccessCache(
	t *testing.T,
	messages MessageRepository,
	rooms RoomLookup,
	ttl time.Duration,
) *Service {
	t.Helper()
	service, err := NewService(ServiceConfig{
		Messages:           messages,
		Rooms:              rooms,
		Now:                func() time.Time { return testMessageCreatedAt },
		NewID:              func() uuid.UUID { return testMessageID },
		RoomAccessCacheTTL: ttl,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	return service
}
