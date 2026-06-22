package database

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"ariga.io/atlas/sql/migrate"
)

func TestAtlasSumValidatesMigrationDirectory(t *testing.T) {
	dir, err := migrate.NewLocalDir(filepath.Join("..", "..", "..", "ent", "migrate", "migrations"))
	if err != nil {
		t.Fatalf("open migration directory: %v", err)
	}
	if err := migrate.Validate(dir); err != nil {
		t.Fatalf("validate Atlas migration checksum: %v", err)
	}
}

func TestEntExternalSchemaDefinesEnumChecks(t *testing.T) {
	output := runEntExternalSchema(t)
	sql := normalizeSQL(output)

	for _, fragment := range []string{
		`CONSTRAINT "users_role_check" CHECK (role IN ('owner', 'admin', 'member'))`,
		`CONSTRAINT "room_members_role_check" CHECK (role IN ('owner', 'admin', 'member'))`,
		`CONSTRAINT "rooms_type_check" CHECK (type IN ('direct', 'group'))`,
		`CONSTRAINT "call_sessions_type_check" CHECK (type IN ('direct', 'group'))`,
		`CONSTRAINT "call_sessions_status_check" CHECK (status IN ('active', 'ended'))`,
		`CONSTRAINT "call_participants_status_check" CHECK (status IN ('joined', 'left'))`,
		`CONSTRAINT "recordings_status_check" CHECK (status IN ('starting', 'active', 'completed', 'failed'))`,
	} {
		requireSQLFragment(t, sql, fragment)
	}
}

func runEntExternalSchema(t *testing.T) string {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		goToolPath(),
		"run",
		"-mod=readonly",
		"entgo.io/ent/cmd/ent",
		"schema",
		"--dialect",
		"postgres",
		"--version",
		"16",
		"./ent/schema",
	)
	cmd.Dir = filepath.Join("..", "..", "..")

	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("run Ent external schema: %v", ctx.Err())
	}
	if err != nil {
		t.Fatalf("run Ent external schema: %v\n%s", err, string(output))
	}
	return string(output)
}

func goToolPath() string {
	name := "go"
	if runtime.GOOS == "windows" {
		name = "go.exe"
	}
	return filepath.Join(runtime.GOROOT(), "bin", name)
}
