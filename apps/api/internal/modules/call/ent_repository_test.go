package call

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestEntRepositoryCreateCallCreatesSessionAndStarterParticipantInTransaction(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	startedBy := uuid.New()
	callIDArg := &capturedCallUUIDArg{}
	roomNameArg := &capturedCallStringArg{}

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "call_sessions"`).
		WithArgs(roomNameArg, CallTypeGroup, CallStatusActive, sqlmock.AnyArg(), workspaceID, roomID, startedBy, callIDArg).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO "call_participants"`).
		WithArgs(participantIdentity(workspaceID, startedBy), "joined", sqlmock.AnyArg(), callIDArg, startedBy, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	got, err := repo.CreateCall(context.Background(), CreateCallInput{
		WorkspaceID: workspaceID,
		RoomID:      roomID,
		Type:        CallTypeGroup,
		StartedBy:   startedBy,
	})
	if err != nil {
		t.Fatalf("CreateCall() error = %v", err)
	}
	wantRoomName := liveKitRoomName(workspaceID, got.ID)
	if got.ID == uuid.Nil || got.LiveKitRoomName != wantRoomName || got.Status != CallStatusActive {
		t.Fatalf("CreateCall() = %#v, want deterministic active call", got)
	}
	if roomNameArg.value != liveKitRoomName(workspaceID, callIDArg.value) {
		t.Fatalf("persisted livekit_room_name = %q, want deterministic name for captured call id %s", roomNameArg.value, callIDArg.value)
	}
	if got.WorkspaceID != workspaceID || got.RoomID != roomID || got.Type != CallTypeGroup || got.StartedBy != startedBy {
		t.Fatalf("CreateCall() = %#v, want workspace/room/type/starter preserved", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryGetActiveCallForMemberFiltersWorkspaceStatusIDAndMembership(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()

	expectActiveCallQuery(mock, workspaceID, callID, userID).
		WillReturnRows(expectCallSessionRows().
			AddRow(callID, workspaceID, roomID, liveKitRoomName(workspaceID, callID), "direct", "active", userID, entCallTestNow, nil))

	got, err := repo.GetActiveCallForMember(context.Background(), workspaceID, callID, userID)
	if err != nil {
		t.Fatalf("GetActiveCallForMember() error = %v", err)
	}
	want := CallSession{ID: callID, WorkspaceID: workspaceID, RoomID: roomID, LiveKitRoomName: liveKitRoomName(workspaceID, callID), Type: CallTypeDirect, Status: CallStatusActive, StartedBy: userID, StartedAt: entCallTestNow}
	if got != want {
		t.Fatalf("GetActiveCallForMember() = %#v, want %#v", got, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryGetActiveCallForMemberMapsMissingCall(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()

	expectActiveCallQuery(mock, workspaceID, callID, userID).WillReturnRows(expectCallSessionRows())
	expectAccessibleCallQuery(mock, workspaceID, callID, userID).WillReturnRows(expectCallSessionRows())

	_, err := repo.GetActiveCallForMember(context.Background(), workspaceID, callID, userID)
	if !errors.Is(err, ErrCallNotFound) {
		t.Fatalf("GetActiveCallForMember() error = %v, want %v", err, ErrCallNotFound)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryJoinCallRefreshesExistingParticipantAsJoined(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()
	participantID := uuid.New()
	identity := "custom-identity"

	mock.ExpectBegin()
	expectClaimActiveCallUpdate(mock, workspaceID, callID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectActiveCallQuery(mock, workspaceID, callID, userID).
		WillReturnRows(expectCallSessionRows().AddRow(callID, workspaceID, roomID, liveKitRoomName(workspaceID, callID), "group", "active", userID, entCallTestNow, nil))
	mock.ExpectQuery(`SELECT (.+) FROM "call_participants" WHERE .*"call_session_id".* AND .*"user_id".*`).
		WithArgs(callID, userID).
		WillReturnRows(expectCallParticipantRows().AddRow(participantID, callID, userID, "old", "left", entCallTestNow, entCallTestNow))
	mock.ExpectExec(`UPDATE "call_participants" SET .*"left_at".*NULL.*, .*"livekit_identity".*, .*"status".* WHERE .*"id"`).
		WithArgs(identity, "joined", participantID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	got, err := repo.JoinCall(context.Background(), JoinCallInput{WorkspaceID: workspaceID, CallID: callID, UserID: userID, LiveKitIdentity: identity})
	if err != nil {
		t.Fatalf("JoinCall() error = %v", err)
	}
	if got.ID != callID || got.Status != CallStatusActive || got.LiveKitRoomName != liveKitRoomName(workspaceID, callID) {
		t.Fatalf("JoinCall() = %#v, want active call projection", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryEndCallMarksSessionEndedAndCallerLeft(t *testing.T) {
	repo, mock, cleanup := newCallEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callID := uuid.New()
	userID := uuid.New()
	endedAt := entCallTestNow.Add(15)

	mock.ExpectBegin()
	expectEndActiveCallUpdate(mock, workspaceID, callID, userID, endedAt).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectAccessibleCallQuery(mock, workspaceID, callID, userID).
		WillReturnRows(expectCallSessionRows().AddRow(callID, workspaceID, roomID, liveKitRoomName(workspaceID, callID), "group", "ended", userID, entCallTestNow, endedAt))
	mock.ExpectExec(`UPDATE "call_participants" SET .*"status".*, .*"left_at".* WHERE .*"call_session_id".* AND .*"user_id"`).
		WithArgs("left", endedAt, callID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	got, err := repo.EndCall(context.Background(), EndCallInput{WorkspaceID: workspaceID, CallID: callID, UserID: userID, EndedAt: endedAt})
	if err != nil {
		t.Fatalf("EndCall() error = %v", err)
	}
	if got.Status != CallStatusEnded || got.EndedAt == nil || !got.EndedAt.Equal(endedAt) {
		t.Fatalf("EndCall() = %#v, want ended call with ended_at", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
