package call

import (
	"database/sql/driver"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
	"github.com/google/uuid"
)

var entCallTestNow = time.Date(2026, 6, 23, 10, 0, 0, 0, time.UTC)

func newCallEntRepositoryTest(t *testing.T) (*EntRepository, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	cleanup := func() {
		client.Close()
		db.Close()
	}
	return NewEntRepository(client), mock, cleanup
}

func expectCallSessionRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id",
		"workspace_id",
		"room_id",
		"livekit_room_name",
		"type",
		"status",
		"started_by",
		"started_at",
		"ended_at",
	})
}

func expectCallParticipantRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id",
		"call_session_id",
		"user_id",
		"livekit_identity",
		"status",
		"joined_at",
		"left_at",
	})
}

func expectActiveCallQuery(mock sqlmock.Sqlmock, workspaceID, callID, userID uuid.UUID) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(`SELECT (.+) FROM "call_sessions" WHERE .*"workspace_id".* AND .*"status".* AND .*"id".* AND EXISTS .*"rooms".*"workspace_id".*EXISTS .*"room_members".*"user_id".*`).
		WithArgs(workspaceID, CallStatusActive, callID, workspaceID, userID)
}

func expectAccessibleCallQuery(mock sqlmock.Sqlmock, workspaceID, callID, userID uuid.UUID) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(`SELECT (.+) FROM "call_sessions" WHERE .*"workspace_id".* AND .*"id".* AND EXISTS .*"rooms".*"workspace_id".*EXISTS .*"room_members".*"user_id".*`).
		WithArgs(workspaceID, callID, workspaceID, userID)
}

func expectClaimActiveCallUpdate(mock sqlmock.Sqlmock, workspaceID, callID, userID uuid.UUID) *sqlmock.ExpectedExec {
	return mock.ExpectExec(`UPDATE "call_sessions" SET "status" = .* WHERE .*"workspace_id".* AND .*"status".* AND .*"id".* AND EXISTS .*"rooms".*"workspace_id".*EXISTS .*"room_members".*"user_id".*`).
		WithArgs(CallStatusActive, workspaceID, CallStatusActive, callID, workspaceID, userID)
}

func expectEndActiveCallUpdate(mock sqlmock.Sqlmock, workspaceID, callID, userID uuid.UUID, endedAt time.Time) *sqlmock.ExpectedExec {
	return mock.ExpectExec(`UPDATE "call_sessions" SET .*"status".*, .*"ended_at".* WHERE .*"workspace_id".* AND .*"status".* AND .*"id".* AND EXISTS .*"rooms".*"workspace_id".*EXISTS .*"room_members".*"user_id".*`).
		WithArgs(CallStatusEnded, endedAt, workspaceID, CallStatusActive, callID, workspaceID, userID)
}

type capturedCallUUIDArg struct {
	value uuid.UUID
}

type capturedCallStringArg struct {
	value string
}

func (a *capturedCallStringArg) Match(v driver.Value) bool {
	value, ok := v.(string)
	if !ok || value == "" {
		return false
	}
	a.value = value
	return true
}

func (a *capturedCallUUIDArg) Match(v driver.Value) bool {
	id, ok := callDriverUUID(v)
	if !ok || id == uuid.Nil {
		return false
	}
	if a.value == uuid.Nil {
		a.value = id
		return true
	}
	return a.value == id
}

func callDriverUUID(v driver.Value) (uuid.UUID, bool) {
	switch value := v.(type) {
	case string:
		id, err := uuid.Parse(value)
		return id, err == nil
	case []byte:
		id, err := uuid.ParseBytes(value)
		return id, err == nil
	case uuid.UUID:
		return value, true
	default:
		return uuid.Nil, false
	}
}
