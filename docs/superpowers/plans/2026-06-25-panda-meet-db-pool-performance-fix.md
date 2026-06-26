# Panda Meet DB Pool Performance Fix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Stop read RPC stress tests from exhausting Postgres connections by adding API-side DB pool backpressure, hot read-path indexes, and local pool telemetry.

**Architecture:** Add DB pool fields to application config and pass them into `internal/platform/database`. Apply `database/sql` pool settings before pinging Postgres, expose `db.Stats()` only in local mode through `/debug/dbstats`, add Ent/migration indexes for room list reads, and rerun the ceiling stress harness with pool stats in the report.

**Tech Stack:** Go, `database/sql`, pgx stdlib driver, Ent, Atlas migrations, `net/http`, Node 24 local stress harness.

---

## File Structure

- Modify `apps/api/internal/config/config.go`: add DB pool env fields and validation.
- Modify `apps/api/internal/config/config_test.go`: cover defaults, custom env values, and invalid pool settings.
- Modify `apps/api/internal/config/config_test_helpers_test.go`: add DB pool defaults to `validConfig`.
- Modify `apps/api/internal/platform/database/database.go`: expand `database.Config`, apply pool settings, expose `Stats`.
- Modify `apps/api/internal/platform/database/database_test.go`: test pool config validation and `applyPoolSettings`.
- Modify `apps/api/internal/app/app.go`: add local-only DB stats router option and JSON handler.
- Modify `apps/api/internal/app/app_test.go`: test `/debug/dbstats` is local-only and JSON encodes stats.
- Modify `apps/api/internal/app/app_composition.go`: pass pool config into database open, log effective pool settings, mount local DB stats.
- Modify `apps/api/internal/app/app_composition_test.go`: assert app composition passes DB pool settings.
- Modify `apps/api/internal/app/app_composition_helpers_test.go`: add fake DB stats support.
- Modify `apps/api/cmd/seed/main.go`: pass safe default DB pool settings for seed command.
- Modify `apps/api/ent/schema/room.go`: add room listing index.
- Modify `apps/api/ent/schema/roommember.go`: add user-to-room lookup index.
- Create `apps/api/ent/migrate/migrations/202606250001_room_read_indexes.sql`: migration for the new indexes.
- Modify `apps/api/ent/migrate/migrations/atlas.sum`: update Atlas checksum after adding migration.
- Modify `apps/api/internal/platform/database/migrations_test.go`: assert the new migration defines the hot-path indexes.
- Modify `.codex/qa/ceiling-harness.js`: include `/debug/dbstats` output in snapshots.
- Modify `docker-compose.panda.yml`: document explicit default DB pool env for container runtime.

Keep staging narrow. There are existing unrelated dirty files in this worktree; each commit below stages only the files listed in that task.

---

### Task 1: Add Config-Level DB Pool Settings

**Files:**
- Modify: `apps/api/internal/config/config.go`
- Modify: `apps/api/internal/config/config_test.go`
- Modify: `apps/api/internal/config/config_test_helpers_test.go`

- [ ] **Step 1: Write config tests for DB pool defaults and env override**

Append these tests to `apps/api/internal/config/config_test.go`:

```go
func TestLoadDefaultsDatabasePoolConfig(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.DBMaxOpenConns != 70 {
		t.Fatalf("DBMaxOpenConns = %d, want 70", cfg.DBMaxOpenConns)
	}
	if cfg.DBMaxIdleConns != 20 {
		t.Fatalf("DBMaxIdleConns = %d, want 20", cfg.DBMaxIdleConns)
	}
	if cfg.DBConnMaxLifetimeSeconds != 1800 {
		t.Fatalf("DBConnMaxLifetimeSeconds = %d, want 1800", cfg.DBConnMaxLifetimeSeconds)
	}
	if cfg.DBConnMaxIdleTimeSeconds != 300 {
		t.Fatalf("DBConnMaxIdleTimeSeconds = %d, want 300", cfg.DBConnMaxIdleTimeSeconds)
	}
}

func TestLoadUsesDatabasePoolEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("DB_MAX_OPEN_CONNS", "42")
	t.Setenv("DB_MAX_IDLE_CONNS", "11")
	t.Setenv("DB_CONN_MAX_LIFETIME_SECONDS", "900")
	t.Setenv("DB_CONN_MAX_IDLE_TIME_SECONDS", "120")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.DBMaxOpenConns != 42 {
		t.Fatalf("DBMaxOpenConns = %d, want 42", cfg.DBMaxOpenConns)
	}
	if cfg.DBMaxIdleConns != 11 {
		t.Fatalf("DBMaxIdleConns = %d, want 11", cfg.DBMaxIdleConns)
	}
	if cfg.DBConnMaxLifetimeSeconds != 900 {
		t.Fatalf("DBConnMaxLifetimeSeconds = %d, want 900", cfg.DBConnMaxLifetimeSeconds)
	}
	if cfg.DBConnMaxIdleTimeSeconds != 120 {
		t.Fatalf("DBConnMaxIdleTimeSeconds = %d, want 120", cfg.DBConnMaxIdleTimeSeconds)
	}
}

func TestValidateRejectsInvalidDatabasePoolConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"non-positive max open":        func(cfg *Config) { cfg.DBMaxOpenConns = 0 },
		"negative max idle":            func(cfg *Config) { cfg.DBMaxIdleConns = -1 },
		"idle greater than open":       func(cfg *Config) { cfg.DBMaxOpenConns = 10; cfg.DBMaxIdleConns = 11 },
		"negative connection lifetime": func(cfg *Config) { cfg.DBConnMaxLifetimeSeconds = -1 },
		"negative connection idle":     func(cfg *Config) { cfg.DBConnMaxIdleTimeSeconds = -1 },
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig()
			mutate(&cfg)

			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
	}
}
```

- [ ] **Step 2: Run config tests and verify they fail**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/config'
```

Expected: FAIL because `Config` has no `DBMaxOpenConns`, `DBMaxIdleConns`, `DBConnMaxLifetimeSeconds`, or `DBConnMaxIdleTimeSeconds` fields.

- [ ] **Step 3: Add DB pool fields and validation**

In `apps/api/internal/config/config.go`, add these fields to `Config` after `DatabaseURL`:

```go
	DBMaxOpenConns             int    `env:"DB_MAX_OPEN_CONNS" envDefault:"70"`
	DBMaxIdleConns             int    `env:"DB_MAX_IDLE_CONNS" envDefault:"20"`
	DBConnMaxLifetimeSeconds   int    `env:"DB_CONN_MAX_LIFETIME_SECONDS" envDefault:"1800"`
	DBConnMaxIdleTimeSeconds   int    `env:"DB_CONN_MAX_IDLE_TIME_SECONDS" envDefault:"300"`
```

Add this call in `Validate`, immediately after the `DATABASE_URL` empty check:

```go
	if err := validateDatabasePoolConfig(*c); err != nil {
		return err
	}
```

Add this helper below `Validate`:

```go
func validateDatabasePoolConfig(c Config) error {
	if c.DBMaxOpenConns <= 0 {
		return errors.New("DB_MAX_OPEN_CONNS must be positive")
	}
	if c.DBMaxIdleConns < 0 {
		return errors.New("DB_MAX_IDLE_CONNS must be non-negative")
	}
	if c.DBMaxIdleConns > c.DBMaxOpenConns {
		return errors.New("DB_MAX_IDLE_CONNS must be less than or equal to DB_MAX_OPEN_CONNS")
	}
	if c.DBConnMaxLifetimeSeconds < 0 {
		return errors.New("DB_CONN_MAX_LIFETIME_SECONDS must be non-negative")
	}
	if c.DBConnMaxIdleTimeSeconds < 0 {
		return errors.New("DB_CONN_MAX_IDLE_TIME_SECONDS must be non-negative")
	}
	return nil
}
```

In `apps/api/internal/config/config_test_helpers_test.go`, add these fields to `validConfig()` after `DatabaseURL`:

```go
		DBMaxOpenConns:             70,
		DBMaxIdleConns:             20,
		DBConnMaxLifetimeSeconds:   1800,
		DBConnMaxIdleTimeSeconds:   300,
```

- [ ] **Step 4: Run config tests and verify they pass**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/config'
```

Expected: PASS.

- [ ] **Step 5: Commit config work**

Run:

```bash
rtk git add apps/api/internal/config/config.go apps/api/internal/config/config_test.go apps/api/internal/config/config_test_helpers_test.go
rtk git commit -m "feat: add database pool config"
```

Expected: one commit containing only config fields and config tests.

---

### Task 2: Apply DB Pool Settings in the Database Package

**Files:**
- Modify: `apps/api/internal/platform/database/database.go`
- Modify: `apps/api/internal/platform/database/database_test.go`
- Modify: `apps/api/cmd/seed/main.go`

- [ ] **Step 1: Write database pool validation and apply tests**

In `apps/api/internal/platform/database/database_test.go`, update `TestConfigValidateAcceptsPostgresURL` to include pool fields:

```go
func TestConfigValidateAcceptsPostgresURL(t *testing.T) {
	cfg := Config{
		URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
		MaxOpenConns:    70,
		MaxIdleConns:    20,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}
```

Add `time` to the import list. Then append:

```go
func TestConfigValidateRejectsInvalidPoolSettings(t *testing.T) {
	tests := map[string]Config{
		"non-positive max open": {
			URL:          "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns: 0,
			MaxIdleConns: 0,
		},
		"negative max idle": {
			URL:          "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns: 10,
			MaxIdleConns: -1,
		},
		"idle greater than open": {
			URL:          "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns: 10,
			MaxIdleConns: 11,
		},
		"negative lifetime": {
			URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxLifetime: -time.Second,
		},
		"negative idle time": {
			URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxIdleTime: -time.Second,
		},
	}

	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
	}
}

func TestApplyPoolSettingsConfiguresDatabase(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	mock.ExpectClose()

	cfg := Config{
		URL:             "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable",
		MaxOpenConns:    7,
		MaxIdleConns:    3,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}

	applyPoolSettings(db, cfg)

	if got := db.Stats().MaxOpenConnections; got != 7 {
		t.Fatalf("MaxOpenConnections = %d, want 7", got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestHandleStatsReturnsDatabaseStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	mock.ExpectClose()
	db.SetMaxOpenConns(9)

	handle := &Handle{DB: db}
	if got := handle.Stats().MaxOpenConnections; got != 9 {
		t.Fatalf("Stats().MaxOpenConnections = %d, want 9", got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
```

- [ ] **Step 2: Run database tests and verify they fail**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/platform/database'
```

Expected: FAIL because `Config` does not have pool fields, `applyPoolSettings` does not exist, and `Handle.Stats` does not exist.

- [ ] **Step 3: Implement database pool fields, validation, application, and stats**

In `apps/api/internal/platform/database/database.go`, add `time` to imports and change `Config` to:

```go
type Config struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}
```

Replace `Validate` with:

```go
func (c Config) Validate() error {
	if strings.TrimSpace(c.URL) == "" {
		return errors.New("database url must not be empty")
	}
	if c.MaxOpenConns <= 0 {
		return errors.New("database max open connections must be positive")
	}
	if c.MaxIdleConns < 0 {
		return errors.New("database max idle connections must be non-negative")
	}
	if c.MaxIdleConns > c.MaxOpenConns {
		return errors.New("database max idle connections must be less than or equal to max open connections")
	}
	if c.ConnMaxLifetime < 0 {
		return errors.New("database connection max lifetime must be non-negative")
	}
	if c.ConnMaxIdleTime < 0 {
		return errors.New("database connection max idle time must be non-negative")
	}
	return nil
}
```

Add this helper:

```go
func applyPoolSettings(db *sql.DB, cfg Config) {
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
}
```

Call it in `Open`, immediately after `sql.Open` succeeds and before `PingContext`:

```go
	applyPoolSettings(db, cfg)
```

Add this method on `Handle`:

```go
func (h *Handle) Stats() sql.DBStats {
	if h == nil || h.DB == nil {
		return sql.DBStats{}
	}
	return h.DB.Stats()
}
```

In `apps/api/cmd/seed/main.go`, import `time` and change the database open call to:

```go
	handle, err := database.Open(ctx, database.Config{
		URL:             cfg.DatabaseURL,
		MaxOpenConns:    4,
		MaxIdleConns:    2,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	})
```

- [ ] **Step 4: Run database tests and verify they pass**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/platform/database'
```

Expected: PASS.

- [ ] **Step 5: Commit database package work**

Run:

```bash
rtk git add apps/api/internal/platform/database/database.go apps/api/internal/platform/database/database_test.go apps/api/cmd/seed/main.go
rtk git commit -m "feat: apply database pool limits"
```

Expected: one commit containing DB pool application and seed command compatibility.

---

### Task 3: Wire DB Pool Config Through App Composition and Add Local DB Stats Route

**Files:**
- Modify: `apps/api/internal/app/app.go`
- Modify: `apps/api/internal/app/app_test.go`
- Modify: `apps/api/internal/app/app_composition.go`
- Modify: `apps/api/internal/app/app_composition_test.go`
- Modify: `apps/api/internal/app/app_composition_helpers_test.go`

- [ ] **Step 1: Write router tests for local-only DB stats**

In `apps/api/internal/app/app_test.go`, add imports for `database/sql`, `encoding/json`, and `time`.

Append:

```go
func TestRouterMountsDBStatsInLocalEnv(t *testing.T) {
	cfg := testConfig()
	cfg.Env = "local"
	router := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), WithDBStats(func() sql.DBStats {
		return sql.DBStats{
			MaxOpenConnections: 70,
			OpenConnections:    8,
			InUse:              5,
			Idle:               3,
			WaitCount:          12,
			WaitDuration:       34 * time.Millisecond,
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/debug/dbstats", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var stats sql.DBStats
	if err := json.NewDecoder(rec.Body).Decode(&stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.MaxOpenConnections != 70 || stats.OpenConnections != 8 || stats.InUse != 5 || stats.Idle != 3 || stats.WaitCount != 12 {
		t.Fatalf("stats = %+v, want configured values", stats)
	}
	if stats.WaitDuration != 34*time.Millisecond {
		t.Fatalf("WaitDuration = %s, want 34ms", stats.WaitDuration)
	}
}

func TestRouterDoesNotMountDBStatsOutsideLocalEnv(t *testing.T) {
	cfg := testConfig()
	cfg.Env = "test"
	router := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), WithDBStats(func() sql.DBStats {
		return sql.DBStats{MaxOpenConnections: 70}
	}))

	req := httptest.NewRequest(http.MethodGet, "/debug/dbstats", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
```

- [ ] **Step 2: Write composition test for pool config propagation**

In `apps/api/internal/app/app_composition_test.go`, add imports for `time` and `github.com/binhhieutu/panda-meet/apps/api/internal/platform/database` if not already present in the file after merging imports.

Append:

```go
func TestComposeAppPassesDatabasePoolConfig(t *testing.T) {
	cfg := testCompositionConfig()
	cfg.DBMaxOpenConns = 44
	cfg.DBMaxIdleConns = 12
	cfg.DBConnMaxLifetimeSeconds = 600
	cfg.DBConnMaxIdleTimeSeconds = 90
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	var got database.Config

	router, cleanup, err := composeApp(context.Background(), cfg, testLogger(), runtimeDeps{
		openDatabase: func(_ context.Context, cfg database.Config) (appDatabase, error) {
			got = cfg
			return fakeDB, nil
		},
	})
	if err != nil {
		t.Fatalf("composeApp() error = %v", err)
	}
	defer func() {
		if err := cleanup(); err != nil {
			t.Fatalf("cleanup() error = %v", err)
		}
	}()
	if router == nil {
		t.Fatal("router is nil")
	}
	if got.URL != cfg.DatabaseURL {
		t.Fatalf("database URL = %q, want %q", got.URL, cfg.DatabaseURL)
	}
	if got.MaxOpenConns != 44 {
		t.Fatalf("MaxOpenConns = %d, want 44", got.MaxOpenConns)
	}
	if got.MaxIdleConns != 12 {
		t.Fatalf("MaxIdleConns = %d, want 12", got.MaxIdleConns)
	}
	if got.ConnMaxLifetime != 600*time.Second {
		t.Fatalf("ConnMaxLifetime = %s, want 10m0s", got.ConnMaxLifetime)
	}
	if got.ConnMaxIdleTime != 90*time.Second {
		t.Fatalf("ConnMaxIdleTime = %s, want 1m30s", got.ConnMaxIdleTime)
	}
}
```

- [ ] **Step 3: Run app tests and verify they fail**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/app'
```

Expected: FAIL because `WithDBStats` is undefined, `appDatabase` has no stats support, and `composeApp` still passes only the DB URL.

- [ ] **Step 4: Implement local-only DB stats routing**

In `apps/api/internal/app/app.go`, add imports:

```go
	"database/sql"
	"encoding/json"
```

Add this field to `routerDeps`:

```go
	dbStats func() sql.DBStats
```

Add this router option after `WithWSHandler`:

```go
// WithDBStats mounts local database pool stats when APP_ENV is local.
func WithDBStats(stats func() sql.DBStats) RouterOption {
	return func(deps *routerDeps) {
		deps.dbStats = stats
	}
}
```

In `NewRouter`, after `/readyz`, mount the local-only route:

```go
	if cfg.Env == "local" && deps.dbStats != nil {
		mux.HandleFunc("GET /debug/dbstats", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(deps.dbStats()); err != nil {
				http.Error(w, "encode db stats", http.StatusInternalServerError)
			}
		})
	}
```

- [ ] **Step 5: Implement app database stats and pool config propagation**

In `apps/api/internal/app/app_composition.go`, add `database/sql` to imports.

Change `appDatabase` to:

```go
type appDatabase interface {
	authClient() authEntClient
	Stats() sql.DBStats
	Close() error
}
```

Before opening the database in `composeApp`, build the pool config:

```go
	dbConfig := database.Config{
		URL:             cfg.DatabaseURL,
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxLifetime: time.Duration(cfg.DBConnMaxLifetimeSeconds) * time.Second,
		ConnMaxIdleTime: time.Duration(cfg.DBConnMaxIdleTimeSeconds) * time.Second,
	}
	db, err := deps.openDatabase(ctx, dbConfig)
```

Replace the existing `deps.openDatabase(ctx, database.Config{URL: cfg.DatabaseURL})` call with the block above.

After opening the database successfully, log the effective pool config:

```go
	logger.Info("database pool configured",
		slog.Int("max_open_conns", dbConfig.MaxOpenConns),
		slog.Int("max_idle_conns", dbConfig.MaxIdleConns),
		slog.Duration("conn_max_lifetime", dbConfig.ConnMaxLifetime),
		slog.Duration("conn_max_idle_time", dbConfig.ConnMaxIdleTime),
	)
```

Before returning `NewRouter`, build router options in a slice:

```go
	routerOptions := []RouterOption{
		WithAuthHandler(authHandler),
		WithAuthRPCHandler(authRPCPath, authRPCHandler),
		WithRPCHandler(memberRPCPath, memberRPCHandler),
		WithRPCHandler(roomRPCPath, roomRPCHandler),
		WithRPCHandler(chat.rpcPath, chat.rpcHandler),
		withWSHandler(chat.wsPath, chat.wsHandler),
		WithRPCHandler(callRPCPath, callRPCHandler),
		WithRPCHandler(recordingRPCPath, recordingRPCHandler),
	}
	if cfg.Env == "local" {
		routerOptions = append(routerOptions, WithDBStats(db.Stats))
	}
	return NewRouter(cfg, logger, routerOptions...), cleanup, nil
```

Replace the existing direct `return NewRouter(...), cleanup, nil` block with this slice-based return.

Add this method to `entDatabase`:

```go
func (d *entDatabase) Stats() sql.DBStats {
	if d == nil || d.handle == nil {
		return sql.DBStats{}
	}
	return d.handle.Stats()
}
```

- [ ] **Step 6: Update fake app database stats support**

In `apps/api/internal/app/app_composition_helpers_test.go`, add `database/sql` to imports.

Add a stats field to `fakeAppDatabase`:

```go
	stats      sql.DBStats
```

Add this method:

```go
func (d *fakeAppDatabase) Stats() sql.DBStats {
	return d.stats
}
```

- [ ] **Step 7: Run app tests and verify they pass**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/app'
```

Expected: PASS.

- [ ] **Step 8: Commit app wiring and stats route**

Run:

```bash
rtk git add apps/api/internal/app/app.go apps/api/internal/app/app_test.go apps/api/internal/app/app_composition.go apps/api/internal/app/app_composition_test.go apps/api/internal/app/app_composition_helpers_test.go
rtk git commit -m "feat: expose local database pool stats"
```

Expected: one commit containing app config propagation and local-only DB stats route.

---

### Task 4: Add Hot Read-Path Indexes and Migration

**Files:**
- Modify: `apps/api/ent/schema/room.go`
- Modify: `apps/api/ent/schema/roommember.go`
- Create: `apps/api/ent/migrate/migrations/202606250001_room_read_indexes.sql`
- Modify: `apps/api/ent/migrate/migrations/atlas.sum`
- Modify: `apps/api/internal/platform/database/migrations_test.go`

- [ ] **Step 1: Write migration coverage test for read-path indexes**

In `apps/api/internal/platform/database/migrations_test.go`, add this constant after `initMigrationFile`:

```go
const roomReadIndexesMigrationFile = "202606250001_room_read_indexes.sql"
```

Append this test after `TestInitialMigrationDefinesGeneratedIndexesAndUniques`:

```go
func TestRoomReadIndexesMigrationDefinesHotPathIndexes(t *testing.T) {
	sql := normalizeSQL(readMigrationFile(t, roomReadIndexesMigrationFile))

	for _, fragment := range []string{
		"CREATE INDEX room_members_user_id_room_id ON room_members (user_id, room_id)",
		"CREATE INDEX rooms_workspace_id_created_at_id ON rooms (workspace_id, created_at, id)",
	} {
		requireSQLFragment(t, sql, fragment)
	}
}
```

- [ ] **Step 2: Run migration tests and verify they fail**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/platform/database -run TestRoomReadIndexesMigrationDefinesHotPathIndexes'
```

Expected: FAIL because `202606250001_room_read_indexes.sql` does not exist.

- [ ] **Step 3: Add Ent schema indexes**

In `apps/api/ent/schema/room.go`, add this import:

```go
	"entgo.io/ent/schema/index"
```

Add this method after `Annotations`:

```go
func (Room) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "created_at", "id"),
	}
}
```

In `apps/api/ent/schema/roommember.go`, update `Indexes` to:

```go
func (RoomMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("room_id", "user_id").Unique(),
		index.Fields("user_id", "room_id"),
	}
}
```

- [ ] **Step 4: Add SQL migration**

Create `apps/api/ent/migrate/migrations/202606250001_room_read_indexes.sql`:

```sql
CREATE INDEX room_members_user_id_room_id ON room_members (user_id, room_id);
CREATE INDEX rooms_workspace_id_created_at_id ON rooms (workspace_id, created_at, id);
```

- [ ] **Step 5: Update Atlas migration checksum**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go run ariga.io/atlas/cmd/atlas migrate hash --dir file://ent/migrate/migrations'
```

Expected: `apps/api/ent/migrate/migrations/atlas.sum` updates and includes `202606250001_room_read_indexes.sql`.

- [ ] **Step 6: Run migration and schema tests**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/platform/database'
```

Expected: PASS, including Atlas checksum validation and Ent external schema check.

- [ ] **Step 7: Commit index and migration work**

Run:

```bash
rtk git add apps/api/ent/schema/room.go apps/api/ent/schema/roommember.go apps/api/ent/migrate/migrations/202606250001_room_read_indexes.sql apps/api/ent/migrate/migrations/atlas.sum apps/api/internal/platform/database/migrations_test.go
rtk git commit -m "perf: add room read indexes"
```

Expected: one commit containing Ent schema index declarations, migration, checksum, and tests.

---

### Task 5: Add DB Stats to Stress Harness and Runtime Defaults

**Files:**
- Modify: `.codex/qa/ceiling-harness.js`
- Modify: `docker-compose.panda.yml`

- [ ] **Step 1: Add explicit pool env to Docker Compose**

In `docker-compose.panda.yml`, add these environment values under `panda-api.environment`, after `DATABASE_URL`:

```yaml
      DB_MAX_OPEN_CONNS: 70
      DB_MAX_IDLE_CONNS: 20
      DB_CONN_MAX_LIFETIME_SECONDS: 1800
      DB_CONN_MAX_IDLE_TIME_SECONDS: 300
```

- [ ] **Step 2: Add dbstats capture to the stress harness**

In `.codex/qa/ceiling-harness.js`, add this helper before `snapshot`:

```js
function dbStatsSnapshot() {
  const raw = sh("bash", ["-lc", "curl -fsS --max-time 3 http://127.0.0.1:8080/debug/dbstats 2>/dev/null || true"]);
  if (!raw || raw.startsWith("ERR")) return { ok: false, raw };
  try {
    return { ok: true, data: JSON.parse(raw) };
  } catch (err) {
    return { ok: false, raw, error: String((err && err.message) || err) };
  }
}
```

In `snapshot(label)`, add `const dbStats = dbStatsSnapshot();` after `health`, and include `dbStats` in the returned object:

```js
  const dbStats = dbStatsSnapshot();
  return { label, at: new Date().toISOString(), apiPs, dockerStats, pgActivity, health, dbStats };
```

- [ ] **Step 3: Run JS syntax check**

Run:

```bash
rtk proxy sh -lc '/Users/mihi/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --check .codex/qa/ceiling-harness.js'
```

Expected: PASS with no syntax errors.

- [ ] **Step 4: Commit harness and runtime default work**

Run:

```bash
rtk git add .codex/qa/ceiling-harness.js docker-compose.panda.yml
rtk git commit -m "test: capture database pool stats in stress harness"
```

Expected: one commit containing only stress harness telemetry and Compose pool env.

---

### Task 6: Full Verification and Stress Rerun

**Files:**
- No source edits unless a verification failure identifies a concrete bug.
- Generated reports under `.codex/qa/`.

- [ ] **Step 1: Run focused Go package tests**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./internal/config ./internal/platform/database ./internal/app'
```

Expected: PASS.

- [ ] **Step 2: Run full API Go test suite**

Run:

```bash
rtk proxy sh -lc 'cd apps/api && go test -count=1 ./...'
```

Expected: PASS.

- [ ] **Step 3: Restart local API with the new binary and defaults**

If using the existing screen session, stop the old API process and restart with the current repo runtime command. The environment can rely on config defaults, but include explicit values for clarity:

```bash
rtk proxy sh -lc 'screen -S panda-meet-api -X stuff $'\''\003'\'' || true'
rtk proxy sh -lc 'screen -S panda-meet-api -X stuff "DB_MAX_OPEN_CONNS=70 DB_MAX_IDLE_CONNS=20 DB_CONN_MAX_LIFETIME_SECONDS=1800 DB_CONN_MAX_IDLE_TIME_SECONDS=300 ./.codex/run/panda-api\n"'
```

Expected: API listens on `:8080`.

- [ ] **Step 4: Verify health and local dbstats**

Run:

```bash
rtk curl -fsS http://127.0.0.1:8080/readyz
rtk curl -fsS http://127.0.0.1:8080/healthz
rtk curl -fsS http://127.0.0.1:8080/debug/dbstats
```

Expected:

- `/readyz` prints `ready`.
- `/healthz` prints `ok`.
- `/debug/dbstats` returns JSON containing `"MaxOpenConnections":70`.

- [ ] **Step 5: Capture Postgres connection-exhaustion baseline count**

Run:

```bash
rtk proxy sh -lc 'docker compose -f docker-compose.panda.yml -f docker-compose.codex-local.yml logs --since=30m postgres | rg -c "sorry, too many clients already" || true'
```

Expected: record the integer as `before_too_many_clients_count`.

- [ ] **Step 6: Rerun read ceiling stress with the acceptance levels**

Run:

```bash
rtk proxy sh -lc 'CEILING_MODE=read-only CEILING_READ_LEVELS=100,107,108,125,150,200 /Users/mihi/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node .codex/qa/ceiling-harness.js'
```

Expected:

- `read-rpc-c108` has zero HTTP 500 failures from Postgres connection exhaustion.
- Report path is printed as `REPORT /Users/mihi/workground/panda-meet/.codex/qa/ceiling-...-report.json`.
- Report snapshots include `dbStats.ok: true` and DB pool fields.

- [ ] **Step 7: Capture Postgres connection-exhaustion count after stress**

Run:

```bash
rtk proxy sh -lc 'docker compose -f docker-compose.panda.yml -f docker-compose.codex-local.yml logs --since=30m postgres | rg -c "sorry, too many clients already" || true'
```

Expected: count is equal to `before_too_many_clients_count`; no new `sorry, too many clients already` entries were produced during the rerun.

- [ ] **Step 8: Inspect stress report for backpressure**

Run this from the repo root; it automatically reads the newest ceiling report:

```bash
rtk proxy sh -lc 'export REPORT_JSON=$(ls -t .codex/qa/ceiling-*-report.json | head -1); /Users/mihi/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node -e '"'"'const fs=require("fs"); const p=process.env.REPORT_JSON; const r=JSON.parse(fs.readFileSync(p,"utf8")); console.log(JSON.stringify({report:p, status:r.status, stop:r.stop, phases:r.phases, lastDbStats:r.snapshots.at(-1).dbStats}, null, 2));'"'"''
```

Expected: output shows no 500s at `read-rpc-c108`. Higher levels may show increased latency, pool wait, or controlled request timeout; any failure should include db stats evidence rather than Postgres connection rejection.

- [ ] **Step 9: Commit verification artifacts only if useful**

If the final stress report is useful to keep, stage only that report:

```bash
rtk proxy sh -lc 'REPORT_JSON=$(ls -t .codex/qa/ceiling-*-report.json | head -1); git add "$REPORT_JSON"; git commit -m "test: record db pool stress verification"'
```

Expected: commit is optional. Skip this step if `.codex/qa` remains an untracked local artifact area for this repo.

---

## Final Acceptance Checklist

- [ ] Config env defaults parse and validate.
- [ ] `database/sql` pool is capped before DB ping.
- [ ] App composition passes pool settings from env to `database.Open`.
- [ ] `/debug/dbstats` exists only in `APP_ENV=local`.
- [ ] Room read-path indexes are declared in Ent schema and migration SQL.
- [ ] Atlas checksum validates.
- [ ] `go test -count=1 ./...` passes under `apps/api`.
- [ ] Rerun stress shows no new Postgres `sorry, too many clients already`.
- [ ] `read-rpc-c108` no longer fails with connection-exhaustion HTTP 500.
