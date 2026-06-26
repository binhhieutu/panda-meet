package database

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const initMigrationFile = "202606220001_init.sql"
const roomReadIndexesMigrationFile = "202606250001_room_read_indexes.sql"

func TestInitialMigrationDefinesCoreTables(t *testing.T) {
	sql := readInitialMigration(t)

	for _, table := range []string{
		"workspaces",
		"users",
		"refresh_tokens",
		"rooms",
		"room_members",
		"messages",
		"call_sessions",
		"call_participants",
		"recordings",
	} {
		requireSQLFragment(t, sql, "CREATE TABLE "+table+" (")
		requireSQLFragment(t, tableSQL(t, sql, table), "id UUID PRIMARY KEY")
	}
}

func TestInitialMigrationDefinesGeneratedIndexesAndUniques(t *testing.T) {
	sql := readInitialMigration(t)

	for _, fragment := range []string{
		"CREATE UNIQUE INDEX workspace_slug ON workspaces (slug)",
		"CREATE UNIQUE INDEX user_workspace_id_email ON users (workspace_id, email)",
		"CREATE UNIQUE INDEX roommember_room_id_user_id ON room_members (room_id, user_id)",
		"CREATE INDEX message_workspace_id_room_id_created_at ON messages (workspace_id, room_id, created_at)",
		"CREATE INDEX callsession_workspace_id_room_id_status ON call_sessions (workspace_id, room_id, status)",
		"CREATE UNIQUE INDEX recordings_egress_id_key ON recordings (egress_id)",
		"CREATE UNIQUE INDEX refresh_tokens_token_hash_key ON refresh_tokens (token_hash)",
		"CREATE UNIQUE INDEX refresh_tokens_replaced_by_token_id_key ON refresh_tokens (replaced_by_token_id)",
	} {
		requireSQLFragment(t, sql, fragment)
	}
}

func TestRoomReadIndexesMigrationDefinesHotPathIndexes(t *testing.T) {
	sql := normalizeSQL(readMigrationFile(t, roomReadIndexesMigrationFile))

	for _, fragment := range []string{
		"-- atlas:txmode none",
		"CREATE INDEX CONCURRENTLY room_members_user_id_room_id ON room_members (user_id, room_id)",
		"CREATE INDEX CONCURRENTLY rooms_workspace_id_created_at_id ON rooms (workspace_id, created_at, id)",
	} {
		requireSQLFragment(t, sql, fragment)
	}
}

func TestInitialMigrationDefinesPostgresColumnTypes(t *testing.T) {
	sql := readInitialMigration(t)

	for table, columns := range map[string][]string{
		"workspaces":        {"created_at TIMESTAMPTZ NOT NULL"},
		"users":             {"is_active BOOLEAN NOT NULL DEFAULT true", "created_at TIMESTAMPTZ NOT NULL"},
		"refresh_tokens":    {"expires_at TIMESTAMPTZ NOT NULL", "revoked_at TIMESTAMPTZ NULL", "created_at TIMESTAMPTZ NOT NULL"},
		"rooms":             {"created_at TIMESTAMPTZ NOT NULL"},
		"room_members":      {"joined_at TIMESTAMPTZ NOT NULL"},
		"messages":          {"created_at TIMESTAMPTZ NOT NULL", "edited_at TIMESTAMPTZ NULL", "deleted_at TIMESTAMPTZ NULL"},
		"call_sessions":     {"started_at TIMESTAMPTZ NOT NULL", "ended_at TIMESTAMPTZ NULL"},
		"call_participants": {"joined_at TIMESTAMPTZ NOT NULL", "left_at TIMESTAMPTZ NULL"},
		"recordings":        {"started_at TIMESTAMPTZ NOT NULL", "ended_at TIMESTAMPTZ NULL", "duration_seconds BIGINT NULL"},
	} {
		block := tableSQL(t, sql, table)
		for _, column := range columns {
			requireSQLFragment(t, block, column)
		}
	}
}

func TestInitialMigrationDefinesRelationAndEnumConstraints(t *testing.T) {
	sql := readInitialMigration(t)

	for _, fragment := range []string{
		"CONSTRAINT users_workspaces_users FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION",
		"CONSTRAINT refresh_tokens_refresh_tokens_replacement_token FOREIGN KEY (replaced_by_token_id) REFERENCES refresh_tokens (id) ON DELETE SET NULL",
		"CONSTRAINT refresh_tokens_users_refresh_tokens FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE NO ACTION",
		"CONSTRAINT rooms_workspaces_rooms FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION",
		"CONSTRAINT rooms_users_created_rooms FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE NO ACTION",
		"CONSTRAINT room_members_rooms_room_members FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE NO ACTION",
		"CONSTRAINT room_members_users_room_members FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE NO ACTION",
		"CONSTRAINT messages_rooms_messages FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE NO ACTION",
		"CONSTRAINT messages_users_sent_messages FOREIGN KEY (sender_id) REFERENCES users (id) ON DELETE NO ACTION",
		"CONSTRAINT messages_workspaces_messages FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION",
		"CONSTRAINT call_sessions_rooms_call_sessions FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE NO ACTION",
		"CONSTRAINT call_sessions_users_started_call_sessions FOREIGN KEY (started_by) REFERENCES users (id) ON DELETE NO ACTION",
		"CONSTRAINT call_sessions_workspaces_call_sessions FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION",
		"CONSTRAINT call_participants_call_sessions_participants FOREIGN KEY (call_session_id) REFERENCES call_sessions (id) ON DELETE NO ACTION",
		"CONSTRAINT call_participants_users_call_participants FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE NO ACTION",
		"CONSTRAINT recordings_call_sessions_recordings FOREIGN KEY (call_session_id) REFERENCES call_sessions (id) ON DELETE NO ACTION",
		"CONSTRAINT recordings_users_started_recordings FOREIGN KEY (started_by) REFERENCES users (id) ON DELETE NO ACTION",
		"CONSTRAINT recordings_workspaces_recordings FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE NO ACTION",
		"CHECK (role IN ('owner', 'admin', 'member'))",
		"CHECK (type IN ('direct', 'group'))",
		"CHECK (status IN ('active', 'ended'))",
		"CHECK (status IN ('joined', 'left'))",
		"CHECK (status IN ('starting', 'active', 'completed', 'failed'))",
	} {
		requireSQLFragment(t, sql, fragment)
	}
}

func TestAtlasConfigDefinesRunnableEntExternalSchema(t *testing.T) {
	hcl := readAPIFile(t, "atlas.hcl")

	for _, fragment := range []string{
		`"-mod=readonly"`,
		`"entgo.io/ent/cmd/ent"`,
		`"schema"`,
		`"--dialect"`,
		`"postgres"`,
		`"--version"`,
		`"16"`,
		`"./ent/schema"`,
		`dev = "docker://postgres/16/panda_meet_dev"`,
		`dir = "file://ent/migrate/migrations"`,
	} {
		requireSQLFragment(t, hcl, fragment)
	}

	requireOrderedFragments(t, hcl, `"-mod=readonly"`, `"entgo.io/ent/cmd/ent"`, `"schema"`, `"--dialect"`, `"postgres"`, `"--version"`, `"16"`, `"./ent/schema"`)
}

func readInitialMigration(t *testing.T) string {
	t.Helper()

	return normalizeSQL(readMigrationFile(t, initMigrationFile))
}

func readMigrationFile(t *testing.T, name string) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", "ent", "migrate", "migrations", name)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read migration file %s: %v", path, err)
	}
	return string(body)
}

func readAPIFile(t *testing.T, name string) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", name)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read API file %s: %v", path, err)
	}
	return string(body)
}

func tableSQL(t *testing.T, sql string, table string) string {
	t.Helper()

	start := strings.Index(sql, "CREATE TABLE "+table+" (")
	if start == -1 {
		t.Fatalf("expected migration SQL to contain CREATE TABLE for %s", table)
	}
	remaining := sql[start:]
	end := strings.Index(remaining, ");")
	if end == -1 {
		t.Fatalf("expected CREATE TABLE for %s to end with );", table)
	}
	return remaining[:end+2]
}

func requireSQLFragment(t *testing.T, sql string, fragment string) {
	t.Helper()

	normalized := normalizeSQL(fragment)
	if !strings.Contains(sql, normalized) {
		t.Fatalf("expected migration SQL to contain %q", normalized)
	}
}

func requireOrderedFragments(t *testing.T, content string, fragments ...string) {
	t.Helper()

	offset := 0
	for _, fragment := range fragments {
		index := strings.Index(content[offset:], fragment)
		if index == -1 {
			t.Fatalf("expected content to contain %q after offset %d", fragment, offset)
		}
		offset += index + len(fragment)
	}
}

func normalizeSQL(sql string) string {
	return strings.Join(strings.Fields(sql), " ")
}
