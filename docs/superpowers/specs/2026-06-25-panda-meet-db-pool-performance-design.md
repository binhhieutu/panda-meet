# Panda Meet DB Pool Performance Fix Design

## Context

Ceiling stress tests showed the API begins failing around 108 concurrent read RPC requests. The first failure mode was not CPU, memory, Redis, or LiveKit saturation. Postgres logged `FATAL: sorry, too many clients already`, and the API returned redacted HTTP 500 responses.

The root cause is that `database/sql` is opened without pool limits. The default `MaxOpenConns` is unlimited, so the API can create connection bursts that exceed Postgres `max_connections`. The read RPCs involved are `ListMembers` and `ListRooms`; both currently query Postgres directly with no cache layer.

## Goals

- Prevent API request bursts from exhausting Postgres connection slots.
- Make overload behavior explicit: queue at the API DB pool instead of forcing Postgres connection rejection.
- Add indexes needed by the current read paths before introducing cache.
- Capture enough pool-level evidence in stress verification to identify the next bottleneck.
- Keep the first fix small and reversible.

## Non-Goals

- Do not add Redis or in-memory caching in this phase.
- Do not raise Postgres `max_connections` as the primary fix.
- Do not add a new public metrics endpoint.
- Do not change room or member business behavior.

## Approach

Implement the first production-oriented fix as DB pool controls plus read-path indexes and verification telemetry.

### Database Pool Configuration

Extend app config with database pool settings:

- `DB_MAX_OPEN_CONNS`, default `70`
- `DB_MAX_IDLE_CONNS`, default `20`
- `DB_CONN_MAX_LIFETIME_SECONDS`, default `1800`
- `DB_CONN_MAX_IDLE_TIME_SECONDS`, default `300`

Pass these values into `database.Open` through `database.Config`. After `sql.Open("pgx", cfg.URL)`, apply:

- `db.SetMaxOpenConns(cfg.MaxOpenConns)`
- `db.SetMaxIdleConns(cfg.MaxIdleConns)`
- `db.SetConnMaxLifetime(...)`
- `db.SetConnMaxIdleTime(...)`

Apply settings before `PingContext` so startup validates the same pool behavior used at runtime.

Validation rules:

- `MaxOpenConns` must be positive.
- `MaxIdleConns` must be non-negative.
- `MaxIdleConns` must be less than or equal to `MaxOpenConns`.
- Lifetime and idle-time seconds must be non-negative.

Use validation errors rather than silently clamping misconfiguration.

### Indexes

Add indexes that match the hot read paths:

- `room_members(user_id, room_id)` for `ListRooms`, because that query filters by `user_id` through `HasRoomMembersWith`.
- `rooms(workspace_id, created_at, id)` for room listing ordered by creation time and stable ID tie-breaks.

Defer a new `users` index unless stress or query plans show `ListMembers` becoming the next bottleneck. The current root failure is connection exhaustion, and adding every plausible index now would make the first fix less focused.

### Observability

Do not add a new public endpoint in this phase. Instead:

- Log the effective DB pool config at API startup.
- Add a local-only debug route for `db.Stats()` that is enabled only when `APP_ENV=local`.
- Extend the local stress harness/report to capture `db.Stats()` through that local-only route.
- At minimum, include `MaxOpenConnections`, `OpenConnections`, `InUse`, `Idle`, `WaitCount`, and `WaitDuration` in stress evidence.

The desired post-fix signal is that overload appears as pool waiting or controlled timeout, not Postgres connection rejection.

## Failure Behavior

After the fix:

1. A request enters `ListMembers` or `ListRooms`.
2. Ent asks `database/sql` for a connection.
3. If a pool slot is available, the query runs.
4. If the pool is full, the request waits inside the API process.
5. If the request context times out, the request fails without making Postgres reject a new connection.

This trades uncontrolled 500s for explicit backpressure. At high concurrency, p95 and p99 may rise, but Postgres should remain healthy and the API should not produce `too many clients already` failures.

## Cache Position

Cache is useful, but it is phase two.

Good candidate:

- `ListMembers`, keyed by `workspaceID`, short TTL around 30-60 seconds, invalidated on user/member changes.

Riskier candidate:

- `ListRooms`, keyed by `workspaceID:userID`, because invalidation must account for create room, direct room creation, membership changes, and visibility boundaries.

Cache should be added only after the pool/index fix is measured. Otherwise it can hide the connection problem and add invalidation risk before the baseline is stable.

## Testing Plan

### Unit and Config Tests

- Parse default DB pool env values.
- Parse custom DB pool env values.
- Reject negative or inconsistent values.
- Verify `database.Open` applies pool settings by checking `db.Stats().MaxOpenConnections`.

### Schema and Repository Tests

- Update Ent schema and migration/static coverage for the new indexes.
- Keep existing `ListMembers`, `ListRooms`, and room creation tests passing.

### Runtime Verification

Rerun read RPC ceiling stress with at least these levels:

- `100`
- `107`
- `108`
- `125`
- `150`
- `200`

Record:

- RPS
- p95 and p99 latency
- HTTP status/error count
- API RSS and CPU
- Postgres and Redis Docker stats
- DB pool stats
- Postgres log count for `too many clients already`

## Acceptance Criteria

- `read-rpc-c108` no longer returns HTTP 500 due to Postgres connection exhaustion.
- Postgres logs show zero new `sorry, too many clients already` entries during the rerun.
- API health endpoints remain healthy after stress.
- The report shows whether extra concurrency is waiting on the DB pool through `WaitCount` or `WaitDuration`.
- Existing Go tests pass.

## Rollout Notes

For the current local single-API setup with Postgres `max_connections=100`, start with:

- `DB_MAX_OPEN_CONNS=70`
- `DB_MAX_IDLE_CONNS=20`

For more than one API instance, size the pool as:

`floor((postgres_max_connections - reserved_connections) / api_instance_count)`

Use around 20 reserved connections for admin, migrations, monitoring, and emergency sessions unless production infrastructure defines a different reserve.

Raising Postgres `max_connections` can be considered after measuring the pool-limited baseline, but it should not replace API-side pool limits. Higher connection counts increase Postgres memory use, context switching, lock contention, and failure blast radius.
