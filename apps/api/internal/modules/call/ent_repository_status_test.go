package call

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestEntRepositoryGetActiveCallForMemberMapsAccessibleEndedCall(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()
	endedAt := entCallTestNow.Add(15)

	expectActiveCallQuery(mock, workspaceID, callID, userID).WillReturnRows(expectCallSessionRows())
	expectAccessibleCallQuery(mock, workspaceID, callID, userID).
		WillReturnRows(expectCallSessionRows().AddRow(callID, workspaceID, roomID, liveKitRoomName(workspaceID, callID), "group", "ended", userID, entCallTestNow, endedAt))

	_, err := repo.GetActiveCallForMember(context.Background(), workspaceID, callID, userID)
	if !errors.Is(err, ErrCallEnded) {
		t.Fatalf("GetActiveCallForMember() error = %v, want %v", err, ErrCallEnded)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryGetCallForMemberAllowsAccessibleEndedCall(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()
	endedAt := entCallTestNow.Add(15)

	expectAccessibleCallQuery(mock, workspaceID, callID, userID).
		WillReturnRows(expectCallSessionRows().AddRow(callID, workspaceID, roomID, liveKitRoomName(workspaceID, callID), "group", "ended", userID, entCallTestNow, endedAt))

	got, err := repo.GetCallForMember(context.Background(), workspaceID, callID, userID)
	if err != nil {
		t.Fatalf("GetCallForMember() error = %v", err)
	}
	if got.ID != callID || got.Status != CallStatusEnded || got.EndedAt == nil || !got.EndedAt.Equal(endedAt) {
		t.Fatalf("GetCallForMember() = %#v, want ended visible call", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryEndCallMapsAccessibleEndedCall(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()
	endedAt := entCallTestNow.Add(15)

	mock.ExpectBegin()
	expectEndActiveCallUpdate(mock, workspaceID, callID, userID, endedAt).
		WillReturnResult(sqlmock.NewResult(0, 0))
	expectAccessibleCallQuery(mock, workspaceID, callID, userID).
		WillReturnRows(expectCallSessionRows().AddRow(callID, workspaceID, roomID, liveKitRoomName(workspaceID, callID), "group", "ended", userID, entCallTestNow, endedAt))
	mock.ExpectRollback()

	_, err := repo.EndCall(context.Background(), EndCallInput{WorkspaceID: workspaceID, CallID: callID, UserID: userID, EndedAt: endedAt})
	if !errors.Is(err, ErrCallEnded) {
		t.Fatalf("EndCall() error = %v, want %v", err, ErrCallEnded)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
