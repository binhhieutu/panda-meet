# Panda Meet Workspace Room Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the first workspace-scoped collaboration APIs: list workspace members, list/get rooms, and create direct/group rooms through ConnectRPC.

**Architecture:** Reuse JWT access-token claims for workspace authorization, keep member and room business logic in module services, hide Ent behind narrow repositories, and mount generated ConnectRPC handlers in the existing `net/http` app composition. This phase creates the room/member foundation needed before chat messages and LiveKit call sessions.

**Tech Stack:** Go, ConnectRPC, Ent, PostgreSQL schema already created, `net/http`, existing JWT auth platform.

---

## Scope Check

This phase covers:

- Shared RPC auth context helper for bearer JWT extraction.
- `member` module with `ListMembers`.
- `room` module with `ListRooms`, `GetRoom`, `CreateDirectRoom`, and `CreateGroupRoom`.
- Ent-backed repositories for users/rooms/room members.
- Runtime mounting of MemberService and RoomService.
- Smoke script/docs updates for listing members and creating/listing rooms.

This phase intentionally does not implement chat messages, WebSocket presence, LiveKit call tokens, call sessions, recording, MinIO, or a web UI.

## File Structure

Create:

- `apps/api/internal/platform/rpcauth/context.go` - reusable ConnectRPC bearer auth helper.
- `apps/api/internal/platform/rpcauth/context_test.go`
- `apps/api/internal/modules/member/types.go`
- `apps/api/internal/modules/member/repository.go`
- `apps/api/internal/modules/member/service.go`
- `apps/api/internal/modules/member/service_test.go`
- `apps/api/internal/modules/member/ent_repository.go`
- `apps/api/internal/modules/member/ent_repository_test.go`
- `apps/api/internal/modules/member/rpc.go`
- `apps/api/internal/modules/member/rpc_test.go`
- `apps/api/internal/modules/room/types.go`
- `apps/api/internal/modules/room/repository.go`
- `apps/api/internal/modules/room/service.go`
- `apps/api/internal/modules/room/service_test.go`
- `apps/api/internal/modules/room/ent_repository.go`
- `apps/api/internal/modules/room/ent_repository_test.go`
- `apps/api/internal/modules/room/rpc.go`
- `apps/api/internal/modules/room/rpc_test.go`

Modify:

- `apps/api/internal/app/app.go`
- `apps/api/internal/app/app_composition.go`
- `apps/api/internal/app/app_composition_test.go`
- `scripts/panda-smoke.ps1`
- `docs/panda-meet/foundation-runbook.md`

## Task 1: Shared RPC Auth Context Helper

**Files:**

- Create: `apps/api/internal/platform/rpcauth/context.go`
- Create: `apps/api/internal/platform/rpcauth/context_test.go`
- Modify: `apps/api/internal/modules/auth/rpc.go`
- Modify: `apps/api/internal/modules/auth/rpc_test.go`

- [ ] Write failing tests for `rpcauth.Authenticate`:
  - Valid bearer token returns user ID, workspace ID, and email from JWT claims.
  - Missing/wrong/invalid token maps to `connect.CodeUnauthenticated`.
  - Valid token with non-UUID user ID maps unauthenticated.
  - Valid token with non-UUID workspace ID maps unauthenticated.
- [ ] Implement `Claims` and `Authenticate(headers http.Header, tokenMaker *platformauth.TokenMaker) (Claims, error)`.
- [ ] Move bearer parsing into `rpcauth` or keep a local helper there; remove duplication from auth RPC.
- [ ] Update `auth.rpcHandler.Me` to call `rpcauth.Authenticate(req.Header(), h.tokenMaker)`.
- [ ] Run `go test -count=1 ./internal/platform/rpcauth ./internal/modules/auth`.
- [ ] Commit with message `feat: add rpc auth context helper`.

## Task 2: Member Service, Repository, And RPC

**Files:**

- Create: `apps/api/internal/modules/member/types.go`
- Create: `apps/api/internal/modules/member/repository.go`
- Create: `apps/api/internal/modules/member/service.go`
- Create: `apps/api/internal/modules/member/service_test.go`
- Create: `apps/api/internal/modules/member/ent_repository.go`
- Create: `apps/api/internal/modules/member/ent_repository_test.go`
- Create: `apps/api/internal/modules/member/rpc.go`
- Create: `apps/api/internal/modules/member/rpc_test.go`

- [ ] Write service tests first:
  - `ListMembers` returns active users for the caller workspace.
  - Repository errors are returned.
- [ ] Implement `Service.ListMembers(ctx, workspaceID uuid.UUID) ([]Member, error)`.
- [ ] Write Ent repository tests with `sqlmock` proving workspace-scoped active-user query maps `User` into `Member` with presence `"offline"`.
- [ ] Implement `EntRepository.ListMembers(ctx, workspaceID)`.
- [ ] Write RPC tests with generated `MemberServiceClient`:
  - Missing bearer returns unauthenticated.
  - Valid bearer calls service with workspace from token and returns member list.
  - Unexpected service error returns generic internal error without leaking original text.
- [ ] Implement `NewRPCHandler(service, tokenMaker)` for MemberService.
- [ ] Run `go test -count=1 ./internal/modules/member ./internal/platform/rpcauth`.
- [ ] Commit with message `feat: add member connectrpc service`.

## Task 3: Room Service And In-Memory Tests

**Files:**

- Create: `apps/api/internal/modules/room/types.go`
- Create: `apps/api/internal/modules/room/repository.go`
- Create: `apps/api/internal/modules/room/service.go`
- Create: `apps/api/internal/modules/room/service_test.go`

- [ ] Write service tests first:
  - `ListRooms` returns rooms for caller user/workspace.
  - `GetRoom` rejects rooms where caller is not a member.
  - `CreateDirectRoom` rejects peer ID equal caller ID.
  - `CreateDirectRoom` creates or returns a direct room with caller and peer as members.
  - `CreateGroupRoom` rejects blank name and empty member list.
  - `CreateGroupRoom` includes the caller even if the request did not include them.
- [ ] Define repository interface methods:
  - `ListRooms(ctx, workspaceID, userID uuid.UUID) ([]Room, error)`
  - `GetRoomForMember(ctx, workspaceID, roomID, userID uuid.UUID) (Room, error)`
  - `EnsureDirectRoom(ctx, workspaceID, userID, peerID uuid.UUID) (Room, error)`
  - `CreateGroupRoom(ctx, input CreateGroupRoomInput) (Room, error)`
- [ ] Implement service validation and typed errors: `ErrInvalidArgument`, `ErrRoomNotFound`, `ErrForbidden`.
- [ ] Run `go test -count=1 ./internal/modules/room`.
- [ ] Commit with message `feat: add room service`.

## Task 4: Ent Room Repository And RPC Handler

**Files:**

- Create: `apps/api/internal/modules/room/ent_repository.go`
- Create: `apps/api/internal/modules/room/ent_repository_test.go`
- Create: `apps/api/internal/modules/room/rpc.go`
- Create: `apps/api/internal/modules/room/rpc_test.go`

- [ ] Write Ent repository tests with `sqlmock` for:
  - `ListRooms` joins/checks room membership and filters workspace.
  - `GetRoomForMember` maps no rows to `ErrRoomNotFound`.
  - `CreateGroupRoom` transaction creates room and room-member rows.
- [ ] Implement Ent repository with transactions for group/direct room creation. Keep direct-room lookup simple and deterministic for MVP: find an existing direct room containing both users in the workspace, otherwise create a direct room named from the peer IDs and add both members.
- [ ] Write RPC tests with generated `RoomServiceClient`:
  - Valid bearer lists rooms.
  - Invalid room UUID returns `connect.CodeInvalidArgument`.
  - Service `ErrRoomNotFound` maps `connect.CodeNotFound`.
  - Service `ErrForbidden` maps `connect.CodePermissionDenied`.
  - Unexpected error is generic internal.
- [ ] Implement `NewRPCHandler(service, tokenMaker)` for RoomService.
- [ ] Run `go test -count=1 ./internal/modules/room ./internal/platform/rpcauth`.
- [ ] Commit with message `feat: add room connectrpc service`.

## Task 5: Runtime Mount, Smoke, And Docs

**Files:**

- Modify: `apps/api/internal/app/app.go`
- Modify: `apps/api/internal/app/app_composition.go`
- Modify: `apps/api/internal/app/app_composition_test.go`
- Modify: `scripts/panda-smoke.ps1`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] Write app composition tests first:
  - MemberService RPC handler mounts at `/panda.meet.v1.MemberService/`.
  - RoomService RPC handler mounts at `/panda.meet.v1.RoomService/`.
  - DB closes if either handler constructor fails.
- [ ] Extend router deps with generic RPC mount options or explicit member/room RPC options, choosing the smaller change.
- [ ] Compose member and room repositories/services from the same Ent client and token maker.
- [ ] Update smoke script when `PANDA_SMOKE_AUTH=1`:
  - Use the ConnectRPC access token from login.
  - Call `MemberService/ListMembers` and assert at least 3 seeded members.
  - Call `RoomService/CreateGroupRoom` with Bob/Charlie IDs from members.
  - Call `RoomService/ListRooms` and assert at least one room.
- [ ] Update runbook with MemberService/RoomService endpoints and smoke behavior.
- [ ] Run full verification:
  - `go test -count=1 ./...`
  - `go vet ./...`
  - PowerShell smoke parser
  - `git diff --check`
- [ ] Commit with message `feat: mount member room runtime`.

## Final Verification

Run:

```powershell
rtk powershell -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./...; go vet ./...; go mod tidy -diff'
rtk powershell -NoProfile -Command '$errors = $null; [System.Management.Automation.PSParser]::Tokenize((Get-Content -Raw "scripts/panda-smoke.ps1"), [ref]$errors) > $null; if ($errors) { $errors | ForEach-Object { Write-Error $_ }; exit 1 }; "panda-smoke syntax parsed"; git diff --check; git status --short --branch'
```

Expected:

- All Go tests pass.
- `go vet` passes.
- Module files are tidy.
- Smoke script parses.
- No whitespace errors.
- Working tree is clean.

Live Docker/Postgres smoke remains optional until Docker is installed or exposed on PATH.
