package chat

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHubPublishMessageCreatedDeliversOnlySubscribedRooms(t *testing.T) {
	hub := newHub(2)
	matching := hub.Subscribe([]uuid.UUID{testRoomID})
	t.Cleanup(matching.Close)
	other := hub.Subscribe([]uuid.UUID{uuid.New()})
	t.Cleanup(other.Close)
	message := testChatMessage(testRoomID)

	if err := hub.PublishMessageCreated(context.Background(), message); err != nil {
		t.Fatalf("PublishMessageCreated() error = %v", err)
	}

	assertMessageCreatedEvent(t, readHubEvent(t, matching.Events()), message)
	assertNoHubEvent(t, other.Events())
}

func TestHubPublishMessageCreatedDoesNotBlockSlowSubscriber(t *testing.T) {
	hub := newHub(1)
	subscription := hub.Subscribe([]uuid.UUID{testRoomID})
	t.Cleanup(subscription.Close)

	if err := hub.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
		t.Fatalf("PublishMessageCreated() first error = %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = hub.PublishMessageCreated(context.Background(), testChatMessage(testRoomID))
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("PublishMessageCreated() blocked behind a full subscriber channel")
	}
}

func readHubEvent(t *testing.T, events <-chan MessageCreatedEvent) MessageCreatedEvent {
	t.Helper()
	select {
	case event := <-events:
		return event
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for hub event")
		return MessageCreatedEvent{}
	}
}

func assertNoHubEvent(t *testing.T, events <-chan MessageCreatedEvent) {
	t.Helper()
	select {
	case event := <-events:
		t.Fatalf("unexpected hub event = %#v", event)
	case <-time.After(20 * time.Millisecond):
	}
}

func assertMessageCreatedEvent(t *testing.T, got MessageCreatedEvent, want Message) {
	t.Helper()
	if got.Type != "chat.message.created" || got.WorkspaceID != want.WorkspaceID.String() ||
		got.RoomID != want.RoomID.String() {
		t.Fatalf("event metadata = %#v, want message-created room scope", got)
	}
	if got.Message.ID != want.ID.String() || got.Message.SenderID != want.SenderID.String() ||
		got.Message.Body != want.Body || got.Message.CreatedAt != want.CreatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("event message = %#v, want %#v", got.Message, want)
	}
}

func testChatMessage(roomID uuid.UUID) Message {
	return Message{
		ID: testMessageID, WorkspaceID: testWorkspaceID, RoomID: roomID,
		SenderID: testUserID, Body: "hello realtime", CreatedAt: testMessageCreatedAt,
	}
}
