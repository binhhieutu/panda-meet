package room

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
)

func TestBeginSerializableTxUsesSerializableIsolation(t *testing.T) {
	driver := &recordingBeginTxDriver{}
	client := ent.NewClient(ent.Driver(driver))

	tx, err := beginSerializableTx(context.Background(), client)
	if err != nil {
		t.Fatalf("beginSerializableTx() error = %v", err)
	}
	if driver.opts == nil || driver.opts.Isolation != sql.LevelSerializable {
		t.Fatalf("BeginTx options = %#v, want serializable isolation", driver.opts)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback() error = %v", err)
	}
}

type recordingBeginTxDriver struct {
	opts *sql.TxOptions
}

func (d *recordingBeginTxDriver) BeginTx(_ context.Context, opts *sql.TxOptions) (dialect.Tx, error) {
	d.opts = opts
	return recordingTx{}, nil
}

func (d *recordingBeginTxDriver) Tx(context.Context) (dialect.Tx, error) {
	return nil, errors.New("plain Tx called")
}

func (d *recordingBeginTxDriver) Exec(context.Context, string, any, any) error {
	return errors.New("unexpected Exec")
}

func (d *recordingBeginTxDriver) Query(context.Context, string, any, any) error {
	return errors.New("unexpected Query")
}

func (d *recordingBeginTxDriver) Close() error {
	return nil
}

func (d *recordingBeginTxDriver) Dialect() string {
	return dialect.Postgres
}

type recordingTx struct{}

func (recordingTx) Exec(context.Context, string, any, any) error {
	return errors.New("unexpected tx Exec")
}

func (recordingTx) Query(context.Context, string, any, any) error {
	return errors.New("unexpected tx Query")
}

func (recordingTx) Commit() error {
	return nil
}

func (recordingTx) Rollback() error {
	return nil
}
