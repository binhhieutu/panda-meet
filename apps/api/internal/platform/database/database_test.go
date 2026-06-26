package database

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/binhhieutu/panda-meet/apps/api/ent"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

func TestConfigValidateRejectsEmptyURL(t *testing.T) {
	cfg := Config{}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}

func TestConfigValidateAcceptsPostgresURL(t *testing.T) {
	cfg := Config{
		URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
		MaxOpenConns:    70,
		MaxIdleConns:    20,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestConfigValidateRejectsInvalidPoolSettings(t *testing.T) {
	tests := map[string]Config{
		"non-positive max open": {
			URL:          "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns: 0,
			MaxIdleConns: 0,
		},
		"negative max idle": {
			URL:          "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns: 10,
			MaxIdleConns: -1,
		},
		"idle greater than open": {
			URL:          "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns: 10,
			MaxIdleConns: 11,
		},
		"negative lifetime": {
			URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxLifetime: -time.Second,
		},
		"negative idle time": {
			URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxIdleTime: -time.Second,
		},
	}

	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
	}
}

func TestApplyPoolSettingsConfiguresDatabase(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	mock.ExpectClose()

	cfg := Config{
		URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
		MaxOpenConns:    7,
		MaxIdleConns:    3,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}

	applyPoolSettings(db, cfg)

	if got := db.Stats().MaxOpenConnections; got != 7 {
		t.Fatalf("MaxOpenConnections = %d, want 7", got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestHandleStatsReturnsDatabaseStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	mock.ExpectClose()
	db.SetMaxOpenConns(9)

	handle := &Handle{DB: db}
	if got := handle.Stats().MaxOpenConnections; got != 9 {
		t.Fatalf("Stats().MaxOpenConnections = %d, want 9", got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestHandleStatsReturnsZeroStatsWithoutDatabase(t *testing.T) {
	tests := map[string]*Handle{
		"nil handle":   nil,
		"nil database": {},
	}

	for name, handle := range tests {
		t.Run(name, func(t *testing.T) {
			if got := handle.Stats(); got != (sql.DBStats{}) {
				t.Fatalf("Stats() = %+v, want zero stats", got)
			}
		})
	}
}

func TestHandleCloseReturnsClientCloseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}

	want := errors.New("close failed")
	mock.ExpectClose().WillReturnError(want)

	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	handle := &Handle{DB: db, Client: client}

	if err := handle.Close(); !errors.Is(err, want) {
		t.Fatalf("Close() error = %v, want %v", err, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestHandleCloseFallsBackToDatabase(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	mock.ExpectClose()

	handle := &Handle{DB: db}
	if err := handle.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
