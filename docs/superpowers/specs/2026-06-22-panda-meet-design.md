# Reusable Go Backend Skeleton And Panda Meet Reference App

Date: 2026-06-22

## Decision

Build a reusable production-style Go backend skeleton first, then use Panda Meet as the first real reference application built on top of it.

The primary deliverable is not only a call/chat app. The primary deliverable is a backend foundation that can be reused for future personal projects: clear Go module structure, typed API contracts, authentication, database access, Redis, observability, Docker runtime, tests, CI, and documentation. Panda Meet proves the skeleton by exercising real realtime, media, storage, and observability flows.

## Goals

- Create a reusable Go backend skeleton suitable for personal production-style projects.
- Keep the skeleton practical rather than overly academic.
- Build Panda Meet as the first reference app using the skeleton.
- Showcase scalable backend design on a CV through concrete, runnable features.
- Provide a React/Vite demo app so the backend can be evaluated visually and interactively.
- Run the full demo stack locally with Docker Compose.

## Non-Goals

- Do not clone the existing call-center migration repo as-is.
- Do not build a large enterprise microservice platform in the first version.
- Do not implement raw WebRTC media handling inside the Go backend.
- Do not include billing, invitations, advanced roles, advanced chat reactions, analytics, or mobile clients in the MVP.
- Do not treat OpenObserve, MinIO, LiveKit, or TURN as afterthoughts; they are part of the reference application story.

## Reference Inputs

The existing `call-center-go-implement` repo is a reference source for practical patterns and domain knowledge, especially LiveKit integration, Socket.IO/WebSocket lessons, egress concepts, config, Docker, migrations, and parity testing. Panda Meet should reuse the good ideas, not the legacy migration constraints.

Community references to cite in project docs:

- Go official module layout for `cmd` and `internal` package boundaries.
- `avelino/awesome-go` as a curated discovery catalog for Go libraries and tools.
- LiveKit and LiveKit Go SDK for WebRTC SFU, room/token management, TURN, and egress.
- Caddy for long-running Go service configuration and modular service mindset.
- Go kit for service boundary and transport separation ideas, without adopting the framework directly.
- Prometheus-style metrics concepts, but OpenObserve is the selected observability backend.
- Grafana as a high-level reference for monorepo backend/frontend organization, without copying its complexity.

## Library Selection From Awesome Go

Use `avelino/awesome-go` as a vetted discovery catalog, not as an architecture blueprint or dependency checklist. A library enters the reusable skeleton only when it passes these checks:

- It has active maintenance and clear Go module support.
- It keeps the skeleton smaller or safer instead of adding framework lock-in.
- It works naturally with ConnectRPC, `net/http`, PostgreSQL, Redis, OpenTelemetry, and Docker Compose.
- It can be tested locally without depending on third-party cloud services.
- It solves a real skeleton responsibility, not only a Panda Meet-specific nice-to-have.

Selected baseline:

- API transport: ConnectRPC on top of Go `net/http`.
- HTTP routing: standard `net/http` first; add `chi` only if non-RPC routes grow beyond health, readiness, metrics, and WebSocket.
- Database access: Ent, Atlas, and `pgx` for PostgreSQL connectivity.
- Redis: `redis/go-redis` v9.
- WebSocket: `nhooyr/websocket` for a small context-aware server implementation.
- Config: `caarlos0/env` with explicit validation; `.env` loading is local-dev only.
- Logging: Go `log/slog` first; `zap` is a fallback only if the OpenObserve pipeline needs encoder or performance behavior that `slog` cannot provide cleanly.
- Observability: OpenTelemetry Go SDK with OTLP export through the collector into OpenObserve.
- Auth primitives: `golang.org/x/crypto/bcrypt` for passwords and `golang-jwt/jwt` v5 for signed JWTs.
- Object storage: AWS SDK for Go v2 S3 client for MinIO-compatible recording storage.
- Tests: standard `testing`, `go-cmp` for value comparisons, and `testcontainers-go` only for integration tests that must exercise PostgreSQL, Redis, or MinIO.

Reference only:

- Go kit for transport/service separation ideas.
- Caddy for modular service configuration and operational polish.
- Grafana for monorepo organization patterns.
- Casbin if role-based authorization becomes a future requirement.
- Viper only if a future project needs multi-source config files; Panda Meet should stay environment-first.

Rejected or deferred for the MVP:

- Full HTTP frameworks such as Gin, Echo, Fiber, or Beego.
- Alternative ORMs such as GORM or Bun.
- Heavy dependency injection containers.
- Generic microservice frameworks.
- Queue systems beyond Redis until a real async workflow requires one.

## Layer 1: Reusable Go Backend Skeleton

The reusable skeleton should be usable for future projects beyond Panda Meet.

### Skeleton Responsibilities

- Application composition and graceful shutdown.
- Environment config with validation.
- ConnectRPC transport setup.
- HTTP health and readiness endpoints.
- Authentication foundation.
- PostgreSQL connection and transaction manager.
- PostgreSQL migrations.
- Ent ORM schema-as-code and Atlas versioned migrations.
- Redis client and pub/sub abstraction.
- Structured logging.
- OpenTelemetry/OpenObserve integration.
- Error mapping and request correlation.
- Docker Compose dev stack conventions.
- Test and smoke command conventions.
- Documentation templates.

### Backend Folder Layout

```text
apps/api/
  cmd/api/main.go

  internal/app/
    app.go
    routes.go

  internal/config/
    config.go

  internal/ent/
    schema/

  internal/platform/
    auth/
    database/
    livekit/
    logger/
    observability/
    redis/
    realtime/
    storage/

  internal/modules/
    auth/
    workspace/
    member/
    chat/
    call/
    recording/
```

### Module Pattern

Each module should keep a small, repeatable shape:

```text
rpc.go         # ConnectRPC handler, validation, error mapping
service.go     # business use cases
repository.go  # module repository wrapping Ent queries
types.go       # module DTOs and domain types when useful
```

Rules:

- Module services own business logic.
- RPC handlers must stay thin.
- Infrastructure details live under `internal/platform`.
- Modules should depend on small interfaces, not direct concrete `pgx`, Redis, LiveKit, or MinIO clients.
- Modules should not call the Ent client directly from service code; module repositories wrap Ent queries behind narrow interfaces.
- The app package is the composition root.
- Transactions go through a database transaction manager.
- Domain errors map to explicit ConnectRPC error codes.
- Avoid large generic utility packages.

## Layer 2: Panda Meet Reference App

Panda Meet is the first app built on the skeleton. It proves that the skeleton supports real production-shaped backend work.

### Product Scope

Panda Meet is a workspace-based realtime communication app:

- Email/password login.
- JWT access token and refresh token rotation.
- One seeded workspace.
- Seeded demo users.
- Realtime member presence.
- Realtime chat.
- 1-1 calls.
- Group calls.
- Screen sharing.
- Recording via LiveKit egress.
- Recording storage in MinIO S3-compatible storage.
- React/Vite demo client.
- OpenObserve logs, metrics, and optional traces.

## Data Model

All user-owned data must be scoped by `workspace_id`.

PostgreSQL is the only SQL database target for the MVP and reusable skeleton. The design should not add MySQL, SQLite, or generic multi-database compatibility in the first implementation. Future projects can adapt the skeleton to another database later, but Panda Meet should optimize for PostgreSQL features, migrations, indexing, and operational practices.

## ORM And Database Model Management

Use Ent + Atlas as the main database model management approach:

- Ent is the ORM and schema-as-code layer for database models, relationships, constraints, and generated type-safe queries.
- Atlas is the migration planner for versioned, reviewable PostgreSQL migrations.
- Application startup must not run destructive auto-migration.
- Migration files must be committed, reviewed, and runnable in Docker/CI.
- GORM and Bun are not used in the MVP skeleton.
- Raw SQL or pgx can be added only for clearly justified hot paths, reporting queries, or PostgreSQL-specific behavior that Ent cannot express cleanly.

Proposed layout:

```text
apps/api/internal/ent/
  schema/
    workspace.go
    user.go
    refreshtoken.go
    room.go
    roommember.go
    message.go
    callsession.go
    callparticipant.go
    recording.go

apps/api/migrations/
  202606220001_init.sql
```

Repository rule:

```text
module service -> module repository interface -> Ent-backed repository -> PostgreSQL
```

This keeps Panda Meet easy to model and keeps the reusable skeleton honest: future apps can define new Ent schemas and get generated, type-safe persistence without duplicating model boilerplate.

Core tables:

```text
workspaces
  id, name, slug, created_at

users
  id, workspace_id, email, password_hash, display_name, avatar_url, role, created_at

refresh_tokens
  id, user_id, token_hash, expires_at, revoked_at, replaced_by_token_id, created_at

rooms
  id, workspace_id, name, type, created_by, created_at

room_members
  room_id, user_id, role, joined_at

messages
  id, workspace_id, room_id, sender_id, body, created_at, edited_at, deleted_at

call_sessions
  id, workspace_id, room_id, livekit_room_name, type, status, started_by, started_at, ended_at

call_participants
  id, call_session_id, user_id, livekit_identity, status, joined_at, left_at

recordings
  id, workspace_id, call_session_id, egress_id, status, object_key, started_by, started_at, ended_at, duration_seconds
```

Seed data:

- Workspace: `Panda Meet Demo`
- Demo users: `alice@panda.test`, `bob@panda.test`, `charlie@panda.test`
- Demo password: `PandaMeet123!`

## API Contract

ConnectRPC is the primary request/response API contract.

Proto layout:

```text
proto/panda/meet/v1/
  auth.proto
  workspace.proto
  member.proto
  room.proto
  chat.proto
  call.proto
  recording.proto
```

Services:

```text
AuthService
  Login
  RefreshToken
  Logout
  Me

MemberService
  ListMembers

RoomService
  ListRooms
  CreateDirectRoom
  CreateGroupRoom
  GetRoom

ChatService
  ListMessages
  SendMessage

CallService
  StartDirectCall
  StartGroupCall
  JoinCall
  EndCall

RecordingService
  StartRecording
  StopRecording
  ListRecordings
  GetRecordingPlaybackUrl
```

HTTP endpoints outside ConnectRPC:

```text
GET /healthz
GET /readyz
GET /metrics
GET /ws
```

## Realtime Contract

WebSocket handles realtime events. It does not replace ConnectRPC commands.

Connection:

```text
GET /ws?access_token=...
```

Event envelope:

```json
{
  "id": "event-id",
  "type": "chat.message.created",
  "workspace_id": "workspace-id",
  "room_id": "room-id",
  "occurred_at": "2026-06-22T00:00:00Z",
  "payload": {}
}
```

MVP event types:

```text
presence.user.online
presence.user.offline
chat.message.created
call.invited
call.accepted
call.joined
call.left
call.ended
recording.started
recording.completed
recording.failed
```

Redis is used for presence and future multi-instance pub/sub fanout.

## Media Plane: LiveKit, WebRTC, And TURN

Panda Meet uses WebRTC for media calling, but the Go backend does not implement raw WebRTC media handling.

Responsibilities:

- React/Vite client uses LiveKit client SDK to publish and subscribe to audio, video, and screen-share tracks.
- Self-hosted LiveKit acts as the SFU media server.
- Go backend handles the control plane: auth, workspace authorization, call state, room lifecycle, LiveKit token grants, recording orchestration, and realtime events.
- LiveKit handles the media plane: WebRTC session negotiation, SFU forwarding, and participant media routing.
- TURN is required in the design for users behind NAT, VPN, or restrictive corporate networks.

MVP uses LiveKit embedded TURN. A separate coturn deployment is a future option if TURN needs independent scaling or operation.

Docker/production notes must include:

- LiveKit API/WebSocket endpoint.
- ICE UDP/TCP port configuration.
- TURN/TLS port configuration.
- TLS/domain requirements for production.
- Firewall checklist.

## Recording And Storage

Recording is a first-class feature.

Flow:

1. User calls `StartRecording`.
2. Backend checks workspace and call membership.
3. Backend calls LiveKit Egress API.
4. LiveKit egress writes recording to MinIO S3-compatible storage.
5. Backend stores `egress_id`, `object_key`, and status in PostgreSQL.
6. User calls `StopRecording`.
7. Backend stops egress and updates metadata.
8. Client lists recordings and requests a playback/download URL.
9. Backend returns a presigned MinIO URL.

Object key format:

```text
recordings/{workspace_id}/{call_session_id}/{recording_id}.mp4
```

## Observability With OpenObserve

OpenObserve is the selected observability backend for logs, metrics, and optional traces.

Docker stack includes:

```text
openobserve
otel-collector
```

Log fields:

```text
service
env
request_id
workspace_id
user_id
rpc_service
rpc_method
room_id
call_session_id
recording_id
livekit_room
egress_id
```

Sensitive values must never be logged:

- Passwords.
- JWTs.
- Refresh tokens.
- LiveKit API secrets.
- MinIO credentials.
- Full presigned URLs.

Metrics:

```text
rpc_requests_total
rpc_request_duration_seconds
rpc_errors_total
websocket_connections_active
chat_messages_total
calls_started_total
calls_active
call_join_failures_total
recordings_started_total
recordings_failed_total
livekit_token_issued_total
egress_duration_seconds
```

README should document how to inspect:

- API latency by RPC method.
- Active WebSocket connections.
- Active calls.
- Recording success and failure.
- LiveKit egress failures.
- Error logs by `request_id` or `call_session_id`.

## Web Demo

React/Vite app lives under:

```text
apps/web/
```

Screens:

- Login with demo account shortcuts.
- Workspace home with members and presence.
- Chat room.
- Call room with audio/video controls.
- Screen share.
- Recording controls.
- Recording list with playback/download.
- Small system status panel for backend, LiveKit, MinIO, and OpenObserve health.

Client libraries:

- Generated ConnectRPC TypeScript client.
- Small WebSocket client with reconnect.
- LiveKit React SDK.

Authentication:

- Access token in memory for API and WebSocket.
- Refresh token should use an httpOnly cookie where practical.
- Local dev may include documented alternatives, but the secure path is preferred.

## Docker Compose Runtime

The local demo stack should include:

```text
api
web
postgres
redis
livekit
livekit-egress
minio
openobserve
otel-collector
```

Developer commands:

```text
make dev
make api
make web
make proto
make test
make seed
make smoke
```

Five-minute demo path:

1. Run `make dev`.
2. Open the web app.
3. Login as Alice.
4. Open a second browser as Bob.
5. Start a 1-1 call.
6. Share screen.
7. Start and stop recording.
8. Open the recording from MinIO through a backend presigned URL.
9. Inspect OpenObserve logs and metrics.

## Testing Strategy

Unit tests:

- Password hashing and verification.
- JWT access token verification.
- Refresh token rotation and revocation.
- Workspace authorization.
- Call state transitions.
- Recording state transitions.
- WebSocket event fanout.

Integration tests:

- PostgreSQL Ent-backed repositories.
- Redis presence/pub/sub.
- MinIO presigned URL generation.
- LiveKit wrapper using fake clients.

Contract tests:

- ConnectRPC handler error mapping.
- Generated clients compile.
- Proto linting and compatibility checks.

Smoke tests:

- Login.
- List members.
- Create room.
- Send chat message.
- Start call and issue LiveKit token.
- Start and stop recording metadata.

Manual media checklist:

- 1-1 call works across two browsers.
- Group call works across three demo users.
- Screen share works.
- TURN fallback is documented and testable with deployment notes.
- Recording appears in MinIO and is listed in the web demo.

## CI

CI should run:

```text
go test ./...
go vet ./...
go generate ./apps/api/internal/ent/...
atlas migrate lint
buf lint
buf breaking
npm run typecheck
npm test
docker compose config
```

## Scale Path

The modular monolith should be split only when needed.

Possible future splits:

- Recording worker service.
- Notification service.
- Realtime gateway.
- Analytics service.
- Dedicated LiveKit/TURN media infrastructure.

Redis pub/sub and the module interfaces should make the future split plausible without overcomplicating the MVP.

## CV Positioning

Potential CV bullets:

- Designed a reusable Go backend skeleton with ConnectRPC, PostgreSQL, Ent, Atlas, Redis, Docker, OpenObserve, and modular monolith boundaries.
- Managed database models with Ent schema-as-code and reviewable Atlas PostgreSQL migrations.
- Built Panda Meet, a workspace-based realtime communication app on top of the skeleton.
- Implemented WebRTC calling through self-hosted LiveKit SFU with TURN fallback and screen sharing.
- Integrated LiveKit egress recording with MinIO S3-compatible storage and presigned playback URLs.
- Added typed API contracts, JWT refresh-token rotation, WebSocket realtime events, observability, and smoke tests.

## Approval Status

Approved design decisions:

- Build reusable skeleton first.
- Use Panda Meet as the first reference app.
- Use modular monolith structure.
- Use PostgreSQL with Ent ORM and Atlas versioned migrations.
- Use ConnectRPC for typed APIs.
- Use WebSocket for realtime events.
- Use LiveKit for WebRTC media plane.
- Include TURN in the media design.
- Use MinIO S3-compatible storage for recordings.
- Use OpenObserve for logs, metrics, and optional traces.
- Build a React/Vite demo app.
- Seed one workspace and demo users.
