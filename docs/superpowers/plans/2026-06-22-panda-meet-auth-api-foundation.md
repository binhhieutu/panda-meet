# Panda Meet Auth API Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the first application module on top of the reusable Go backend skeleton: email/password login, refresh-token rotation, logout, and current-user lookup using Ent/PostgreSQL-backed repositories and small HTTP JSON endpoints.

**Architecture:** Keep transport thin in `internal/modules/auth/handler.go`, business rules in `service.go`, and Ent persistence behind `repository.go`. This phase intentionally uses HTTP JSON endpoints before ConnectRPC codegen so the MVP can be exercised immediately; later ConnectRPC handlers can wrap the same service interfaces.

**Scope:** Backend only. No React UI, WebSocket, LiveKit, rooms, or chat behavior in this phase.

---

## Task 1: Auth Service And Repository

**Files:**

- Create: `apps/api/internal/modules/auth/types.go`
- Create: `apps/api/internal/modules/auth/service.go`
- Create: `apps/api/internal/modules/auth/service_test.go`
- Create: `apps/api/internal/modules/auth/repository.go`

- [ ] Write tests first for successful login, invalid password, inactive/missing user, refresh token rotation, and logout revocation.
- [ ] Define narrow repository interfaces for user lookup and refresh-token persistence.
- [ ] Implement service methods: `Login`, `Refresh`, `Logout`, `Me`.
- [ ] Hash refresh tokens before storage; never store raw refresh tokens.
- [ ] Return JWT access tokens from existing `platform/auth.TokenMaker`.
- [ ] Keep errors typed enough for HTTP mapping.
- [ ] Run `go test -count=1 ./internal/modules/auth`.
- [ ] Commit with message `feat: add auth service`.

## Task 2: Ent Auth Repository

**Files:**

- Create: `apps/api/internal/modules/auth/ent_repository.go`
- Create: `apps/api/internal/modules/auth/ent_repository_test.go`

- [ ] Add Ent-backed repository implementation for users and refresh tokens.
- [ ] Query users by workspace/email.
- [ ] Create, rotate, and revoke refresh-token rows.
- [ ] Add tests with `sqlmock` or Ent test helpers where practical without Docker; keep live Postgres tests out of this phase.
- [ ] Run `go test -count=1 ./internal/modules/auth`.
- [ ] Commit with message `feat: add auth ent repository`.

## Task 3: HTTP Auth Handlers

**Files:**

- Create: `apps/api/internal/modules/auth/handler.go`
- Create: `apps/api/internal/modules/auth/handler_test.go`
- Modify: `apps/api/internal/app/app.go`

- [ ] Add JSON endpoints:
  - `POST /api/auth/login`
  - `POST /api/auth/refresh`
  - `POST /api/auth/logout`
  - `GET /api/auth/me`
- [ ] Use bearer access token for `Me`.
- [ ] Return refresh token in JSON for local/demo simplicity in this phase; document that httpOnly cookies are preferred for the web app phase.
- [ ] Map auth errors to stable HTTP status codes and JSON error bodies.
- [ ] Wire handlers in `app.NewRouter` without opening the DB in tests.
- [ ] Run `go test -count=1 ./internal/modules/auth ./internal/app`.
- [ ] Commit with message `feat: add auth http endpoints`.

## Task 4: App Composition And Smoke Script

**Files:**

- Modify: `apps/api/internal/app/app.go`
- Modify: `apps/api/cmd/api/main.go` if needed.
- Modify: `scripts/panda-smoke.ps1`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] Open database in app composition when API starts.
- [ ] Construct `TokenMaker`, auth repository, auth service, and auth handlers.
- [ ] Extend smoke script with login using seeded demo user when `PANDA_SMOKE_AUTH=1`.
- [ ] Document required env vars and local auth smoke flow.
- [ ] Run `go test -count=1 ./...` and `go vet ./...`.
- [ ] Commit with message `feat: wire auth api runtime`.

## Final Verification

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./...; go vet ./...; go mod tidy -diff'
rtk git diff --check
rtk git status --short --branch
```

Expected:

- All Go tests pass.
- `go vet` passes.
- Module files are tidy.
- Working tree is clean.

Docker/Postgres runtime smoke remains optional until Docker is available on PATH.
