package room

import (
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
)

var entRoomTestNow = time.Date(2026, 6, 23, 10, 0, 0, 0, time.UTC)

func newRoomEntRepositoryTest(t *testing.T) (*EntRepository, sqlmock.Sqlmock, func()) {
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

func expectRoomRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id",
		"workspace_id",
		"name",
		"type",
		"created_by",
		"created_at",
	})
}
