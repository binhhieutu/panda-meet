package call

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestEntRepositoryJoinCallCreatesMissingParticipantAsJoined(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()
	identity := participantIdentity(workspaceID, userID)

	mock.ExpectBegin()
	expectClaimActiveCallUpdate(mock, workspaceID, callID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectActiveCallQuery(mock, workspaceID, callID, userID).
		WillReturnRows(expectCallSessionRows().AddRow(callID, workspaceID, roomID, liveKitRoomName(workspaceID, callID), "group", "active", userID, entCallTestNow, nil))
	mock.ExpectQuery(`SELECT (.+) FROM "call_participants" WHERE .*"call_session_id".* AND .*"user_id".*`).
		WithArgs(callID, userID).
		WillReturnRows(expectCallParticipantRows())
	mock.ExpectExec(`INSERT INTO "call_participants"`).
		WithArgs(identity, "joined", sqlmock.AnyArg(), callID, userID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	got, err := repo.JoinCall(context.Background(), JoinCallInput{WorkspaceID: workspaceID, CallID: callID, UserID: userID})
	if err != nil {
		t.Fatalf("JoinCall() error = %v", err)
	}
	if got.ID != callID || got.Status != CallStatusActive {
		t.Fatalf("JoinCall() = %#v, want active call projection", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
