# Panda Meet Recording Egress MinIO Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the MVP recording slice: self-host LiveKit Egress, MinIO S3-compatible storage, backend RecordingService commands, and playback URL generation.

**Architecture:** Keep recording orchestration in Go and media export in LiveKit Egress. The recording module depends on small interfaces for call lookup, egress control, repository persistence, and storage signing so unit tests do not require Docker, MinIO, or LiveKit. Docker Compose adds MinIO and LiveKit Egress for local integration, while production notes call out the MinIO image caveat and S3/TLS requirements.

**Tech Stack:** Go, ConnectRPC, Ent/PostgreSQL, LiveKit Egress, AWS SDK for Go v2 S3 presigning, MinIO, Docker Compose, PowerShell smoke checks.

---

## Source Notes

- LiveKit self-hosted Egress is a separate service and uses the same Redis as LiveKit.
- LiveKit Egress config requires API key, API secret, WebSocket URL, and Redis address.
- RoomComposite Egress can write MP4 files through `file_outputs`.
- Egress S3 output supports S3-compatible providers including MinIO; non-AWS storage should use path-style requests.
- LiveKit Egress Docker image `livekit/egress:v1.13.0` is the current v1.13 line companion for LiveKit server v1.13.
- MinIO Docker images are no longer published for the latest GitHub security release; use the latest pullable Docker Hub local-dev image and document that production must use a maintained object store or a vetted source-built MinIO image.

## Scope Check

This phase covers:

- Compose services for MinIO, MinIO bucket init, and LiveKit Egress.
- API config for server-side LiveKit URL, S3/MinIO endpoints, bucket, credentials, force path style, and presign TTL.
- Platform adapters for LiveKit Egress and S3 presigned URLs.
- Recording domain service, Ent repository, ConnectRPC handler, runtime mount, runbook, and smoke script checks.

This phase intentionally does not cover:

- LiveKit egress webhook reconciliation.
- Async recording completion polling.
- Browser UI recording controls.
- Production TLS automation for MinIO or LiveKit.

## File Structure

Create:

- `configs/livekit/egress.local.yaml` - local Egress worker config.
- `apps/api/internal/platform/storage/config.go` - S3 storage config validation.
- `apps/api/internal/platform/storage/s3.go` - S3 presigned playback URL adapter.
- `apps/api/internal/platform/storage/s3_test.go` - presigner validation tests.
- `apps/api/internal/platform/livekit/egress.go` - LiveKit Egress adapter.
- `apps/api/internal/platform/livekit/egress_test.go` - egress request-building tests.
- `apps/api/internal/modules/recording/types.go` - recording domain model/errors.
- `apps/api/internal/modules/recording/repository.go` - recording interfaces.
- `apps/api/internal/modules/recording/service.go` - recording use cases.
- `apps/api/internal/modules/recording/service_test.go` - in-memory service tests.
- `apps/api/internal/modules/recording/service_test_helpers_test.go` - fakes/builders.
- `apps/api/internal/modules/recording/ent_repository.go` - Ent-backed persistence.
- `apps/api/internal/modules/recording/ent_repository_helpers.go` - Ent query helpers/mappers.
- `apps/api/internal/modules/recording/ent_repository_test.go` - SQL contract tests.
- `apps/api/internal/modules/recording/ent_repository_test_helpers_test.go` - SQL mock helpers.
- `apps/api/internal/modules/recording/rpc.go` - ConnectRPC handler.
- `apps/api/internal/modules/recording/rpc_test.go` - RPC tests.
- `apps/api/internal/modules/recording/rpc_test_helpers_test.go` - RPC fakes/helpers.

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

- `LIVEKIT_URL` remains the client-facing URL returned in join payloads.
- `LIVEKIT_SERVER_URL` is the backend/Egress server URL; Compose sets it to `ws://livekit:7880`.
- Recording object keys follow `recordings/{workspaceID}/{callSessionID}/{recordingID}.mp4`.
- StartRecording requires an active call and room membership.
- StartRecording creates a `starting` row before calling Egress, marks it `active` after Egress returns an ID, and marks it `failed` if Egress start fails.
- StopRecording is allowed for any room member in MVP, calls Egress when an egress ID exists, and marks the row `completed`.
- GetRecordingPlaybackUrl requires room membership, a non-empty object key, and returns a presigned GET URL.
- Backend tests use fakes for Egress and storage signer; real Egress/MinIO are Compose integration concerns.

## Task 1: Compose, Config, And Runbook Foundation

**Files:**

- Create: `configs/livekit/egress.local.yaml`
- Modify: `docker-compose.panda.yml`
- Modify: `apps/api/internal/config/config.go`
- Modify: `apps/api/internal/config/config_test.go`
- Modify: `apps/api/.env.example`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] Add config tests that expect these fields to parse and validate: `LIVEKIT_SERVER_URL`, `S3_ENDPOINT`, `S3_PUBLIC_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_FORCE_PATH_STYLE`, `S3_PRESIGN_TTL_SECONDS`.
- [ ] Implement config fields with defaults: `LIVEKIT_SERVER_URL` defaults to `LIVEKIT_URL`, `S3_REGION=us-east-1`, `S3_FORCE_PATH_STYLE=true`, `S3_PRESIGN_TTL_SECONDS=900`.
- [ ] Validate URLs are non-empty HTTP(S)/WS(S) as appropriate, bucket and credentials are non-empty, and presign TTL is positive.
- [ ] Add `configs/livekit/egress.local.yaml` with `api_key: devkey`, `api_secret: devsecretdevsecretdevsecret12`, `ws_url: ws://livekit:7880`, `insecure: true`, `redis.address: redis:6379`, `log_level: info`, `health_port: 7981`.
- [ ] Add Compose services: `minio`, `minio-init`, and `livekit-egress`.
- [ ] Use local-dev MinIO image `minio/minio:RELEASE.2025-09-07T16-13-09Z`, ports `127.0.0.1:9000:9000` and `127.0.0.1:9001:9001`, root user `pandaadmin`, root password `PandaMeet123!`, and volume `panda_minio`.
- [ ] Use `minio-init` to create bucket `panda-recordings` idempotently.
- [ ] Use `livekit/egress:v1.13.0`, mount egress config read-only, add `SYS_ADMIN`, depend on Redis and LiveKit, and expose health on `127.0.0.1:7981`.
- [ ] Add API env values for S3/MinIO and `LIVEKIT_SERVER_URL=ws://livekit:7880`.
- [ ] Update runbook with MinIO/Egress services, ports, local credentials, MinIO image caveat, and production storage guidance.
- [ ] Validate with:

```powershell
rtk powershell.exe -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/config'
rtk python -c "import yaml, pathlib; [yaml.safe_load(pathlib.Path(p).read_text()) for p in ['docker-compose.panda.yml','configs/livekit/livekit.local.yaml','configs/livekit/egress.local.yaml']]; print('yaml parse ok')"
rtk docker compose -f docker-compose.panda.yml config
rtk git diff --check
```

- [ ] Commit with message `chore: add egress minio compose`.

## Task 2: Platform Egress And Storage Adapters

**Files:**

- Create: `apps/api/internal/platform/storage/config.go`
- Create: `apps/api/internal/platform/storage/s3.go`
- Create: `apps/api/internal/platform/storage/s3_test.go`
- Create: `apps/api/internal/platform/livekit/egress.go`
- Create: `apps/api/internal/platform/livekit/egress_test.go`
- Modify: `apps/api/go.mod`
- Modify: `apps/api/go.sum`

- [ ] Add dependencies `github.com/livekit/server-sdk-go/v2@v2.16.6` and AWS SDK v2 S3 packages.
- [ ] Create storage `Config` with endpoint, public endpoint, region, bucket, access key, secret key, force path style, and presign TTL.
- [ ] Create `Presigner` with `PlaybackURL(ctx, objectKey string) (string, error)` and tests for missing object key and host-reachable presigned URL.
- [ ] Create LiveKit Egress adapter with methods:

```go
StartRoomCompositeRecording(ctx context.Context, input EgressStartInput) (EgressStartResult, error)
StopRecording(ctx context.Context, egressID string) error
```

- [ ] Build RoomComposite request with room name, `grid` layout, MP4 file output, object key, S3 bucket, credentials, endpoint, region, and force path style.
- [ ] Unit test request-building through a fake starter seam so tests do not call LiveKit.
- [ ] Validate with:

```powershell
rtk powershell.exe -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/platform/livekit ./internal/platform/storage'
rtk powershell.exe -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go vet ./internal/platform/livekit ./internal/platform/storage'
rtk git diff --check
```

- [ ] Commit with message `feat: add recording platform adapters`.

## Task 3: Recording Domain Service

**Files:**

- Create: `apps/api/internal/modules/recording/types.go`
- Create: `apps/api/internal/modules/recording/repository.go`
- Create: `apps/api/internal/modules/recording/service.go`
- Create: `apps/api/internal/modules/recording/service_test.go`
- Create: `apps/api/internal/modules/recording/service_test_helpers_test.go`

- [ ] Write service tests for successful start, egress start failure marking failed, stop recording completion, list authorization through call lookup, and playback URL generation.
- [ ] Implement service with `Repository`, `CallLookup`, `EgressClient`, `StorageSigner`, and injectable clock/ID generator.
- [ ] Map call lookup errors from the call module to recording errors without leaking unexpected errors.
- [ ] Keep each Go file under 200 LOC.
- [ ] Validate with:

```powershell
rtk powershell.exe -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/modules/recording ./internal/modules/call'
rtk git diff --check
```

- [ ] Commit with message `feat: add recording service`.

## Task 4: Recording Ent Repository

**Files:**

- Create: `apps/api/internal/modules/recording/ent_repository.go`
- Create: `apps/api/internal/modules/recording/ent_repository_helpers.go`
- Create: `apps/api/internal/modules/recording/ent_repository_test.go`
- Create: `apps/api/internal/modules/recording/ent_repository_test_helpers_test.go`

- [ ] Write SQL mock tests for creating a starting row, marking active with egress ID, marking failed, completing a member-visible recording, listing by call with room membership, and not-found mapping.
- [ ] Implement Ent queries scoped by workspace and room membership through call session -> room -> room members.
- [ ] Map Ent statuses to domain statuses and preserve nullable ended/duration fields.
- [ ] Validate with:

```powershell
rtk powershell.exe -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/modules/recording'
rtk git diff --check
```

- [ ] Commit with message `feat: add recording ent repository`.

## Task 5: Recording RPC, Runtime Mount, Smoke, And Docs

**Files:**

- Create: `apps/api/internal/modules/recording/rpc.go`
- Create: `apps/api/internal/modules/recording/rpc_test.go`
- Create: `apps/api/internal/modules/recording/rpc_test_helpers_test.go`
- Modify: `apps/api/internal/app/app_composition.go`
- Modify: `apps/api/internal/app/app_composition_test.go`
- Modify: `apps/api/internal/app/app_composition_rpc_test.go`
- Modify: `scripts/panda-smoke.ps1`
- Modify: `docs/panda-meet/foundation-runbook.md`

- [ ] Add RPC tests for auth required, invalid UUID mapping, successful `StartRecording`, `StopRecording`, `ListRecordings`, and `GetRecordingPlaybackUrl`.
- [ ] Implement `recording.NewRPCHandler` mounted at `/panda.meet.v1.RecordingService/`.
- [ ] Add app composition seam `newRecordingRPCHandler`, construct Ent recording repo, call Ent repo, platform Egress client, platform storage signer, and close DB on constructor failures.
- [ ] Extend smoke script optional auth flow to list recordings for the smoke call. Do not require Egress to be running unless `PANDA_SMOKE_RECORDING=1`.
- [ ] When `PANDA_SMOKE_RECORDING=1`, call `StartRecording`, assert `recording.id`, `recording.status`, `recording.objectKey` if present in contract, call `StopRecording`, list recordings, and request playback URL.
- [ ] Update runbook with RecordingService endpoints, required env vars, `PANDA_SMOKE_RECORDING`, and current slice.
- [ ] Validate with:

```powershell
rtk powershell.exe -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./internal/app ./internal/modules/recording ./internal/modules/call ./internal/platform/livekit ./internal/platform/storage ./internal/config'
rtk powershell.exe -NoProfile -Command '$errors = $null; [System.Management.Automation.PSParser]::Tokenize((Get-Content -Raw "scripts/panda-smoke.ps1"), [ref]$errors) > $null; if ($errors) { $errors | ForEach-Object { Write-Error $_ }; exit 1 }; "panda-smoke syntax parsed"; git diff --check'
```

- [ ] Commit with message `feat: mount recording runtime`.

## Final Verification

Run:

```powershell
rtk powershell.exe -NoProfile -Command '$env:Path = "C:\Users\hieuPC\AppData\Local\Temp\codex-go-toolchain\go\bin;" + $env:Path; Set-Location apps/api; go test -count=1 ./...; go vet ./...; go mod tidy -diff'
rtk python -c "import yaml, pathlib; [yaml.safe_load(pathlib.Path(p).read_text()) for p in ['docker-compose.panda.yml','configs/livekit/livekit.local.yaml','configs/livekit/egress.local.yaml']]; print('yaml parse ok')"
rtk powershell.exe -NoProfile -Command '$errors = $null; [System.Management.Automation.PSParser]::Tokenize((Get-Content -Raw "scripts/panda-smoke.ps1"), [ref]$errors) > $null; if ($errors) { $errors | ForEach-Object { Write-Error $_ }; exit 1 }; "panda-smoke syntax parsed"; git diff --check; git status --short --branch'
rtk docker compose -f docker-compose.panda.yml config
```

Expected:

- All Go tests pass.
- `go vet` passes.
- `go mod tidy -diff` has no diff.
- YAML and smoke script parse.
- Docker Compose validates when Docker is installed.
- Working tree is clean.
