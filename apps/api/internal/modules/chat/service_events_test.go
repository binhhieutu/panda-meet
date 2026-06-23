package chat

import (
	"context"
	"errors"
	"testing"
)

func TestServiceSendMessagePublishesMessageCreatedAfterPersistence(t *testing.T) {
	repo := &fakeMessageRepository{}
	publisher := &fakeMessagePublisher{onPublish: func() {
		if repo.createCalls != 1 {
			t.Fatalf("PublishMessageCreated() ran before persistence")
		}
	}}
	service := newChatServiceForTestWithEvents(t, repo, &fakeRoomLookup{}, publisher)

	got, err := service.SendMessage(context.Background(), SendMessageInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
	})

	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}
	if publisher.calls != 1 || publisher.message != got {
		t.Fatalf("PublishMessageCreated() calls = %d message = %#v, want persisted message", publisher.calls, publisher.message)
	}
}

func TestServiceSendMessageDoesNotPublishWhenPersistenceFails(t *testing.T) {
	publisher := &fakeMessagePublisher{}
	service := newChatServiceForTestWithEvents(
		t,
		&fakeMessageRepository{createErr: errMessageUnavailable},
		&fakeRoomLookup{},
		publisher,
	)

	_, err := service.SendMessage(context.Background(), SendMessageInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
	})

	if !errors.Is(err, ErrMessageStoreFailed) {
		t.Fatalf("SendMessage() error = %v, want %v", err, ErrMessageStoreFailed)
	}
	if publisher.calls != 0 {
		t.Fatalf("PublishMessageCreated() calls = %d, want 0", publisher.calls)
	}
}

func TestServiceSendMessageIgnoresPublisherErrors(t *testing.T) {
	publisher := &fakeMessagePublisher{err: errors.New("slow websocket subscriber")}
	service := newChatServiceForTestWithEvents(t, &fakeMessageRepository{}, &fakeRoomLookup{}, publisher)

	_, err := service.SendMessage(context.Background(), SendMessageInput{
		WorkspaceID: testWorkspaceID, RoomID: testRoomID, SenderID: testUserID, Body: "hello",
	})

	if err != nil {
		t.Fatalf("SendMessage() error = %v, want nil publisher error ignored", err)
	}
	if publisher.calls != 1 {
		t.Fatalf("PublishMessageCreated() calls = %d, want 1", publisher.calls)
	}
}
