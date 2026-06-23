package chat

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestEntRepositoryCreateMessageInsertsProjection(t *testing.T) {
	repo, mock, cleanup := newChatEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	senderID := uuid.New()
	messageID := uuid.New()

	mock.ExpectExec(`INSERT INTO "messages"`).
		WithArgs("hello", entMessageTestNow, workspaceID, roomID, senderID, messageID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	got, err := repo.CreateMessage(context.Background(), CreateMessageInput{
		ID: messageID, WorkspaceID: workspaceID, RoomID: roomID,
		SenderID: senderID, Body: "hello", CreatedAt: entMessageTestNow,
	})

	if err != nil {
		t.Fatalf("CreateMessage() error = %v", err)
	}
	if got.ID != messageID || got.WorkspaceID != workspaceID || got.RoomID != roomID ||
		got.SenderID != senderID || got.Body != "hello" || !got.CreatedAt.Equal(entMessageTestNow) {
		t.Fatalf("CreateMessage() = %#v, want persisted projection", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryListMessagesScopesByWorkspaceRoomAndMapsProjection(t *testing.T) {
	repo, mock, cleanup := newChatEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	senderID := uuid.New()
	messageID := uuid.New()

	mock.ExpectQuery(`SELECT "messages"\."id", "messages"\."workspace_id", "messages"\."room_id", "messages"\."sender_id", "messages"\."body", "messages"\."created_at" FROM "messages" WHERE .*"workspace_id".* AND .*"room_id".* AND .*"deleted_at" IS NULL ORDER BY .*"created_at".*, .*"id".* LIMIT`).
		WithArgs(workspaceID, roomID).
		WillReturnRows(expectMessageRows().
			AddRow(messageID, workspaceID, roomID, senderID, "hello", entMessageTestNow))

	got, err := repo.ListMessages(context.Background(), ListMessagesQuery{
		WorkspaceID: workspaceID, RoomID: roomID, Limit: 51,
	})

	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	want := Message{ID: messageID, WorkspaceID: workspaceID, RoomID: roomID, SenderID: senderID, Body: "hello", CreatedAt: entMessageTestNow}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("ListMessages() = %#v, want [%#v]", got, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
