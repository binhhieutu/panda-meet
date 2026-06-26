package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/database"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/seed"
)

type seedConfig struct {
	DatabaseURL string
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		slog.Error("load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handle, err := database.Open(ctx, database.Config{
		URL:             cfg.DatabaseURL,
		MaxOpenConns:    4,
		MaxIdleConns:    2,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	})
	if err != nil {
		slog.Error("open database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if err := handle.Close(); err != nil {
			slog.Error("close database", slog.String("error", err.Error()))
		}
	}()

	if err := seed.Run(ctx, seed.NewEntStore(handle.Client)); err != nil {
		slog.Error("seed demo data", slog.String("error", err.Error()))
		os.Exit(1)
	}
	slog.Info("seeded panda meet demo data")
}

func loadConfig() (seedConfig, error) {
	if os.Getenv("PANDA_ALLOW_DEMO_SEED") != "1" {
		return seedConfig{}, errors.New("PANDA_ALLOW_DEMO_SEED=1 is required to seed known demo credentials")
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return seedConfig{}, errors.New("DATABASE_URL must not be empty")
	}
	return seedConfig{DatabaseURL: databaseURL}, nil
}
