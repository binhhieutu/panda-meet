package auth

import (
	"database/sql"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
)

var (
	entTestNow       = time.Date(2026, 6, 22, 12, 0, 0, 0, time.UTC)
	entTestExpiresAt = entTestNow.Add(14 * 24 * time.Hour)
)

func newEntRepositoryTest(t *testing.T) (*EntRepository, sqlmock.Sqlmock, func()) {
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

func expectUserRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id",
		"workspace_id",
		"email",
		"password_hash",
		"display_name",
		"avatar_url",
		"role",
		"is_active",
		"created_at",
	})
}

func expectRefreshTokenRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id",
		"user_id",
		"token_hash",
		"expires_at",
		"revoked_at",
		"replaced_by_token_id",
		"created_at",
	})
}

func nullTime() sql.NullTime {
	return sql.NullTime{}
}
