package app

import (
	"context"
	"io"
	"log/slog"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/database"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testCompositionConfig() config.Config {
	cfg := testConfig()
	cfg.LiveKitURL = "ws://127.0.0.1:7880"
	cfg.LiveKitAPIKey = "devkey"
	cfg.LiveKitAPISecret = "devsecretdevsecretdevsecret12"
	cfg.LiveKitTokenTTLSeconds = 3600
	return cfg
}

func openFakeAppDatabase(db appDatabase) func(context.Context, database.Config) (appDatabase, error) {
	return func(context.Context, database.Config) (appDatabase, error) {
		return db, nil
	}
}

func openTrackedFakeAppDatabase(db appDatabase, opened *bool) func(context.Context, database.Config) (appDatabase, error) {
	return func(context.Context, database.Config) (appDatabase, error) {
		*opened = true
		return db, nil
	}
}

func failOpenDatabase(err error) func(context.Context, database.Config) (appDatabase, error) {
	return func(context.Context, database.Config) (appDatabase, error) {
		return nil, err
	}
}

type fakeAppDatabase struct {
	closeCalls int
	client     authEntClient
}

func (d *fakeAppDatabase) authClient() authEntClient {
	return d.client
}

func (d *fakeAppDatabase) Close() error {
	d.closeCalls++
	return nil
}
