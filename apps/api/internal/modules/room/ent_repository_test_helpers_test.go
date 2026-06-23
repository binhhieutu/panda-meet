package room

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

func expectCountRows(count int) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"count"}).AddRow(count)
}

type capturedUUIDArg struct {
	value uuid.UUID
}

func (a *capturedUUIDArg) Match(v driver.Value) bool {
	id, ok := driverUUID(v)
	if !ok || id == uuid.Nil {
		return false
	}
	if a.value == uuid.Nil {
		a.value = id
		return true
	}
	return a.value == id
}

func driverUUID(v driver.Value) (uuid.UUID, bool) {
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
