package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/ent"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type Handle struct {
	DB     *sql.DB
	Client *ent.Client
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.URL) == "" {
		return errors.New("database url must not be empty")
	}
	if c.MaxOpenConns <= 0 {
		return errors.New("database max open connections must be positive")
	}
	if c.MaxIdleConns < 0 {
		return errors.New("database max idle connections must be non-negative")
	}
	if c.MaxIdleConns > c.MaxOpenConns {
		return errors.New("database max idle connections must be less than or equal to max open connections")
	}
	if c.ConnMaxLifetime < 0 {
		return errors.New("database connection max lifetime must be non-negative")
	}
	if c.ConnMaxIdleTime < 0 {
		return errors.New("database connection max idle time must be non-negative")
	}
	return nil
}

func applyPoolSettings(db *sql.DB, cfg Config) {
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
}

func Open(ctx context.Context, cfg Config) (*Handle, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	db, err := sql.Open("pgx", cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	applyPoolSettings(db, cfg)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	driver := entsql.OpenDB(dialect.Postgres, db)
	return &Handle{
		DB:     db,
		Client: ent.NewClient(ent.Driver(driver)),
	}, nil
}

func (h *Handle) Stats() sql.DBStats {
	if h == nil || h.DB == nil {
		return sql.DBStats{}
	}
	return h.DB.Stats()
}

func (h *Handle) Close() error {
	if h == nil {
		return nil
	}
	if h.Client != nil {
		return h.Client.Close()
	}
	if h.DB != nil {
		return h.DB.Close()
	}
	return nil
}
