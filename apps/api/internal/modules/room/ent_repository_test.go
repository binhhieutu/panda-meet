package room

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestEntRepositoryListRoomsFiltersWorkspaceAndMembership(t *testing.T) {
	repo, mock, cleanup := newRoomEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	callerID := uuid.New()
	roomID := uuid.New()

	mock.ExpectQuery(`SELECT "rooms"\."id", "rooms"\."workspace_id", "rooms"\."name", "rooms"\."type", "rooms"\."created_by", "rooms"\."created_at" FROM "rooms" WHERE .*"workspace_id".* AND EXISTS .*"room_members".*"user_id".* ORDER BY .*"created_at".*DESC.*, .*"id"`).
		WithArgs(workspaceID, callerID).
		WillReturnRows(expectRoomRows().
			AddRow(roomID, workspaceID, "Daily", "group", callerID, entRoomTestNow))

	got, err := repo.ListRooms(context.Background(), workspaceID, callerID)
	if err != nil {
		t.Fatalf("ListRooms() error = %v", err)
	}
	want := Room{ID: roomID, WorkspaceID: workspaceID, Name: "Daily", Type: RoomTypeGroup, CreatedBy: callerID, CreatedAt: entRoomTestNow}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("ListRooms() = %#v, want [%#v]", got, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryGetRoomForMemberMapsMissingRoom(t *testing.T) {
	repo, mock, cleanup := newRoomEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	roomID := uuid.New()
	callerID := uuid.New()

	mock.ExpectQuery(`SELECT (.+) FROM "rooms" WHERE .*"workspace_id".* AND EXISTS .*"room_members".*"user_id".* AND "rooms"\."id"`).
		WithArgs(workspaceID, callerID, roomID).
		WillReturnRows(expectRoomRows())

	if _, err := repo.GetRoomForMember(context.Background(), workspaceID, roomID, callerID); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("GetRoomForMember() error = %v, want %v", err, ErrRoomNotFound)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryCreateGroupRoomCreatesRoomAndMembersInTransaction(t *testing.T) {
	repo, mock, cleanup := newRoomEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	creatorID := uuid.New()
	peerID := uuid.New()
	roomIDArg := &capturedUUIDArg{}
	input := CreateGroupRoomInput{
		WorkspaceID:   workspaceID,
		CreatorUserID: creatorID,
		Name:          "Launch",
		MemberUserIDs: []uuid.UUID{creatorID, peerID},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT COUNT\("users"\."id"\) FROM "users" WHERE .*"workspace_id".* AND "users"\."id" IN`).
		WithArgs(workspaceID, creatorID, peerID).
		WillReturnRows(expectCountRows(2))
	mock.ExpectExec(`INSERT INTO "rooms"`).
		WithArgs(input.Name, "group", sqlmock.AnyArg(), workspaceID, creatorID, roomIDArg).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO "room_members"`).
		WithArgs("owner", sqlmock.AnyArg(), roomIDArg, creatorID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO "room_members"`).
		WithArgs("member", sqlmock.AnyArg(), roomIDArg, peerID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	got, err := repo.CreateGroupRoom(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateGroupRoom() error = %v", err)
	}
	if got.ID == uuid.Nil || got.WorkspaceID != workspaceID || got.Name != input.Name || got.Type != RoomTypeGroup ||
		got.CreatedBy != creatorID || got.CreatedAt.IsZero() {
		t.Fatalf("CreateGroupRoom() = %#v, want created group room projection", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryCreateGroupRoomRejectsCrossWorkspaceMember(t *testing.T) {
	repo, mock, cleanup := newRoomEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	creatorID := uuid.New()
	peerID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT COUNT\("users"\."id"\) FROM "users" WHERE .*"workspace_id".* AND "users"\."id" IN`).
		WithArgs(workspaceID, creatorID, peerID).
		WillReturnRows(expectCountRows(1))
	mock.ExpectRollback()

	_, err := repo.CreateGroupRoom(context.Background(), CreateGroupRoomInput{
		WorkspaceID:   workspaceID,
		CreatorUserID: creatorID,
		Name:          "Launch",
		MemberUserIDs: []uuid.UUID{creatorID, peerID},
	})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("CreateGroupRoom() error = %v, want %v", err, ErrForbidden)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryEnsureDirectRoomRejectsCrossWorkspacePeer(t *testing.T) {
	repo, mock, cleanup := newRoomEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	callerID := uuid.New()
	peerID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT COUNT\("users"\."id"\) FROM "users" WHERE .*"workspace_id".* AND "users"\."id" IN`).
		WithArgs(workspaceID, callerID, peerID).
		WillReturnRows(expectCountRows(1))
	mock.ExpectRollback()

	_, err := repo.EnsureDirectRoom(context.Background(), workspaceID, callerID, peerID)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("EnsureDirectRoom() error = %v, want %v", err, ErrForbidden)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
