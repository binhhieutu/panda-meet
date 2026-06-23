package app

import (
	"io"
	"log/slog"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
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
