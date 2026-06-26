package app

import (
	"context"
	"database/sql"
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
	cfg.LiveKitServerURL = "ws://127.0.0.1:7880"
	cfg.LiveKitAPIKey = "devkey"
	cfg.LiveKitAPISecret = "devsecretdevsecretdevsecret12"
	cfg.LiveKitTokenTTLSeconds = 3600
	cfg.S3Endpoint = "http://minio:9000"
	cfg.S3PublicEndpoint = "http://127.0.0.1:9000"
	cfg.S3Region = "us-east-1"
	cfg.S3Bucket = "panda-recordings"
	cfg.S3AccessKey = "pandaadmin"
	cfg.S3SecretKey = "PandaMeet123!"
	cfg.S3ForcePathStyle = true
	cfg.S3PresignTTLSeconds = 900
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
	stats      sql.DBStats
}

func (d *fakeAppDatabase) authClient() authEntClient {
	return d.client
}

func (d *fakeAppDatabase) Stats() sql.DBStats {
	return d.stats
}

func (d *fakeAppDatabase) Close() error {
	d.closeCalls++
	return nil
}
