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
rtk powershell -NoProfile -Command '$env:APP_ENV="local"; $env:HTTP_ADDR=":8080"; $env:PUBLIC_URL="http://127.0.0.1:8080"; $env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"; $env:REDIS_URL="redis://localhost:6380/0"; $env:JWT_SECRET="local-dev-secret-change-me-32-chars"; $env:LIVEKIT_URL="ws://127.0.0.1:7880"; $env:LIVEKIT_API_KEY="devkey"; $env:LIVEKIT_API_SECRET="devsecretdevsecretdevsecret12"; $env:LIVEKIT_TOKEN_TTL_SECONDS="3600"; Set-Location apps/api; go run ./cmd/api'
```

Required API environment variables:

- `APP_ENV`: defaults to `local`.
- `HTTP_ADDR`: API listen address, for example `:8080`.
- `PUBLIC_URL`: external API URL used by services that need an absolute base URL.
- `DATABASE_URL`: PostgreSQL connection string.
- `REDIS_URL`: Redis connection string.
- `JWT_SECRET`: signing secret for auth access tokens; must be at least 32 characters.
- `LIVEKIT_URL`: LiveKit WebSocket URL used in issued join payloads, for example `ws://127.0.0.1:7880`.
- `LIVEKIT_API_KEY`: LiveKit API key used to sign join tokens.
- `LIVEKIT_API_SECRET`: LiveKit API secret used to sign join tokens.
- `LIVEKIT_TOKEN_TTL_SECONDS`: positive token lifetime in seconds; defaults to `3600`.

LiveKit local URLs:

- The API returns `ws://127.0.0.1:7880` in join payloads so local clients on the same host can connect to LiveKit.
- Containers can reach LiveKit on the Compose network at `ws://livekit:7880`; use that value for server-side egress or automation clients that run inside Compose.

Smoke test:

```powershell
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

The smoke script defaults to `http://127.0.0.1:8080`. Set `PANDA_API_URL` to point it at a different local API address.

Auth smoke is optional because it requires the database schema and demo seed data. After migrations are applied and demo data is seeded, enable it with:

```powershell
$env:PANDA_SMOKE_AUTH="1"
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

The auth smoke logs in to workspace `11111111-1111-4111-8111-111111111111` as `alice@panda.test` with password `PandaMeet123!`, uses the RPC login access token to list seeded workspace members through ConnectRPC, creates a Bob/Charlie group room, lists rooms through ConnectRPC, starts a group call for Alice, verifies the returned call and LiveKit join payload, rejoins the same call with the same bearer token, ends the call, verifies the ended status, verifies `/api/auth/me` with the JSON auth token, refreshes the JSON session, and logs out.

## Proto And ConnectRPC

Generate typed Go contracts:

```powershell
rtk make panda-proto
```

The `panda-proto` target runs Buf from `apps/api`. The `buf.gen.yaml` `out: gen` setting is intentional in that working directory, so generated code is written to `apps/api/gen`.

The AuthService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.AuthService/Login
POST /panda.meet.v1.AuthService/RefreshToken
POST /panda.meet.v1.AuthService/Logout
POST /panda.meet.v1.AuthService/Me
```

The MemberService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.MemberService/ListMembers
```

The RoomService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.RoomService/ListRooms
POST /panda.meet.v1.RoomService/CreateDirectRoom
POST /panda.meet.v1.RoomService/CreateGroupRoom
POST /panda.meet.v1.RoomService/GetRoom
```

The CallService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.CallService/StartDirectCall
POST /panda.meet.v1.CallService/StartGroupCall
POST /panda.meet.v1.CallService/JoinCall
POST /panda.meet.v1.CallService/EndCall
```

The existing `/api/auth/*` JSON endpoints remain available during the MVP build so simple smoke scripts and the first web demo can use either path.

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
- LiveKit API/WebSocket: `ws://127.0.0.1:7880`
- LiveKit ICE/TCP: `127.0.0.1:7881`
- LiveKit TURN/UDP: `127.0.0.1:3478/udp`
- LiveKit ICE/UDP range: `127.0.0.1:50000-50100/udp`
- PostgreSQL host port: `127.0.0.1:5433`
- Redis host port: `127.0.0.1:6380`
- OpenObserve: `http://127.0.0.1:5080`

LiveKit uses the pinned image `livekit/livekit-server:v1.13.1` and loads `configs/livekit/livekit.local.yaml`. That local config uses Redis at `redis:6379`, API key `devkey`, API secret `devsecretdevsecretdevsecret12`, `LIVEKIT_URL=ws://127.0.0.1:7880` for client join payloads, and `LIVEKIT_TOKEN_TTL_SECONDS=3600` in `panda-api`.

The local LiveKit config sets `rtc.node_ip: 127.0.0.1` and enables loopback candidates so a browser on the same host receives host-reachable ICE candidates through the loopback port mappings. For LAN devices, remote demos, or production, replace this with the server's reachable LAN/public IP or DNS/TLS setup instead of loopback.

Embedded TURN is enabled for local design/dev with TURN/UDP on port `3478`. TURN/TLS is not configured in the local file and is not fully validated on loopback because reliable TURN/TLS requires a real domain and trusted certificate.

Production self-hosted LiveKit should use a reviewed config file with a real domain, trusted TLS, and firewall rules for API/WebSocket `7880`, ICE/TCP `7881`, either an ICE/UDP range or UDP mux `7882`, TURN/UDP `3478`, and TURN/TLS on `443` or `5349` depending on the load balancer and domain setup.

OpenObserve uses the pinned image `public.ecr.aws/zinclabs/openobserve:v0.90.3`.

Local-only OpenObserve development credentials:

Replace these values for any shared, remote, or non-local environment; do not reuse them outside local development.

- Email: `admin@panda.local`
- Password: `PandaMeet123!`

## Database Migrations

Committed migration SQL is available at `apps/api/ent/migrate/migrations/202606220001_init.sql`, and Atlas configuration is present for the API schema. There is currently no app migration-runner command such as `cmd/migrate`.

Before running `panda-seed` or auth smoke, apply the committed migration with Atlas or psql against the local PostgreSQL database. Do not run the auth smoke against a database that has not had this migration applied.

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

This slice proves the reusable backend skeleton can boot, validate config, expose `/healthz` and `/readyz`, hash passwords, issue JWT access tokens, attach request IDs, define Ent/PostgreSQL migrations, open an Ent-backed database handle, seed demo workspace/users, generate typed Proto/ConnectRPC contracts, mount AuthService, MemberService, RoomService, and CallService through ConnectRPC, create/list rooms through the smoke flow, issue LiveKit join tokens for call-control smoke coverage, and run a local self-hosted LiveKit/TURN runtime. MinIO and the web app come in later slices.
