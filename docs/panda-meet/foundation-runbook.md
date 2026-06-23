# Panda Meet Foundation Runbook

## Prerequisites

- Go 1.26 installed and available on `PATH`.
- Node.js and npm installed for the React/Vite demo app.
- Docker installed with the Compose plugin and a running Docker daemon.
- PowerShell on Windows for the local smoke script.
- Optional: `make` installed if using the Makefile convenience targets.

This repository is intentionally structured as a reusable Go backend skeleton first, with Panda Meet as the first product built on top of it. The backend keeps auth, workspace/member, room, chat, call, recording, realtime, and storage concerns in separate modules so future personal projects can reuse the same app composition, config, persistence, observability, and verification shape without inheriting Panda Meet-specific UI decisions.

## Local API

Run tests:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/api; go test -count=1 ./..."
```

Run the API directly:

```powershell
rtk powershell -NoProfile -Command '$env:APP_ENV="local"; $env:HTTP_ADDR=":8080"; $env:PUBLIC_URL="http://127.0.0.1:8080"; $env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"; $env:REDIS_URL="redis://localhost:6380/0"; $env:JWT_SECRET="local-dev-secret-change-me-32-chars"; $env:LIVEKIT_URL="ws://127.0.0.1:7880"; $env:LIVEKIT_SERVER_URL="ws://127.0.0.1:7880"; $env:LIVEKIT_API_KEY="devkey"; $env:LIVEKIT_API_SECRET="devsecretdevsecretdevsecret12"; $env:LIVEKIT_TOKEN_TTL_SECONDS="3600"; $env:S3_ENDPOINT="http://127.0.0.1:9000"; $env:S3_PUBLIC_ENDPOINT="http://127.0.0.1:9000"; $env:S3_REGION="us-east-1"; $env:S3_BUCKET="panda-recordings"; $env:S3_ACCESS_KEY="pandaadmin"; $env:S3_SECRET_KEY="PandaMeet123!"; $env:S3_FORCE_PATH_STYLE="true"; $env:S3_PRESIGN_TTL_SECONDS="900"; Set-Location apps/api; go run ./cmd/api'
```

Required API environment variables:

- `APP_ENV`: defaults to `local`.
- `HTTP_ADDR`: API listen address, for example `:8080`.
- `PUBLIC_URL`: external API URL used by services that need an absolute base URL.
- `DATABASE_URL`: PostgreSQL connection string.
- `REDIS_URL`: Redis connection string.
- `JWT_SECRET`: signing secret for auth access tokens; must be at least 32 characters.
- `LIVEKIT_URL`: LiveKit WebSocket URL used in issued join payloads, for example `ws://127.0.0.1:7880`.
- `LIVEKIT_SERVER_URL`: server-side LiveKit WebSocket URL for API or recording workers; defaults to `LIVEKIT_URL` when unset. In Compose this is `ws://livekit:7880`.
- `LIVEKIT_API_KEY`: LiveKit API key used to sign join tokens.
- `LIVEKIT_API_SECRET`: LiveKit API secret used to sign join tokens.
- `LIVEKIT_TOKEN_TTL_SECONDS`: positive token lifetime in seconds; defaults to `3600`.
- `S3_ENDPOINT`: server-side S3-compatible endpoint, for example `http://minio:9000` in Compose.
- `S3_PUBLIC_ENDPOINT`: host/client-facing S3-compatible endpoint used for presigned URLs, for example `http://127.0.0.1:9000`.
- `S3_REGION`: object storage region; defaults to `us-east-1`.
- `S3_BUCKET`: recording object bucket, for example `panda-recordings`.
- `S3_ACCESS_KEY`: object storage access key.
- `S3_SECRET_KEY`: object storage secret key.
- `S3_FORCE_PATH_STYLE`: use path-style S3 addressing; defaults to `true`.
- `S3_PRESIGN_TTL_SECONDS`: positive presigned URL lifetime in seconds; defaults to `900`.

LiveKit local URLs:

- The API returns `ws://127.0.0.1:7880` in join payloads so local clients on the same host can connect to LiveKit.
- Containers can reach LiveKit on the Compose network at `ws://livekit:7880`; Compose sets `LIVEKIT_SERVER_URL` and LiveKit Egress `ws_url` to that internal URL.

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

The auth smoke logs in to workspace `11111111-1111-4111-8111-111111111111` as `alice@panda.test` with password `PandaMeet123!`, uses the RPC login access token to list seeded workspace members through ConnectRPC, creates a Bob/Charlie group room, sends and lists one chat message in that room, lists rooms through ConnectRPC, starts a group call for Alice, verifies the returned call and LiveKit join payload, rejoins the same call with the same bearer token, lists recordings for the call through ConnectRPC, ends the call, verifies the ended status, verifies `/api/auth/me` with the JSON auth token, refreshes the JSON session, and logs out.

Recording smoke is optional because it requires the LiveKit Egress worker and local S3-compatible storage to be reachable. With the Compose stack running, enable it together with auth smoke:

```powershell
$env:PANDA_SMOKE_AUTH="1"
$env:PANDA_SMOKE_RECORDING="1"
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
```

The recording smoke starts a recording for the smoke call, verifies the recording id, active status, LiveKit egress id, and object key, stops the recording, lists recordings again, and requests a presigned playback URL. Normal auth smoke only calls `ListRecordings` and does not require Egress.

## Web Demo

The minimal React/Vite demo app lives in `apps/web`. It is intentionally a product surface, not a landing page: after login it shows workspace members, room chat, realtime WebSocket messages, direct/group call controls, LiveKit connect/microphone controls, and recording start/stop/playback actions.

Install and build:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/web; npm install; npm run build"
```

Run the local dev server:

```powershell
rtk powershell -NoProfile -Command "Set-Location apps/web; npm run dev"
```

Open:

```text
http://127.0.0.1:5173
```

The app defaults to the seeded demo workspace:

- Workspace: `11111111-1111-4111-8111-111111111111`
- Email: `alice@panda.test`
- Password: `PandaMeet123!`

The Vite dev server proxies same-origin `/panda.meet.v1/*` RPC requests and `/ws` WebSocket traffic to `http://127.0.0.1:8080`, so local browser requests do not require backend CORS.

Leave `VITE_PANDA_API_URL` unset for the default Vite proxy flow. Set it only when serving the client behind the same reverse proxy as the API or when the target API is configured to allow that browser origin:

```powershell
$env:VITE_PANDA_API_URL="http://127.0.0.1:8080"
rtk powershell -NoProfile -Command "Set-Location apps/web; npm run dev"
```

Makefile equivalents:

```powershell
rtk make panda-web-install
rtk make panda-web-build
rtk make panda-web-dev
```

The web demo uses ConnectRPC JSON over HTTP for commands, `GET /ws` for chat realtime, and the LiveKit browser SDK for WebRTC media. Recording controls require the Compose stack to include LiveKit Egress and MinIO.

## MVP Verification

Run the full local verification script from the repository root:

```powershell
rtk powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify-mvp.ps1
```

The script verifies backend tests, `go vet`, Go module tidiness, YAML parsing when Python/PyYAML is available, PowerShell smoke-script parsing, the React/Vite production build, Docker Compose config when Docker is available, and `git diff --check`. If Docker or PyYAML are not available on the machine, the script prints an explicit `environment-blocked` warning for that check instead of hiding the limitation.

If Go is not on `PATH`, set `PANDA_GO_TOOLCHAIN_BIN` to the directory that contains `go.exe` before running the verifier.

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

The ChatService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.ChatService/ListMessages
POST /panda.meet.v1.ChatService/SendMessage
```

The chat realtime WebSocket endpoint is mounted at:

```text
GET /ws
```

Authenticate with `Authorization: Bearer <access-token>`. Browser clients that cannot set headers during the WebSocket handshake may use `?access_token=<access-token>`; the header takes precedence when both are present. After connection, the API subscribes the socket to the caller's currently visible rooms and emits persisted chat messages as:

```json
{
  "type": "chat.message.created",
  "workspaceId": "11111111-1111-1111-1111-111111111111",
  "roomId": "22222222-2222-2222-2222-222222222222",
  "message": {
    "id": "44444444-4444-4444-4444-444444444444",
    "workspaceId": "11111111-1111-1111-1111-111111111111",
    "roomId": "22222222-2222-2222-2222-222222222222",
    "senderId": "33333333-3333-3333-3333-333333333333",
    "body": "hello realtime",
    "createdAt": "2026-06-23T10:00:00Z"
  }
}
```

The CallService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.CallService/StartDirectCall
POST /panda.meet.v1.CallService/StartGroupCall
POST /panda.meet.v1.CallService/JoinCall
POST /panda.meet.v1.CallService/EndCall
```

The RecordingService ConnectRPC endpoint is mounted at:

```text
POST /panda.meet.v1.RecordingService/StartRecording
POST /panda.meet.v1.RecordingService/StopRecording
POST /panda.meet.v1.RecordingService/ListRecordings
POST /panda.meet.v1.RecordingService/GetRecordingPlaybackUrl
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

The Makefile equivalent is:

```powershell
rtk make panda-compose-up
```

The Compose stack binds service ports to loopback only (`127.0.0.1`):

- API: `http://127.0.0.1:8080`
- LiveKit API/WebSocket: `ws://127.0.0.1:7880`
- LiveKit ICE/TCP: `127.0.0.1:7881`
- LiveKit TURN/UDP: `127.0.0.1:3478/udp`
- LiveKit ICE/UDP range: `127.0.0.1:50000-50100/udp`
- LiveKit Egress health: `http://127.0.0.1:7981`
- MinIO S3 API: `http://127.0.0.1:9000`
- MinIO console: `http://127.0.0.1:9001`
- PostgreSQL host port: `127.0.0.1:5433`
- Redis host port: `127.0.0.1:6380`
- OpenObserve: `http://127.0.0.1:5080`

LiveKit uses the pinned image `livekit/livekit-server:v1.13.1` and loads `configs/livekit/livekit.local.yaml`. That local config uses Redis at `redis:6379`, API key `devkey`, API secret `devsecretdevsecretdevsecret12`, `LIVEKIT_URL=ws://127.0.0.1:7880` for client join payloads, `LIVEKIT_SERVER_URL=ws://livekit:7880` for server-side Compose traffic, and `LIVEKIT_TOKEN_TTL_SECONDS=3600` in `panda-api`.

LiveKit Egress uses `livekit/egress:v1.13.0` and loads `configs/livekit/egress.local.yaml` through `EGRESS_CONFIG_FILE=/etc/livekit/egress.yaml`. The local egress worker uses the same dev key/secret, connects to LiveKit at `ws://livekit:7880`, uses Redis at `redis:6379`, and exposes its health port on `127.0.0.1:7981`. The container adds `SYS_ADMIN`, which is required by the egress runtime.

MinIO provides local S3-compatible storage for recordings. The Compose stack uses `minio/minio:RELEASE.2025-09-07T16-13-09Z`, creates the persistent `panda_minio` volume, waits for MinIO health, and runs `minio-init` with `minio/mc:RELEASE.2025-08-13T08-35-41Z` to idempotently create the `panda-recordings` bucket. The init container retries alias setup for a bounded window and exits non-zero if MinIO never becomes reachable.

RecordingService runtime uses the server-side LiveKit URL from `LIVEKIT_SERVER_URL` for egress start/stop calls, `S3_ENDPOINT` in the LiveKit egress upload config, and `S3_PUBLIC_ENDPOINT` when generating presigned playback URLs. Keep `S3_PUBLIC_ENDPOINT` reachable from the client that will play the URL; in local Compose this is `http://127.0.0.1:9000`.

Local-only MinIO credentials:

Replace these values for any shared, remote, or non-local environment; do not reuse them outside local development.

- Access key: `pandaadmin`
- Secret key: `PandaMeet123!`
- Bucket: `panda-recordings`

MinIO publishes release-tagged Docker images and occasionally removes or supersedes old client/server tags. If a pinned MinIO or `mc` tag stops pulling, choose a current compatible release tag together with the matching docs note and rerun `rtk docker compose -f docker-compose.panda.yml config` before updating the stack.

Production recording storage should use managed object storage or a production-grade S3-compatible deployment with private buckets, scoped IAM credentials, encryption, lifecycle/retention policies, backups, auditing, and TLS. Do not expose production recording buckets with local development credentials or unauthenticated public endpoints.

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

Before running `panda-seed` or auth smoke, apply the committed migration against the local PostgreSQL database. With the Compose stack running, use:

```powershell
Get-Content -Raw apps/api/ent/migrate/migrations/202606220001_init.sql | rtk docker compose -f docker-compose.panda.yml exec -T postgres psql -U postgres -d panda_meet
```

Or use the Makefile target:

```powershell
rtk make panda-db-migrate
```

Do not run the auth smoke against a database that has not had this migration applied.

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

This MVP proves the reusable Go backend skeleton can boot, validate config, expose `/healthz` and `/readyz`, hash passwords, issue JWT access tokens, attach request IDs, define Ent/PostgreSQL migrations, open an Ent-backed database handle, seed demo workspace/users, generate typed Proto/ConnectRPC contracts, mount AuthService, MemberService, RoomService, ChatService, CallService, and RecordingService through ConnectRPC, create/list rooms through the smoke flow, send/list persisted room chat messages, stream chat events over WebSocket, issue LiveKit join tokens for 1-1 and group calls, list call recordings in normal auth smoke, and optionally start/stop recordings with LiveKit Egress plus MinIO-backed playback URLs.

The React/Vite demo app proves the same MVP visually: seeded email/password login, member list, direct/group room creation, simple chat, realtime WebSocket updates, direct/group call start/join/end, LiveKit browser connection, microphone toggling, and recording controls. Docker is required for full runtime checks of PostgreSQL, Redis, MinIO, `minio-init`, LiveKit, LiveKit TURN, LiveKit Egress, and OpenObserve.
