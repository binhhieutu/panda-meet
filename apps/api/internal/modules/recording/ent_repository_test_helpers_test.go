package recording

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

var entRecordingTestNow = time.Date(2026, 6, 23, 10, 0, 0, 0, time.UTC)

func newRecordingEntRepositoryTest(t *testing.T) (*EntRepository, sqlmock.Sqlmock, func()) {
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

func expectRecordingRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id",
		"workspace_id",
		"call_session_id",
		"egress_id",
		"status",
		"object_key",
		"started_by",
		"started_at",
		"ended_at",
		"duration_seconds",
	})
}

func expectVisibleRecordingQuery(mock sqlmock.Sqlmock, workspaceID, recordingID, userID uuid.UUID) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(`SELECT (.+) FROM "recordings" WHERE .*"workspace_id".* AND .*"id".* AND EXISTS .*"call_sessions".*"workspace_id".*EXISTS .*"rooms".*"workspace_id".*EXISTS .*"room_members".*"user_id".*`).
		WithArgs(workspaceID, recordingID, workspaceID, workspaceID, userID)
}

func expectVisibleRecordingListQuery(mock sqlmock.Sqlmock, workspaceID, callID, userID uuid.UUID) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(`SELECT (.+) FROM "recordings" WHERE .*"workspace_id".* AND .*"call_session_id".* AND EXISTS .*"call_sessions".*"workspace_id".*EXISTS .*"rooms".*"workspace_id".*EXISTS .*"room_members".*"user_id".*`).
		WithArgs(workspaceID, callID, workspaceID, workspaceID, userID)
}

func expectScopedRecordingUpdate(mock sqlmock.Sqlmock, workspaceID, recordingID uuid.UUID, setPattern string, args ...driver.Value) *sqlmock.ExpectedExec {
	withArgs := append(args, workspaceID, recordingID)
	return mock.ExpectExec(`UPDATE "recordings" SET ` + setPattern + ` WHERE .*"workspace_id".* AND .*"id"`).
		WithArgs(withArgs...)
}

func expectActiveScopedRecordingUpdate(mock sqlmock.Sqlmock, workspaceID, recordingID uuid.UUID, setPattern string, args ...driver.Value) *sqlmock.ExpectedExec {
	withArgs := append(args, workspaceID, recordingID, RecordingStatusActive)
	return mock.ExpectExec(`UPDATE "recordings" SET ` + setPattern + ` WHERE .*"workspace_id".* AND .*"id".* AND .*"status"`).
		WithArgs(withArgs...)
}

func expectScopedRecordingQuery(mock sqlmock.Sqlmock, workspaceID, recordingID uuid.UUID) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(`SELECT (.+) FROM "recordings" WHERE .*"workspace_id".* AND .*"id"`).
		WithArgs(workspaceID, recordingID)
}

func addRecordingRow(rows *sqlmock.Rows, rec Recording) *sqlmock.Rows {
	return rows.AddRow(
		rec.ID,
		rec.WorkspaceID,
		rec.CallSessionID,
		rec.EgressID,
		rec.Status,
		rec.ObjectKey,
		rec.StartedBy,
		rec.StartedAt,
		rec.EndedAt,
		rec.DurationSeconds,
	)
}
