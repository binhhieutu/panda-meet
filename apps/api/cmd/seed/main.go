package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/database"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handle, err := database.Open(ctx, database.Config{URL: cfg.DatabaseURL})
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
