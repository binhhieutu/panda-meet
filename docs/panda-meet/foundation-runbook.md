# Panda Meet Foundation Runbook

## Prerequisites

- Go 1.26 installed and available on `PATH`.
- Docker installed with the Compose plugin and a running Docker daemon.
- PowerShell on Windows for the local smoke script.
- Optional: `make` installed if using the Makefile convenience targets.

## Local API

Run tests:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test -count=1 ./..."
```

Run the API directly:

```powershell
rtk powershell -NoProfile -Command '$env:APP_ENV="local"; $env:HTTP_ADDR=":8080"; $env:PUBLIC_URL="http://127.0.0.1:8080"; $env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"; $env:REDIS_URL="redis://localhost:6380/0"; $env:JWT_SECRET="local-dev-secret-change-me-32-chars"; Set-Location apps/api; go run ./cmd/api'
```

Smoke test:

```powershell
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

The smoke script defaults to `http://127.0.0.1:8080`. Set `PANDA_API_URL` to point it at a different local API address.

## Docker Foundation

Docker commands require a running Docker daemon and the Docker Compose plugin.

Validate Compose:

```powershell
rtk docker compose -f docker-compose.panda.yml config
```

The Makefile equivalent is:

```powershell
rtk make panda-compose-config
```

Start the foundation stack:

```powershell
rtk docker compose -f docker-compose.panda.yml up --build
```

The Compose stack binds service ports to loopback only (`127.0.0.1`):

- API: `http://127.0.0.1:8080`
- PostgreSQL host port: `127.0.0.1:5433`
- Redis host port: `127.0.0.1:6380`
- OpenObserve: `http://127.0.0.1:5080`

OpenObserve uses the pinned image `public.ecr.aws/zinclabs/openobserve:v0.90.3`.

Local-only OpenObserve development credentials:

Replace these values for any shared, remote, or non-local environment; do not reuse them outside local development.

- Email: `admin@panda.local`
- Password: `PandaMeet123!`

## Seed Demo Data

After migrations are applied, seed the demo workspace and users:

```powershell
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"
$env:PANDA_ALLOW_DEMO_SEED="1"
rtk make panda-seed
```

The seed command refuses to run unless `PANDA_ALLOW_DEMO_SEED=1` is set because it creates known local demo credentials.

Demo users:

- `alice@panda.test`
- `bob@panda.test`
- `charlie@panda.test`

Password: `PandaMeet123!`

## Current Slice

This slice proves the reusable backend skeleton can boot, validate config, expose `/healthz` and `/readyz`, hash passwords, issue JWT access tokens, attach request IDs, define Ent/PostgreSQL migrations, open an Ent-backed database handle, seed demo data, and fit into a loopback-bound local Compose foundation with PostgreSQL, Redis, and OpenObserve. It intentionally stops before ConnectRPC, LiveKit, MinIO, or a web app.
