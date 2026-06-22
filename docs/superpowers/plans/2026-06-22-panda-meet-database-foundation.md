# Panda Meet Database Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the PostgreSQL data-model foundation for Panda Meet using Ent schemas, versioned SQL migrations, a database client package, and seeded demo workspace/users.

**Architecture:** Keep Ent under `apps/api/internal/ent` as the generated persistence layer, but keep application code behind platform/database and seed packages so future modules do not depend on raw database setup. Use committed PostgreSQL migration SQL and Atlas config for versioned migration workflow; Docker is currently unavailable in this environment, so this phase verifies compile-time correctness and static migration coverage, while runtime Postgres validation is left for a Docker-enabled machine.

**Tech Stack:** Go 1.26, Ent, Atlas migration layout, PostgreSQL SQL, pgx stdlib driver, bcrypt password hashing, standard Go tests.

---

## Scope Check

This phase covers:

- Ent schema-as-code for the core MVP tables.
- Generated Ent client code.
- PostgreSQL initial migration SQL.
- Atlas configuration pointing to Ent schemas and migration directory.
- Database client construction using `pgx` and Ent.
- Seed package and `cmd/seed` for one workspace and demo users.
- Static migration coverage tests and seed behavior tests.

This phase does not cover:

- Running real PostgreSQL migrations, because `docker` is not on PATH in the current shell.
- ConnectRPC APIs.
- Login endpoints and refresh-token rotation.
- Chat/call/realtime behavior.
- LiveKit, TURN, MinIO, or the React/Vite app.

## File Structure

Create:

- `apps/api/ent/generate.go` - `go generate` entrypoint for Ent code generation.
- `apps/api/ent/schema/workspace.go` - workspace table schema.
- `apps/api/ent/schema/user.go` - user table schema.
- `apps/api/ent/schema/refreshtoken.go` - refresh-token schema.
- `apps/api/ent/schema/room.go` - room schema.
- `apps/api/ent/schema/roommember.go` - room-member schema.
- `apps/api/ent/schema/message.go` - message schema.
- `apps/api/ent/schema/callsession.go` - call-session schema.
- `apps/api/ent/schema/callparticipant.go` - call-participant schema.
- `apps/api/ent/schema/recording.go` - recording schema.
- `apps/api/ent/migrate/migrations/202606220001_init.sql` - initial PostgreSQL migration.
- `apps/api/ent/migrate/migrations/atlas.sum` - Atlas migration directory integrity file.
- `apps/api/atlas.hcl` - Atlas config for Ent desired state and migration dir.
- `apps/api/internal/platform/database/database.go` - database open/close helper.
- `apps/api/internal/platform/database/database_test.go` - database config validation tests.
- `apps/api/internal/platform/database/migrations_test.go` - migration static coverage tests.
- `apps/api/internal/platform/seed/seed.go` - seed use case and repository interface.
- `apps/api/internal/platform/seed/seed_test.go` - seed tests with fake repository.
- `apps/api/cmd/seed/main.go` - seed CLI command.

Modify:

- `apps/api/go.mod` and `apps/api/go.sum` - add Ent, pgx, and uuid dependencies.
- `Makefile` - add `panda-api-generate` and `panda-seed` targets.
- `docs/panda-meet/foundation-runbook.md` - add database foundation notes and seed command.

Generated:

- `apps/api/ent/**` generated files from Ent. These files are committed because the app imports them.

## Task 1: Ent Schemas And Code Generation

**Files:**

- Create: `apps/api/ent/generate.go`
- Create: `apps/api/ent/schema/*.go`
- Modify: `apps/api/go.mod`
- Generated: `apps/api/ent/**`

- [ ] **Step 1: Add Ent and UUID dependencies**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go get entgo.io/ent entgo.io/ent/cmd/ent github.com/google/uuid'
```

Expected: `apps/api/go.mod` includes Ent and `github.com/google/uuid`.

- [ ] **Step 2: Add Ent generate entrypoint**

Create `apps/api/ent/generate.go`:

```go
package ent

//go:generate go run entgo.io/ent/cmd/ent generate ./schema
```

- [ ] **Step 3: Add schema files**

Create Ent schemas for these entities:

- `Workspace`: `id`, `name`, `slug`, `created_at`.
- `User`: `id`, `workspace_id`, `email`, `password_hash`, `display_name`, `avatar_url`, `role`, `created_at`.
- `RefreshToken`: `id`, `user_id`, `token_hash`, `expires_at`, `revoked_at`, `replaced_by_token_id`, `created_at`.
- `Room`: `id`, `workspace_id`, `name`, `type`, `created_by`, `created_at`.
- `RoomMember`: `room_id`, `user_id`, `role`, `joined_at`.
- `Message`: `id`, `workspace_id`, `room_id`, `sender_id`, `body`, `created_at`, `edited_at`, `deleted_at`.
- `CallSession`: `id`, `workspace_id`, `room_id`, `livekit_room_name`, `type`, `status`, `started_by`, `started_at`, `ended_at`.
- `CallParticipant`: `id`, `call_session_id`, `user_id`, `livekit_identity`, `status`, `joined_at`, `left_at`.
- `Recording`: `id`, `workspace_id`, `call_session_id`, `egress_id`, `status`, `object_key`, `started_by`, `started_at`, `ended_at`, `duration_seconds`.

Use:

```go
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable()
field.Time("created_at").Default(time.Now).Immutable()
field.String("email").NotEmpty()
field.String("role").Default("member")
field.String("type").NotEmpty()
field.String("status").NotEmpty()
```

Use indexes for:

- Unique workspace slug.
- Unique `(workspace_id, email)` users.
- Unique refresh token hash.
- Unique `(room_id, user_id)` room member.
- Message query index `(workspace_id, room_id, created_at)`.
- Call session query index `(workspace_id, room_id, status)`.
- Unique recording egress ID when present.

- [ ] **Step 4: Generate Ent code**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go generate ./ent'
```

Expected: Ent generated files appear under `apps/api/ent`.

- [ ] **Step 5: Run generation verification**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./ent/...'
```

Expected: generated Ent packages compile.

- [ ] **Step 6: Commit**

Run:

```powershell
rtk git add apps/api/go.mod apps/api/go.sum apps/api/ent
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add ent data model"
```

Expected: one commit containing Ent schemas and generated code.

## Task 2: PostgreSQL Migration And Atlas Config

**Files:**

- Create: `apps/api/ent/migrate/migrations/202606220001_init.sql`
- Create: `apps/api/ent/migrate/migrations/atlas.sum`
- Create: `apps/api/atlas.hcl`
- Create: `apps/api/internal/platform/database/migrations_test.go`

- [ ] **Step 1: Write static migration coverage test**

Create `apps/api/internal/platform/database/migrations_test.go`:

```go
package database

import (
	"os"
	"strings"
	"testing"
)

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
		if !strings.Contains(sql, "CREATE TABLE "+table) {
			t.Fatalf("migration missing table %s", table)
		}
	}
}

func TestInitialMigrationDefinesWorkspaceIndexes(t *testing.T) {
	sql := readInitialMigration(t)
	for _, fragment := range []string{
		"CREATE UNIQUE INDEX workspaces_slug_key",
		"CREATE UNIQUE INDEX users_workspace_email_key",
		"CREATE UNIQUE INDEX room_members_room_user_key",
		"CREATE INDEX messages_workspace_room_created_at_idx",
		"CREATE INDEX call_sessions_workspace_room_status_idx",
	} {
		if !strings.Contains(sql, fragment) {
			t.Fatalf("migration missing index fragment %q", fragment)
		}
	}
}

func readInitialMigration(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile("../../ent/migrate/migrations/202606220001_init.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	return string(body)
}
```

- [ ] **Step 2: Run test and verify it fails**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/database'
```

Expected: FAIL because migration file does not exist.

- [ ] **Step 3: Add initial migration SQL**

Create `apps/api/ent/migrate/migrations/202606220001_init.sql` with PostgreSQL DDL for all core tables, foreign keys, check constraints for enum-like text columns, unique indexes, and query indexes. Use `uuid` primary keys and `TIMESTAMPTZ` timestamps. Do not enable destructive auto-migration.

- [ ] **Step 4: Add Atlas config**

Create `apps/api/atlas.hcl`:

```hcl
data "external_schema" "ent" {
  program = [
    "go",
    "run",
    "-mod=mod",
    "entgo.io/ent/cmd/ent",
    "schema",
    "./ent/schema",
  ]
}

env "local" {
  src = data.external_schema.ent.url
  dev = "docker://postgres/16/panda_meet_dev"
  migration {
    dir = "file://ent/migrate/migrations"
  }
  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
```

- [ ] **Step 5: Add migration directory integrity file**

Create `apps/api/ent/migrate/migrations/atlas.sum`. If Atlas CLI is unavailable, add a committed file with a clear sum header and regenerate with Atlas on a Docker-enabled machine before production migration use:

```text
h1:manual-initial-migration-requires-atlas-refresh
202606220001_init.sql h1:manual-initial-migration-requires-atlas-refresh
```

- [ ] **Step 6: Run migration tests**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/database'
```

Expected: PASS.

- [ ] **Step 7: Commit**

Run:

```powershell
rtk git add apps/api/atlas.hcl apps/api/ent/migrate/migrations apps/api/internal/platform/database/migrations_test.go
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add postgres migration foundation"
```

Expected: one commit containing migration SQL, Atlas config, and tests.

## Task 3: Database Client Package

**Files:**

- Create: `apps/api/internal/platform/database/database.go`
- Create: `apps/api/internal/platform/database/database_test.go`
- Modify: `apps/api/go.mod`
- Modify: `apps/api/go.sum`

- [ ] **Step 1: Write database config tests**

Create `apps/api/internal/platform/database/database_test.go`:

```go
package database

import "testing"

func TestConfigValidateRejectsEmptyURL(t *testing.T) {
	cfg := Config{}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}

func TestConfigValidateAcceptsPostgresURL(t *testing.T) {
	cfg := Config{URL: "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}
```

- [ ] **Step 2: Run test and verify it fails**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/database'
```

Expected: FAIL because `Config` does not exist.

- [ ] **Step 3: Add pgx dependency**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go get github.com/jackc/pgx/v5'
```

Expected: pgx dependency is added.

- [ ] **Step 4: Add database client helper**

Create `apps/api/internal/platform/database/database.go`:

```go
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
	return &Handle{DB: db, Client: ent.NewClient(ent.Driver(driver))}, nil
}

func (h *Handle) Close() error {
	if h == nil {
		return nil
	}
	if h.Client != nil {
		h.Client.Close()
	}
	if h.DB != nil {
		return h.DB.Close()
	}
	return nil
}
```

- [ ] **Step 5: Run tests**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/database'
```

Expected: PASS.

- [ ] **Step 6: Commit**

Run:

```powershell
rtk git add apps/api/internal/platform/database apps/api/go.mod apps/api/go.sum
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add database client helper"
```

Expected: one commit containing database helper.

## Task 4: Seed Package And Command

**Files:**

- Create: `apps/api/internal/platform/seed/seed.go`
- Create: `apps/api/internal/platform/seed/seed_test.go`
- Create: `apps/api/cmd/seed/main.go`
- Modify: `Makefile`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] **Step 1: Write seed tests**

Create `apps/api/internal/platform/seed/seed_test.go`:

```go
package seed

import (
	"context"
	"testing"

	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

func TestDemoData(t *testing.T) {
	data := DemoData()
	if data.Workspace.Name != "Panda Meet Demo" {
		t.Fatalf("workspace name = %q", data.Workspace.Name)
	}
	if len(data.Users) != 3 {
		t.Fatalf("user count = %d, want 3", len(data.Users))
	}
	for _, user := range data.Users {
		if user.Password != "PandaMeet123!" {
			t.Fatalf("unexpected password for %s", user.Email)
		}
	}
}

func TestRunSeedsWorkspaceAndUsers(t *testing.T) {
	store := &fakeStore{}
	if err := Run(context.Background(), store); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if store.workspace.Slug != "panda-meet-demo" {
		t.Fatalf("workspace slug = %q", store.workspace.Slug)
	}
	if len(store.users) != 3 {
		t.Fatalf("seeded users = %d, want 3", len(store.users))
	}
	for _, user := range store.users {
		if err := auth.VerifyPassword(user.PasswordHash, "PandaMeet123!"); err != nil {
			t.Fatalf("password hash for %s does not verify: %v", user.Email, err)
		}
	}
}

type fakeStore struct {
	workspace WorkspaceSeed
	users     []UserSeed
}

func (f *fakeStore) UpsertWorkspace(ctx context.Context, workspace WorkspaceSeed) error {
	f.workspace = workspace
	return nil
}

func (f *fakeStore) UpsertUser(ctx context.Context, user UserSeed) error {
	f.users = append(f.users, user)
	return nil
}
```

- [ ] **Step 2: Run test and verify it fails**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/seed'
```

Expected: FAIL because package does not exist.

- [ ] **Step 3: Add seed package**

Create `apps/api/internal/platform/seed/seed.go` with:

- `DemoData()` returning workspace `Panda Meet Demo`, slug `panda-meet-demo`, and users `alice@panda.test`, `bob@panda.test`, `charlie@panda.test`.
- `Run(ctx, store)` hashing demo passwords and calling `UpsertWorkspace`, then `UpsertUser`.
- `EntStore` adapter with `UpsertWorkspace` and `UpsertUser` using Ent `OnConflictColumns(...).UpdateNewValues()`.

- [ ] **Step 4: Add seed command**

Create `apps/api/cmd/seed/main.go` that:

- Loads config using `internal/config.Load()`.
- Opens database with `database.Open(ctx, database.Config{URL: cfg.DatabaseURL})`.
- Calls `seed.Run(ctx, seed.NewEntStore(handle.Client))`.

- [ ] **Step 5: Update Makefile**

Add:

```makefile
.PHONY: panda-api-generate panda-seed

panda-api-generate:
	cd $(PANDA_API_DIR) && $(GO) generate ./ent

panda-seed:
	cd $(PANDA_API_DIR) && $(GO) run ./cmd/seed
```

- [ ] **Step 6: Update runbook**

Add a "Seed Demo Data" subsection to `docs/panda-meet/foundation-runbook.md`:

```markdown
## Seed Demo Data

After migrations are applied, seed the demo workspace and users:

```powershell
rtk make panda-seed
```

Demo users:

- `alice@panda.test`
- `bob@panda.test`
- `charlie@panda.test`

Password: `PandaMeet123!`
```

- [ ] **Step 7: Run tests**

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./...; go vet ./...'
```

Expected: PASS.

- [ ] **Step 8: Commit**

Run:

```powershell
rtk git add apps/api/cmd/seed apps/api/internal/platform/seed Makefile docs/panda-meet/foundation-runbook.md
rtk git -c user.name="Minh Hieu" -c user.email="codex@local" commit -m "feat: add demo seed command"
```

Expected: one commit containing seed package and command.

## Final Verification

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go generate ./ent; go test -count=1 ./...; go vet ./...'
rtk git diff --check
rtk git status --short --branch
```

Expected:

- Ent code generation is idempotent.
- All Go packages pass tests.
- `go vet` passes.
- No whitespace errors.
- Working tree is clean.

Docker-dependent checks remain blocked until Docker is installed or exposed on PATH:

```powershell
rtk docker compose -f docker-compose.panda.yml config
rtk docker compose -f docker-compose.panda.yml up --build
```
