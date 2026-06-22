package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/binhhieutu/panda-meet/apps/api/ent"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	URL string
}

type Handle struct {
	DB     *sql.DB
	Client *ent.Client
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.URL) == "" {
		return errors.New("database url must not be empty")
	}
	return nil
}

func Open(ctx context.Context, cfg Config) (*Handle, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	db, err := sql.Open("pgx", cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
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
