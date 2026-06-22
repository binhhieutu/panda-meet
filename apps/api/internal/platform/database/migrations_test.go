package database

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const initMigrationFile = "202606220001_init.sql"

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
		requireSQLFragment(t, sql, "id UUID PRIMARY KEY")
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
		"CREATE UNIQUE INDEX recordings_egress_id ON recordings (egress_id) WHERE egress_id IS NOT NULL",
		"CREATE UNIQUE INDEX refresh_tokens_token_hash ON refresh_tokens (token_hash)",
	} {
		requireSQLFragment(t, sql, fragment)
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

func readInitialMigration(t *testing.T) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", "ent", "migrate", "migrations", initMigrationFile)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read initial migration %s: %v", path, err)
	}
	return normalizeSQL(string(body))
}

func requireSQLFragment(t *testing.T, sql string, fragment string) {
	t.Helper()

	normalized := normalizeSQL(fragment)
	if !strings.Contains(sql, normalized) {
		t.Fatalf("expected migration SQL to contain %q", normalized)
	}
}

func normalizeSQL(sql string) string {
	return strings.Join(strings.Fields(sql), " ")
}
