package chat

import (
	"context"
	"errors"
	"testing"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/google/uuid"
)

func TestServiceSendMessageTrimsBodyAndPersistsMessage(t *testing.T) {
	repo := &fakeMessageRepository{}
	rooms := &fakeRoomLookup{}
	service := newChatServiceForTest(t, repo, rooms)

	got, err := service.SendMessage(context.Background(), SendMessageInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "  hello team  ",
	})

	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}
	if got.Body != "hello team" || got.ID != testMessageID || !got.CreatedAt.Equal(testMessageCreatedAt) {
		t.Fatalf("SendMessage() = %#v, want trimmed deterministic message", got)
	}
	if repo.createCalls != 1 || repo.createInput.Body != "hello team" {
		t.Fatalf("CreateMessage() calls = %d input = %#v, want one trimmed create", repo.createCalls, repo.createInput)
	}
	if rooms.calls != 1 || rooms.workspaceID != testWorkspaceID || rooms.roomID != testRoomID || rooms.userID != testUserID {
		t.Fatalf("room lookup = %#v, want caller membership check", rooms)
	}
}

func TestServiceSendMessageRejectsBlankBodyWithoutDependencies(t *testing.T) {
	repo := &fakeMessageRepository{}
	rooms := &fakeRoomLookup{}
	service := newChatServiceForTest(t, repo, rooms)

	_, err := service.SendMessage(context.Background(), SendMessageInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "  ",
	})

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("SendMessage() error = %v, want %v", err, ErrInvalidArgument)
	}
	if rooms.calls != 0 || repo.createCalls != 0 {
		t.Fatalf("dependency calls = room %d create %d, want 0", rooms.calls, repo.createCalls)
	}
}

func TestServiceSendMessageMapsRoomAccessErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{name: "missing room", err: roompkg.ErrRoomNotFound, want: ErrRoomNotFound},
		{name: "forbidden", err: roompkg.ErrForbidden, want: ErrForbidden},
		{name: "unexpected", err: errRoomUnavailable, want: ErrRoomLookupFailed},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeMessageRepository{}
			service := newChatServiceForTest(t, repo, &fakeRoomLookup{err: tt.err})

			_, err := service.SendMessage(context.Background(), SendMessageInput{
				WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
			})

			if !errors.Is(err, tt.want) {
				t.Fatalf("SendMessage() error = %v, want %v", err, tt.want)
			}
			if repo.createCalls != 0 {
				t.Fatalf("CreateMessage() calls = %d, want 0", repo.createCalls)
			}
		})
	}
}

func TestServiceSendMessageCachesSuccessfulRoomAccess(t *testing.T) {
	repo := &fakeMessageRepository{}
	rooms := &fakeRoomLookup{}
	service := newChatServiceForTestWithRoomAccessCache(t, repo, rooms, time.Minute)

	for i := 0; i < 2; i++ {
		if _, err := service.SendMessage(context.Background(), SendMessageInput{
			WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
		}); err != nil {
			t.Fatalf("SendMessage(%d) error = %v", i, err)
		}
	}

	if rooms.calls != 1 {
		t.Fatalf("room lookup calls = %d, want 1 cached lookup", rooms.calls)
	}
	if repo.createCalls != 2 {
		t.Fatalf("CreateMessage() calls = %d, want 2", repo.createCalls)
	}
}

func TestServiceSendMessageDoesNotCacheRoomAccessErrors(t *testing.T) {
	repo := &fakeMessageRepository{}
	rooms := &fakeRoomLookup{err: roompkg.ErrForbidden}
	service := newChatServiceForTestWithRoomAccessCache(t, repo, rooms, time.Minute)

	for i := 0; i < 2; i++ {
		_, err := service.SendMessage(context.Background(), SendMessageInput{
			WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
		})
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("SendMessage(%d) error = %v, want %v", i, err, ErrForbidden)
		}
	}

	if rooms.calls != 2 {
		t.Fatalf("room lookup calls = %d, want errors to bypass cache", rooms.calls)
	}
	if repo.createCalls != 0 {
		t.Fatalf("CreateMessage() calls = %d, want 0", repo.createCalls)
	}
}

func TestServiceSendMessageRefreshesExpiredRoomAccessCache(t *testing.T) {
	repo := &fakeMessageRepository{}
	rooms := &fakeRoomLookup{}
	now := testMessageCreatedAt
	service, err := NewService(ServiceConfig{
		Messages:           repo,
		Rooms:              rooms,
		Now:                func() time.Time { return now },
		NewID:              func() uuid.UUID { return testMessageID },
		RoomAccessCacheTTL: time.Second,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	for i := 0; i < 2; i++ {
		if _, err := service.SendMessage(context.Background(), SendMessageInput{
			WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
		}); err != nil {
			t.Fatalf("SendMessage(%d) error = %v", i, err)
		}
		now = now.Add(2 * time.Second)
	}

	if rooms.calls != 2 {
		t.Fatalf("room lookup calls = %d, want expired cache to refresh", rooms.calls)
	}
}

func TestServiceSendMessageLimitsConcurrentPersistence(t *testing.T) {
	repo := &blockingMessageRepository{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	service, err := NewService(ServiceConfig{
		Messages:          repo,
		Rooms:             &fakeRoomLookup{},
		Now:               func() time.Time { return testMessageCreatedAt },
		NewID:             func() uuid.UUID { return testMessageID },
		SendMaxConcurrent: 1,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	firstDone := make(chan error, 1)
	go func() {
		_, err := service.SendMessage(context.Background(), SendMessageInput{
			WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "first",
		})
		firstDone <- err
	}()
	select {
	case <-repo.started:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for first create to start")
	}

	secondEntered := make(chan struct{})
	go func() {
		_, _ = service.SendMessage(context.Background(), SendMessageInput{
			WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "second",
		})
		close(secondEntered)
	}()
	select {
	case <-secondEntered:
		t.Fatal("second SendMessage completed while first persistence still held the only slot")
	case <-time.After(20 * time.Millisecond):
	}

	close(repo.release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first SendMessage() error = %v", err)
	}
	select {
	case <-secondEntered:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for second SendMessage to complete after release")
	}
}

func TestServiceSendMessageHidesRepositoryErrors(t *testing.T) {
	repo := &fakeMessageRepository{createErr: errMessageUnavailable}
	service := newChatServiceForTest(t, repo, &fakeRoomLookup{})

	_, err := service.SendMessage(context.Background(), SendMessageInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
	})

	if !errors.Is(err, ErrMessageStoreFailed) || errors.Is(err, errMessageUnavailable) {
		t.Fatalf("SendMessage() error = %v, want hidden %v", err, ErrMessageStoreFailed)
	}
}

func TestServiceListMessagesDefaultsAndCapsPageSize(t *testing.T) {
	for _, tt := range []struct {
		name     string
		pageSize int
		want     int
	}{
		{name: "default", pageSize: 0, want: defaultPageSize + 1},
		{name: "cap", pageSize: 500, want: maxPageSize + 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeMessageRepository{}
			service := newChatServiceForTest(t, repo, &fakeRoomLookup{})

			_, err := service.ListMessages(context.Background(), ListMessagesInput{
				WorkspaceID: testWorkspaceID, RoomID: testRoomID, UserID: testUserID, PageSize: tt.pageSize,
			})

			if err != nil {
				t.Fatalf("ListMessages() error = %v", err)
			}
			if repo.listQuery.Limit != tt.want {
				t.Fatalf("ListMessages() repository limit = %d, want %d", repo.listQuery.Limit, tt.want)
			}
		})
	}
}

func TestServiceListMessagesRejectsMalformedPageToken(t *testing.T) {
	repo := &fakeMessageRepository{}
	rooms := &fakeRoomLookup{}
	service := newChatServiceForTest(t, repo, rooms)

	_, err := service.ListMessages(context.Background(), ListMessagesInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, UserID: testUserID, PageToken: "not-a-token",
	})

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("ListMessages() error = %v, want %v", err, ErrInvalidArgument)
	}
	if rooms.calls != 0 || repo.listCalls != 0 {
		t.Fatalf("dependency calls = room %d list %d, want 0", rooms.calls, repo.listCalls)
	}
}

func TestServiceListMessagesReturnsNextPageToken(t *testing.T) {
	first := Message{ID: testMessageID, WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "one", CreatedAt: testMessageCreatedAt}
	second := Message{ID: testSecondMessageID, WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "two", CreatedAt: testMessageCreatedAt.Add(1)}
	repo := &fakeMessageRepository{messages: []Message{first, second}}
	service := newChatServiceForTest(t, repo, &fakeRoomLookup{})

	got, err := service.ListMessages(context.Background(), ListMessagesInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, UserID: testUserID, PageSize: 1,
	})

	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(got.Messages) != 1 || got.Messages[0] != first || got.NextPageToken == "" {
		t.Fatalf("ListMessages() = %#v, want first message and next token", got)
	}
}

func TestServiceRejectsNilIDs(t *testing.T) {
	service := newChatServiceForTest(t, &fakeMessageRepository{}, &fakeRoomLookup{})

	_, err := service.SendMessage(context.Background(), SendMessageInput{
		WorkspaceID: uuid.Nil, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
	})

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("SendMessage() error = %v, want %v", err, ErrInvalidArgument)
	}
}
