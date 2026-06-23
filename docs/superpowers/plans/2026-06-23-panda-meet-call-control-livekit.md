# Panda Meet Call Control And LiveKit Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the MVP call-control backend: start/join/end 1-1 and group calls, issue LiveKit join tokens, mount CallService, and document self-hosted LiveKit with embedded TURN.

**Architecture:** Keep WebRTC media in LiveKit and keep Go responsible for the control plane: workspace auth, room membership checks, call session state, participant rows, and LiveKit token grants. The call module follows the existing `auth/member/room` module pattern with thin ConnectRPC handlers, service-level business rules, an Ent repository, and a platform LiveKit token issuer. Docker Compose adds a local LiveKit server with embedded TURN configuration, while recording/egress/MinIO remains a separate follow-up phase.

**Tech Stack:** Go, ConnectRPC, Ent/PostgreSQL, LiveKit server SDK v2 token grants, LiveKit self-hosted server with embedded TURN, Docker Compose, PowerShell smoke checks.

---

## Source Notes

- LiveKit Go SDK v2 is the official backend SDK for server APIs and token creation. The token example uses `auth.NewAccessToken`, `auth.VideoGrant{RoomJoin: true, Room: room}`, `SetIdentity`, and `SetValidFor`.
- LiveKit join tokens are JWTs carrying participant identity, room permissions, room name, and expiration.
- LiveKit self-hosting docs recommend a config file or `LIVEKIT_CONFIG` env var and document embedded TURN with `turn.enabled`, `turn.tls_port`, `turn.udp_port`, and production TLS/domain requirements.
- LiveKit egress must be deployed separately for self-hosted recording and supports S3-compatible storage such as MinIO; this plan only prepares the call-control foundation for that later phase.

## Scope Check

This phase covers:

- API config additions for LiveKit URL, API key, API secret, and token TTL.
- `internal/platform/livekit` join-token issuer.
- `call` module service, repository, Ent repository, and ConnectRPC handler.
- Runtime mounting of CallService.
- Docker Compose LiveKit server service with local embedded TURN notes.
- Smoke script and runbook updates for starting/joining/ending a group call enough to prove backend call control.

This phase intentionally does not implement:

- WebSocket realtime call events.
- LiveKit webhooks.
- Recording/egress/MinIO.
- React/Vite UI.
- TURN/TLS certificate automation.

## File Structure

Create:

- `apps/api/internal/platform/livekit/config.go`
- `apps/api/internal/platform/livekit/token.go`
- `apps/api/internal/platform/livekit/token_test.go`
- `apps/api/internal/modules/call/types.go`
- `apps/api/internal/modules/call/repository.go`
- `apps/api/internal/modules/call/service.go`
- `apps/api/internal/modules/call/service_test.go`
- `apps/api/internal/modules/call/service_test_helpers_test.go`
- `apps/api/internal/modules/call/ent_repository.go`
- `apps/api/internal/modules/call/ent_repository_helpers.go`
- `apps/api/internal/modules/call/ent_repository_test.go`
- `apps/api/internal/modules/call/ent_repository_test_helpers_test.go`
- `apps/api/internal/modules/call/rpc.go`
- `apps/api/internal/modules/call/rpc_test.go`
- `apps/api/internal/modules/call/rpc_test_helpers_test.go`
- `configs/livekit/livekit.local.yaml`

Modify:

- `apps/api/go.mod`
- `apps/api/go.sum`
- `apps/api/internal/config/config.go`
- `apps/api/internal/config/config_test.go`
- `apps/api/.env.example`
- `apps/api/internal/app/app_composition.go`
- `apps/api/internal/app/app_composition_test.go`
- `apps/api/internal/app/app_composition_rpc_test.go`
- `docker-compose.panda.yml`
- `scripts/panda-smoke.ps1`
- `docs/panda-meet/foundation-runbook.md`

## Domain Decisions

- LiveKit room names are backend-generated and stable for the call session: `panda-{workspaceID}-{callSessionID}`.
- LiveKit participant identity is backend-generated: `{workspaceID}:{userID}`.
- Direct calls reuse/create a direct room through the room foundation repository when needed, then create a call session for that room.
- Group calls start from an existing room ID and require the caller to be a room member.
- `JoinCall` requires active call status and room membership.
- `EndCall` marks the call ended and marks the caller's participant as left. For MVP, ending a call is allowed for any room member; stricter moderator semantics can be added later.
- Starting a call creates an active participant row for the starter and returns a LiveKit token for that starter.
- Joining a call creates or refreshes an active participant row for the caller and returns a LiveKit token.

## Task 1: LiveKit Config And Token Issuer

**Files:**

- Modify: `apps/api/go.mod`
- Modify: `apps/api/go.sum`
- Modify: `apps/api/internal/config/config.go`
- Modify: `apps/api/internal/config/config_test.go`
- Modify: `apps/api/.env.example`
- Create: `apps/api/internal/platform/livekit/config.go`
- Create: `apps/api/internal/platform/livekit/token.go`
- Create: `apps/api/internal/platform/livekit/token_test.go`

- [ ] Write config tests first:
  - `Config.Validate` rejects missing `LIVEKIT_URL`.
  - `Config.Validate` rejects missing `LIVEKIT_API_KEY`.
  - `Config.Validate` rejects missing `LIVEKIT_API_SECRET`.
  - `Load` reads `LIVEKIT_URL`, `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET`, and optional `LIVEKIT_TOKEN_TTL_SECONDS`.
- [ ] Add config fields:
  - `LiveKitURL string`
  - `LiveKitAPIKey string`
  - `LiveKitAPISecret string`
  - `LiveKitTokenTTLSeconds int` with default `3600`.
- [ ] Add `.env.example` values:
  - `LIVEKIT_URL=ws://127.0.0.1:7880`
  - `LIVEKIT_API_KEY=devkey`
  - `LIVEKIT_API_SECRET=devsecretdevsecretdevsecret12`
  - `LIVEKIT_TOKEN_TTL_SECONDS=3600`
- [ ] Add LiveKit dependency with:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go get github.com/livekit/server-sdk-go/v2 github.com/livekit/protocol'
```

- [ ] Implement `platform/livekit.Config` and `TokenIssuer`:
  - `NewTokenIssuer(config Config, now func() time.Time) (*TokenIssuer, error)`
  - `IssueJoinToken(input JoinTokenInput) (JoinToken, error)`
  - Validate URL/key/secret/room/identity/nonzero TTL.
  - Use `auth.NewAccessToken(apiKey, apiSecret)`.
  - Use `auth.VideoGrant{RoomJoin: true, Room: input.RoomName, CanPublish: true, CanSubscribe: true}` if the SDK exposes those fields; if the SDK field names differ, use the equivalent room-join/publish/subscribe grant fields from `github.com/livekit/protocol/auth`.
  - Return `JoinToken{RoomName, ParticipantIdentity, Token, URL}`.
- [ ] Token tests:
  - Issuer rejects missing config.
  - Issuer returns room name, participant identity, URL, and a non-empty JWT.
  - Issued JWT verifies with LiveKit auth provider or decodes to include the requested identity and room grant.
- [ ] Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/config ./internal/platform/livekit'
rtk git diff --check
```

- [ ] Commit with message `feat: add livekit token issuer`.

## Task 2: Call Service And In-Memory Tests

**Files:**

- Create: `apps/api/internal/modules/call/types.go`
- Create: `apps/api/internal/modules/call/repository.go`
- Create: `apps/api/internal/modules/call/service.go`
- Create: `apps/api/internal/modules/call/service_test.go`
- Create: `apps/api/internal/modules/call/service_test_helpers_test.go`

- [ ] Write service tests first:
  - `StartDirectCall` rejects peer equal caller.
  - `StartDirectCall` creates/uses direct room, creates call, joins starter, and issues LiveKit token.
  - `StartGroupCall` rejects inaccessible room with `ErrForbidden`.
  - `StartGroupCall` creates group call and joins starter.
  - `JoinCall` rejects inactive or inaccessible calls.
  - `JoinCall` joins active call and issues token.
  - `EndCall` marks call ended and caller left.
- [ ] Define call domain:
  - `CallSession` fields: ID, WorkspaceID, RoomID, LiveKitRoomName, Type, Status, StartedBy, StartedAt, EndedAt.
  - `LiveKitJoin` fields: RoomName, ParticipantIdentity, Token, URL.
  - constants: `CallTypeDirect`, `CallTypeGroup`, `CallStatusActive`, `CallStatusEnded`.
  - errors: `ErrInvalidArgument`, `ErrCallNotFound`, `ErrForbidden`, `ErrCallEnded`.
- [ ] Define narrow interfaces:
  - `RoomRepository` with `EnsureDirectRoom` and `GetRoomForMember`.
  - `CallRepository` with `CreateCall`, `GetActiveCallForMember`, `JoinCall`, `EndCall`.
  - `TokenIssuer` with `IssueJoinToken`.
- [ ] Implement service:
  - Generate LiveKit room name with call ID after repository creates call.
  - Generate participant identity with workspace/user.
  - Do not expose API key/secret.
  - Use only workspace/user IDs from caller context.
- [ ] Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/modules/call'
rtk git diff --check
```

- [ ] Commit with message `feat: add call service`.

## Task 3: Ent Call Repository

**Files:**

- Create: `apps/api/internal/modules/call/ent_repository.go`
- Create: `apps/api/internal/modules/call/ent_repository_helpers.go`
- Create: `apps/api/internal/modules/call/ent_repository_test.go`
- Create: `apps/api/internal/modules/call/ent_repository_test_helpers_test.go`

- [ ] Write Ent repository tests with `sqlmock`:
  - `CreateCall` inserts `call_sessions` and starter `call_participants` in one transaction.
  - `GetActiveCallForMember` filters workspace, active status, call ID, and room membership.
  - Missing call maps to `ErrCallNotFound`.
  - `JoinCall` inserts or updates caller participant as joined.
  - `EndCall` sets `status=ended`, `ended_at`, and marks caller participant left.
- [ ] Implement Ent repository:
  - Reuse room repository membership semantics; never join calls across workspace.
  - Map Ent no-row/not-found to `ErrCallNotFound`.
  - Use transactions for create/join/end paths.
  - Keep files under 200 LOC; split helpers if needed.
- [ ] Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/modules/call ./internal/modules/room'
rtk git diff --check
```

- [ ] Commit with message `feat: add call ent repository`.

## Task 4: CallService ConnectRPC Handler

**Files:**

- Create: `apps/api/internal/modules/call/rpc.go`
- Create: `apps/api/internal/modules/call/rpc_test.go`
- Create: `apps/api/internal/modules/call/rpc_test_helpers_test.go`

- [ ] Write RPC tests using generated `CallServiceClient`:
  - Missing bearer returns unauthenticated and does not call service.
  - `StartDirectCall` invalid peer UUID returns `connect.CodeInvalidArgument`.
  - Valid `StartDirectCall` uses workspace/user from JWT and maps call/livekit response.
  - Valid `StartGroupCall` uses workspace/user from JWT and parsed room ID.
  - Valid `JoinCall` uses workspace/user from JWT and parsed call session ID.
  - Valid `EndCall` maps ended call response.
  - `ErrCallNotFound` maps `connect.CodeNotFound`.
  - `ErrForbidden` maps `connect.CodePermissionDenied`.
  - `ErrInvalidArgument` and `ErrCallEnded` map `connect.CodeInvalidArgument`.
  - Unexpected errors map generic `connect.CodeInternal` without leaking text.
- [ ] Implement `NewRPCHandler(service, tokenMaker)`.
- [ ] Map `CallSession` and `LiveKitJoin` to generated protobuf types and timestamps.
- [ ] Reject nil/typed-nil service and nil token maker.
- [ ] Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/modules/call ./internal/platform/rpcauth'
rtk git diff --check
```

- [ ] Commit with message `feat: add call connectrpc service`.

## Task 5: Runtime Mount And Smoke

**Files:**

- Modify: `apps/api/internal/app/app_composition.go`
- Modify: `apps/api/internal/app/app_composition_rpc_test.go`
- Modify: `scripts/panda-smoke.ps1`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] Write app composition tests first:
  - CallService RPC handler mounts at `/panda.meet.v1.CallService/`.
  - DB closes if CallService handler constructor fails.
- [ ] Compose call service from:
  - existing Ent client.
  - room Ent repository.
  - call Ent repository.
  - LiveKit token issuer created from config.
- [ ] Update smoke script when `PANDA_SMOKE_AUTH=1`:
  - After creating/listing the group room, call `CallService/StartGroupCall`.
  - Assert `call.id`, `call.livekitRoomName`, `livekit.token`, `livekit.roomName`, `livekit.url`.
  - Call `CallService/JoinCall` for Alice using the same token and call ID.
  - Call `CallService/EndCall` and assert status is ended.
- [ ] Update runbook:
  - Add CallService endpoint list.
  - Document LiveKit env vars.
  - Document smoke call control flow.
- [ ] Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/app ./internal/modules/call ./internal/modules/room ./internal/modules/member ./internal/modules/auth'
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go vet ./internal/app ./internal/modules/call ./internal/modules/room ./internal/modules/member ./internal/modules/auth'
rtk powershell -NoProfile -Command '$errors = $null; [System.Management.Automation.PSParser]::Tokenize((Get-Content -Raw "scripts/panda-smoke.ps1"), [ref]$errors) > $null; if ($errors) { $errors | ForEach-Object { Write-Error $_ }; exit 1 }; "panda-smoke syntax parsed"; git diff --check'
```

- [ ] Commit with message `feat: mount call runtime`.

## Task 6: Docker Compose LiveKit And TURN Docs

**Files:**

- Create: `configs/livekit/livekit.local.yaml`
- Modify: `docker-compose.panda.yml`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] Add `configs/livekit/livekit.local.yaml`:
  - `port: 7880`
  - `log_level: info`
  - `rtc.tcp_port: 7881`
  - local UDP range such as `50000-50100`
  - `use_external_ip: false` for loopback dev.
  - `redis.address: redis:6379`
  - `keys.devkey: devsecretdevsecretdevsecret12`
  - `turn.enabled: true`
  - local UDP TURN port documented as local-only.
- [ ] Add `livekit` service to `docker-compose.panda.yml`:
  - image pinned to a LiveKit server version.
  - command `--config /etc/livekit/livekit.yaml`.
  - mount config file read-only.
  - expose loopback `7880`, `7881`, and the selected UDP range.
  - depend on Redis health.
- [ ] Add API env vars in Compose matching LiveKit config:
  - `LIVEKIT_URL=ws://livekit:7880` for API container.
  - `LIVEKIT_API_KEY=devkey`.
  - `LIVEKIT_API_SECRET=devsecretdevsecretdevsecret12`.
  - `LIVEKIT_TOKEN_TTL_SECONDS=3600`.
- [ ] Update runbook with:
  - local client URL `ws://127.0.0.1:7880`.
  - API container URL `ws://livekit:7880`.
  - production requirements for domain, TLS, firewall, and TURN/TLS.
  - note that embedded TURN is present for design/local config, but reliable TURN/TLS testing requires a real domain/cert.
- [ ] Validate:

```powershell
rtk docker compose -f docker-compose.panda.yml config
rtk powershell -NoProfile -Command '$errors = $null; [System.Management.Automation.PSParser]::Tokenize((Get-Content -Raw "scripts/panda-smoke.ps1"), [ref]$errors) > $null; if ($errors) { $errors | ForEach-Object { Write-Error $_ }; exit 1 }; "panda-smoke syntax parsed"; git diff --check'
```

- [ ] Commit with message `chore: add livekit turn compose`.

## Final Verification

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./...; go vet ./...; go mod tidy -diff'
rtk powershell -NoProfile -Command '$errors = $null; [System.Management.Automation.PSParser]::Tokenize((Get-Content -Raw "scripts/panda-smoke.ps1"), [ref]$errors) > $null; if ($errors) { $errors | ForEach-Object { Write-Error $_ }; exit 1 }; "panda-smoke syntax parsed"; git diff --check; git status --short --branch'
```

Expected:

- All Go tests pass.
- `go vet` passes.
- `go mod tidy -diff` returns no diff.
- Smoke script parses.
- Docker Compose config validates if Docker is available.
- Working tree is clean.

