# Goroutine Concurrency Architecture Design

Date: 2026-06-25

## Goal

Use Go concurrency where it improves Panda Meet's service behavior without adding unbounded goroutines or hiding bottlenecks. The design starts with the highest-ROI path, chat realtime fanout, then extends the same bounded pattern to LiveKit/recording side effects and auth observability.

The first implementation phase should make message persistence independent from websocket fanout latency while preserving the existing contract: a successfully sent message is stored in Postgres and can be fetched later even if realtime delivery is dropped under load.

## Current Context

The Go API already gets request-level concurrency from `net/http`; each HTTP/RPC request is handled concurrently by the server runtime. Adding goroutines inside every request would not automatically increase throughput and can make CPU or database pressure worse.

Current explicit concurrency is limited:

- Server lifecycle uses one goroutine to run the HTTP server while the main path waits for shutdown.
- Websocket handling uses a goroutine to observe read/close state.
- Chat hub uses per-subscriber buffered channels and drops realtime events when a subscriber buffer is full.
- Auth login now uses a bounded channel gate to limit bcrypt concurrency rather than spawning extra workers per login.

The design should preserve these bounded patterns and avoid goroutine-per-event or goroutine-per-subscriber fanout.

## Recommended Approach

Use a lightweight concurrency foundation and apply it first to chat realtime fanout.

This means introducing one bounded async event dispatcher around the existing chat `MessagePublisher` interface. The dispatcher owns a fixed worker pool and a bounded queue. It receives persisted chat messages, publishes them to the existing in-process hub from background workers, and exposes counters/log hooks for published, dropped, and failed events.

This is preferable to adding goroutines directly in `SendMessage`, because a worker pool gives fixed memory/scheduler pressure, explicit queue behavior, and a clean shutdown story.

## Phase 1 Scope: Chat Realtime Fanout

### Data Flow

Current flow:

1. `SendMessage` validates input and checks room access.
2. `SendMessage` persists the message.
3. `SendMessage` calls `PublishMessageCreated` inline.
4. The hub fans out to websocket subscribers.
5. The RPC returns the persisted message.

New flow:

1. `SendMessage` validates input and checks room access.
2. `SendMessage` persists the message.
3. `SendMessage` enqueues the persisted message into an async publisher.
4. The RPC returns the persisted message.
5. Background workers consume queued messages.
6. Workers call the downstream hub publisher.
7. The hub fans out to websocket subscribers.

### Components

Keep the existing `MessagePublisher` interface as the service boundary.

Add `AsyncMessagePublisher` in the chat module:

- Implements `MessagePublisher`.
- Wraps a downstream `MessagePublisher`, normally the existing hub.
- Owns a bounded `queue chan Message`.
- Owns a fixed number of workers.
- Starts workers from app composition or constructor, using a lifecycle context.
- Supports graceful shutdown with a bounded drain timeout.
- Tracks publish, drop, and failure counts through a minimal stats/log hook.

The existing `Hub` remains responsible for in-process room subscriber fanout. It should not become a durable queue and should continue to avoid blocking on slow subscribers.

### Default Policy

Configuration:

- `CHAT_EVENT_WORKERS`: default `runtime.GOMAXPROCS(0)`.
- `CHAT_EVENT_QUEUE_SIZE`: default `1024`.
- `CHAT_EVENT_PUBLISH_TIMEOUT_MS`: default `500`.
- `CHAT_EVENT_SHUTDOWN_TIMEOUT_MS`: default `2000`.

Enqueue behavior:

- Enqueue must not block the request path.
- If the queue is full, increment/drop-log the event and return nil to `SendMessage`.
- `SendMessage` must not fail after the message is already persisted just because realtime fanout is saturated.

Worker behavior:

- Workers publish using a background service context, not the request context.
- Each publish gets a short timeout from `CHAT_EVENT_PUBLISH_TIMEOUT_MS`.
- Publish failure increments/logs failure and does not retry forever.
- No goroutine is spawned per message or per subscriber.

## Error Handling

Realtime delivery is best-effort. Postgres is the durable source of truth.

If the async queue is full, the message is already persisted and the client response remains successful. A client that missed realtime delivery can recover by calling `ListMessages`.

If the downstream hub publish fails, the error is recorded but does not affect the original request. The hub currently returns nil, so the initial implementation mainly establishes the error path and metrics contract for future publishers.

If the service is shutting down, new events are rejected or dropped according to the same non-failing policy. Shutdown should prefer a short drain over blocking process exit.

## Shutdown Semantics

The app composition should own the publisher lifecycle.

On startup:

- Construct the hub.
- Wrap it in `AsyncMessagePublisher`.
- Start worker goroutines with the app lifecycle context.
- Pass the async publisher into the chat service.

On cleanup:

- Stop accepting new events.
- Drain queued events until `CHAT_EVENT_SHUTDOWN_TIMEOUT_MS`.
- Stop workers.
- Return cleanup errors only when lifecycle cleanup itself fails unexpectedly; dropped realtime events during shutdown are not fatal.

This requires composing the publisher cleanup with existing app cleanup so database close still happens.

## Testing Plan

Unit tests:

- Enqueue succeeds and worker publishes to a fake downstream publisher.
- Full queue drops realtime events and `PublishMessageCreated` returns nil.
- Publish failure is counted/logged and does not block future events.
- Shutdown drains queued events within the configured timeout.
- Shutdown stops accepting new events.

Service tests:

- `SendMessage` still persists and returns a message when publisher drops.
- `SendMessage` still ignores publisher errors after persistence.

Concurrency checks:

- `go test -race ./internal/modules/chat`.
- Existing websocket tests continue to pass.

Load tests:

- Re-run group send-message stress.
- Compare p95/p99 for `SendMessage`.
- Confirm websocket fanout still receives events under normal load.
- Confirm saturated realtime queue produces drops instead of request timeouts.

## Later Phases

### Phase 2: Recording and LiveKit Side Effects

Apply the bounded worker pattern to external side effects that are safe to run after durable state transitions. Candidate work includes cleanup stops, mark-failed recovery, and retryable LiveKit/S3 operations.

Do not make user-visible state ambiguous. If a request needs a LiveKit result before returning, keep it synchronous with a timeout. Only defer cleanup or recovery tasks that can be retried safely.

### Phase 3: Auth Resilience and Observability

Keep bcrypt login bounded by the existing gate. Do not add goroutine-per-login. Add metrics and client contract polish around overload behavior, including retry-after handling and refresh-first client behavior.

### Phase 4: Hardening

Unify metrics, dashboards, and runbooks for bounded queues. Add stress tests that cover chat fanout, recording cleanup, and login overload under the same standard resource profile.

## Non-Goals

- No durable message broker in phase 1.
- No retry-forever loop for realtime events.
- No goroutine-per-message fanout.
- No bcrypt goroutine pool that increases CPU oversubscription.
- No change to the persisted chat message contract.
- No broad refactor outside the modules touched by the selected phase.

## Success Criteria

Phase 1 is complete when:

- Chat realtime fanout runs through a bounded worker pool.
- `SendMessage` request latency is no longer coupled to hub fanout work.
- Queue saturation is visible through counters/logging and does not fail persisted sends.
- Shutdown drains for a bounded time.
- Unit tests, race tests, and group stress checks pass.
