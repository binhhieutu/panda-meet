# Panda Meet

Panda Meet is a personal portfolio project built from a reusable Go backend skeleton. The skeleton is designed as a modular monolith first, so future personal projects can reuse the same production-minded foundation without starting from a blank repository.

Panda Meet is the first product on top of that skeleton: a small workspace calling app with email/password login, room chat, realtime WebSocket events, 1-1 and group calls through LiveKit, and optional recording through LiveKit Egress plus MinIO.

## Stack

- Go modular monolith API with `net/http`.
- ConnectRPC contracts generated from `proto/`.
- Ent ORM with PostgreSQL.
- Redis for realtime/runtime infrastructure.
- Gorilla WebSocket for chat realtime.
- Self-hosted LiveKit with embedded TURN.
- LiveKit Egress with MinIO S3-compatible recording storage.
- OpenObserve in Docker Compose for local observability.
- React/Vite demo app under `apps/web`.

## Repository Layout

```text
apps/api        Go backend service
apps/web        React/Vite demo client
configs         Local LiveKit and Egress config
docs            Design notes, plans, and runbook
proto           Shared ConnectRPC API contracts
scripts         Smoke and MVP verification scripts
```

## Local Verification

Run the MVP verifier from the repository root:

```powershell
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify-mvp.ps1
```

The verifier runs backend tests, `go vet`, Go module tidiness, YAML parsing when Python/PyYAML is available, PowerShell parser checks, the React/Vite production build, Docker Compose validation when Docker is available, and `git diff --check`.

## Local Demo

Start the foundation stack:

```powershell
rtk make panda-compose-up
```

Apply all committed PostgreSQL migrations in order, seed demo users, then run the API:

```powershell
rtk make panda-db-migrate
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"
$env:PANDA_ALLOW_DEMO_SEED="1"
rtk make panda-seed
rtk make panda-api-run
```

Run the web app:

```powershell
rtk make panda-web-install
rtk make panda-web-dev
```

Open `http://127.0.0.1:5173` and sign in with:

```text
Workspace: 11111111-1111-4111-8111-111111111111
Email: alice@panda.test
Password: PandaMeet123!
```

See `docs/panda-meet/foundation-runbook.md` for full environment variables, smoke tests, LiveKit/TURN notes, recording notes, and production hardening guidance.
