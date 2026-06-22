# Panda Meet Foundation Runbook

## Local API

This shell currently does not have `go` on `PATH`. Use the portable Go toolchain by prepending `C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin` before running API commands.

Run tests:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./...'
```

Run the API directly:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; $env:APP_ENV="local"; $env:HTTP_ADDR=":8080"; $env:PUBLIC_URL="http://127.0.0.1:8080"; $env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"; $env:REDIS_URL="redis://localhost:6380/0"; $env:JWT_SECRET="local-dev-secret-change-me-32-chars"; Set-Location apps/api; go run ./cmd/api'
```

Smoke test:

```powershell
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

The smoke script defaults to `http://127.0.0.1:8080`. Set `PANDA_API_URL` to point it at a different local API address.

## Docker Foundation

This shell currently does not have `docker` or `make` on `PATH`, so the direct `rtk docker ...` and Makefile commands require those tools to be installed or exposed first.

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

OpenObserve credentials:

- Email: `admin@panda.local`
- Password: `PandaMeet123!`

## Current Slice

This slice proves the reusable backend skeleton can boot, validate config, expose `/healthz` and `/readyz`, hash passwords, issue JWT access tokens, attach request IDs, and fit into a loopback-bound local Compose foundation with PostgreSQL, Redis, and OpenObserve. It intentionally stops at the foundation layer and does not add database migrations, ConnectRPC, LiveKit, MinIO, or a web app.
