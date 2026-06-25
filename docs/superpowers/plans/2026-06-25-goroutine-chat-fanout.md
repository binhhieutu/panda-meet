# Goroutine Chat Fanout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build bounded goroutine-based async chat realtime fanout so persisted sends are not coupled to websocket fanout saturation.

**Architecture:** Add `AsyncMessagePublisher` in the chat module as a bounded queue plus fixed worker pool wrapping the existing `MessagePublisher` hub. Wire chat runtime to pass the async publisher into `chat.Service` while websocket subscriptions still use the hub directly. Config exposes worker count, queue size, publish timeout, and shutdown timeout with safe defaults.

**Tech Stack:** Go, `context`, channels, `sync`, `runtime.GOMAXPROCS`, existing ConnectRPC/chat modules, existing Node stress harness.

---

## File Structure

- Create `apps/api/internal/modules/chat/async_publisher.go`: bounded async publisher implementation, stats snapshot, lifecycle methods.
- Create `apps/api/internal/modules/chat/async_publisher_test.go`: unit tests for enqueue, drop, publish failure, shutdown, and race-safe behavior.
- Modify `apps/api/internal/config/config.go`: add chat event worker/queue/timeout config fields and validation.
- Modify `apps/api/internal/config/config_test.go`: defaults, env override, invalid config tests.
- Modify `apps/api/internal/config/config_test_helpers_test.go`: update `validConfig` defaults.
- Modify `apps/api/internal/app/app_composition_chat.go`: construct async publisher and return cleanup.
- Modify `apps/api/internal/app/app_composition.go`: pass config into chat runtime and compose chat cleanup with DB cleanup.
- Modify `apps/api/internal/app/app_composition_chat_test.go`: verify cleanup still runs and chat handlers receive valid dependencies.
- Use existing `.omx/goals/performance/goroutine-chat-fanout/evaluator.sh`: final evaluator command.

## Task 1: Async Message Publisher

**Files:**
- Create: `apps/api/internal/modules/chat/async_publisher.go`
- Create: `apps/api/internal/modules/chat/async_publisher_test.go`

- [x] **Step 1: Write failing test for worker publishing**

Create `apps/api/internal/modules/chat/async_publisher_test.go` with:

```go
package chat

import (
	"context"
	"sync"
	"testing"
	"time"
)

type recordingPublisher struct {
	mu       sync.Mutex
	calls    int
	messages []Message
	err      error
}

func (p *recordingPublisher) PublishMessageCreated(_ context.Context, message Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	p.messages = append(p.messages, message)
	return p.err
}

func (p *recordingPublisher) snapshot() (int, []Message) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls, append([]Message(nil), p.messages...)
}

func TestAsyncMessagePublisherPublishesQueuedMessages(t *testing.T) {
	downstream := &recordingPublisher{}
	publisher := NewAsyncMessagePublisher(AsyncMessagePublisherConfig{
		Downstream:     downstream,
		Workers:        1,
		QueueSize:      4,
		PublishTimeout: time.Second,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	publisher.Start(ctx)
	t.Cleanup(func() { _ = publisher.Shutdown(context.Background()) })

	message := testChatMessage(testRoomID)
	if err := publisher.PublishMessageCreated(context.Background(), message); err != nil {
		t.Fatalf("PublishMessageCreated() error = %v", err)
	}

	waitForAsyncPublisher(t, downstream, 1)
	_, messages := downstream.snapshot()
	if messages[0] != message {
		t.Fatalf("published message = %#v, want %#v", messages[0], message)
	}
	if stats := publisher.Stats(); stats.Enqueued != 1 || stats.Published != 1 || stats.Dropped != 0 || stats.Failed != 0 {
		t.Fatalf("Stats() = %#v, want one enqueued/published", stats)
	}
}
```

- [x] **Step 2: Run test to verify it fails**

Run:

```bash
cd apps/api
go test ./internal/modules/chat -run TestAsyncMessagePublisherPublishesQueuedMessages -count=1
```

Expected: FAIL because `NewAsyncMessagePublisher`, `AsyncMessagePublisherConfig`, `Start`, `Shutdown`, and `Stats` do not exist.

- [x] **Step 3: Implement minimal async publisher**

Create `apps/api/internal/modules/chat/async_publisher.go` with:

```go
package chat

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const (
	DefaultChatEventQueueSize         = 1024
	DefaultChatEventPublishTimeout    = 500 * time.Millisecond
	DefaultChatEventShutdownTimeout   = 2 * time.Second
)

type AsyncMessagePublisherConfig struct {
	Downstream     MessagePublisher
	Workers        int
	QueueSize      int
	PublishTimeout time.Duration
}

type AsyncMessagePublisherStats struct {
	Enqueued  uint64
	Published uint64
	Dropped   uint64
	Failed    uint64
}

type AsyncMessagePublisher struct {
	downstream     MessagePublisher
	queue          chan Message
	publishTimeout time.Duration
	ctx            context.Context
	cancel         context.CancelFunc
	workers        int
	startOnce      sync.Once
	shutdownOnce   sync.Once
	wg             sync.WaitGroup
	closed         atomic.Bool
	enqueued       atomic.Uint64
	published      atomic.Uint64
	dropped        atomic.Uint64
	failed         atomic.Uint64
}

func NewAsyncMessagePublisher(config AsyncMessagePublisherConfig) *AsyncMessagePublisher {
	workers := config.Workers
	if workers == 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	if workers < 1 {
		workers = 1
	}
	queueSize := config.QueueSize
	if queueSize <= 0 {
		queueSize = DefaultChatEventQueueSize
	}
	publishTimeout := config.PublishTimeout
	if publishTimeout <= 0 {
		publishTimeout = DefaultChatEventPublishTimeout
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &AsyncMessagePublisher{
		downstream: config.Downstream,
		queue: make(chan Message, queueSize),
		publishTimeout: publishTimeout,
		ctx: ctx,
		cancel: cancel,
		workers: workers,
	}
}

func (p *AsyncMessagePublisher) Start(ctx context.Context) {
	if p == nil {
		return
	}
	p.startOnce.Do(func() {
		for i := 0; i < p.workers; i++ {
			p.wg.Add(1)
			go p.worker(ctx)
		}
	})
}

func (p *AsyncMessagePublisher) PublishMessageCreated(_ context.Context, message Message) error {
	if p == nil || p.downstream == nil || p.closed.Load() {
		return nil
	}
	select {
	case p.queue <- message:
		p.enqueued.Add(1)
	default:
		p.dropped.Add(1)
	}
	return nil
}

func (p *AsyncMessagePublisher) Shutdown(ctx context.Context) error {
	if p == nil {
		return nil
	}
	p.shutdownOnce.Do(func() {
		p.closed.Store(true)
		p.cancel()
	})
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *AsyncMessagePublisher) Stats() AsyncMessagePublisherStats {
	if p == nil {
		return AsyncMessagePublisherStats{}
	}
	return AsyncMessagePublisherStats{
		Enqueued: p.enqueued.Load(),
		Published: p.published.Load(),
		Dropped: p.dropped.Load(),
		Failed: p.failed.Load(),
	}
}

func (p *AsyncMessagePublisher) worker(parent context.Context) {
	defer p.wg.Done()
	for {
		select {
		case <-parent.Done():
			p.drain()
			return
		case <-p.ctx.Done():
			p.drain()
			return
		case message := <-p.queue:
			p.publish(message)
		}
	}
}

func (p *AsyncMessagePublisher) drain() {
	for {
		select {
		case message := <-p.queue:
			p.publish(message)
		default:
			return
		}
	}
}

func (p *AsyncMessagePublisher) publish(message Message) {
	if p.downstream == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), p.publishTimeout)
	defer cancel()
	if err := p.downstream.PublishMessageCreated(ctx, message); err != nil && !errors.Is(err, context.Canceled) {
		p.failed.Add(1)
		return
	}
	p.published.Add(1)
}
```

- [x] **Step 4: Run test to verify it passes**

Run:

```bash
cd apps/api
go test ./internal/modules/chat -run TestAsyncMessagePublisherPublishesQueuedMessages -count=1
```

Expected: PASS.

- [x] **Step 5: Add tests for drop, failure, and shutdown**

Append to `apps/api/internal/modules/chat/async_publisher_test.go`:

```go
type blockingPublisher struct {
	release chan struct{}
}

func (p *blockingPublisher) PublishMessageCreated(ctx context.Context, message Message) error {
	select {
	case <-p.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestAsyncMessagePublisherDropsWhenQueueIsFull(t *testing.T) {
	downstream := &blockingPublisher{release: make(chan struct{})}
	publisher := NewAsyncMessagePublisher(AsyncMessagePublisherConfig{
		Downstream:     downstream,
		Workers:        1,
		QueueSize:      1,
		PublishTimeout: time.Minute,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	publisher.Start(ctx)
	t.Cleanup(func() {
		close(downstream.release)
		_ = publisher.Shutdown(context.Background())
	})

	for i := 0; i < 3; i++ {
		if err := publisher.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
			t.Fatalf("PublishMessageCreated() error = %v", err)
		}
	}

	waitForDrop(t, publisher)
	if stats := publisher.Stats(); stats.Dropped == 0 {
		t.Fatalf("Stats() = %#v, want at least one dropped event", stats)
	}
}

func TestAsyncMessagePublisherCountsPublishFailures(t *testing.T) {
	downstream := &recordingPublisher{err: context.DeadlineExceeded}
	publisher := NewAsyncMessagePublisher(AsyncMessagePublisherConfig{
		Downstream:     downstream,
		Workers:        1,
		QueueSize:      4,
		PublishTimeout: time.Second,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	publisher.Start(ctx)
	t.Cleanup(func() { _ = publisher.Shutdown(context.Background()) })

	if err := publisher.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
		t.Fatalf("PublishMessageCreated() error = %v", err)
	}

	waitForFailure(t, publisher)
	if stats := publisher.Stats(); stats.Failed != 1 || stats.Published != 0 {
		t.Fatalf("Stats() = %#v, want one failed publish", stats)
	}
}

func TestAsyncMessagePublisherShutdownDrainsQueue(t *testing.T) {
	downstream := &recordingPublisher{}
	publisher := NewAsyncMessagePublisher(AsyncMessagePublisherConfig{
		Downstream:     downstream,
		Workers:        1,
		QueueSize:      4,
		PublishTimeout: time.Second,
	})
	ctx, cancel := context.WithCancel(context.Background())
	publisher.Start(ctx)
	for i := 0; i < 3; i++ {
		if err := publisher.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
			t.Fatalf("PublishMessageCreated() error = %v", err)
		}
	}
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), time.Second)
	defer shutdownCancel()
	if err := publisher.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if stats := publisher.Stats(); stats.Published != stats.Enqueued {
		t.Fatalf("Stats() = %#v, want all enqueued events published before shutdown", stats)
	}
}

func waitForAsyncPublisher(t *testing.T, downstream *recordingPublisher, wantCalls int) {
	t.Helper()
	deadline := time.After(time.Second)
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		calls, _ := downstream.snapshot()
		if calls >= wantCalls {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for %d publish calls", wantCalls)
		case <-ticker.C:
		}
	}
}

func waitForDrop(t *testing.T, publisher *AsyncMessagePublisher) {
	t.Helper()
	deadline := time.After(time.Second)
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if publisher.Stats().Dropped > 0 {
			return
		}
		select {
		case <-deadline:
			t.Fatal("timed out waiting for dropped event")
		case <-ticker.C:
		}
	}
}

func waitForFailure(t *testing.T, publisher *AsyncMessagePublisher) {
	t.Helper()
	deadline := time.After(time.Second)
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if publisher.Stats().Failed > 0 {
			return
		}
		select {
		case <-deadline:
			t.Fatal("timed out waiting for failed publish")
		case <-ticker.C:
		}
	}
}
```

- [x] **Step 6: Run async publisher tests**

Run:

```bash
cd apps/api
go test ./internal/modules/chat -run AsyncMessagePublisher -count=1
```

Expected: PASS.

## Task 2: Chat Event Config

**Files:**
- Modify: `apps/api/internal/config/config.go`
- Modify: `apps/api/internal/config/config_test.go`
- Modify: `apps/api/internal/config/config_test_helpers_test.go`

- [x] **Step 1: Write failing config tests**

Add tests to `apps/api/internal/config/config_test.go`:

```go
func TestLoadDefaultsChatEventConfig(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ChatEventWorkers != 0 {
		t.Fatalf("ChatEventWorkers = %d, want 0", cfg.ChatEventWorkers)
	}
	if cfg.ChatEventQueueSize != 1024 {
		t.Fatalf("ChatEventQueueSize = %d, want 1024", cfg.ChatEventQueueSize)
	}
	if cfg.ChatEventPublishTimeoutMillis != 500 {
		t.Fatalf("ChatEventPublishTimeoutMillis = %d, want 500", cfg.ChatEventPublishTimeoutMillis)
	}
	if cfg.ChatEventShutdownTimeoutMillis != 2000 {
		t.Fatalf("ChatEventShutdownTimeoutMillis = %d, want 2000", cfg.ChatEventShutdownTimeoutMillis)
	}
}

func TestLoadUsesChatEventEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("CHAT_EVENT_WORKERS", "4")
	t.Setenv("CHAT_EVENT_QUEUE_SIZE", "2048")
	t.Setenv("CHAT_EVENT_PUBLISH_TIMEOUT_MS", "750")
	t.Setenv("CHAT_EVENT_SHUTDOWN_TIMEOUT_MS", "3000")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ChatEventWorkers != 4 {
		t.Fatalf("ChatEventWorkers = %d, want 4", cfg.ChatEventWorkers)
	}
	if cfg.ChatEventQueueSize != 2048 {
		t.Fatalf("ChatEventQueueSize = %d, want 2048", cfg.ChatEventQueueSize)
	}
	if cfg.ChatEventPublishTimeoutMillis != 750 {
		t.Fatalf("ChatEventPublishTimeoutMillis = %d, want 750", cfg.ChatEventPublishTimeoutMillis)
	}
	if cfg.ChatEventShutdownTimeoutMillis != 3000 {
		t.Fatalf("ChatEventShutdownTimeoutMillis = %d, want 3000", cfg.ChatEventShutdownTimeoutMillis)
	}
}

func TestValidateRejectsInvalidChatEventConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"negative workers":          func(cfg *Config) { cfg.ChatEventWorkers = -1 },
		"non-positive queue size":   func(cfg *Config) { cfg.ChatEventQueueSize = 0 },
		"negative publish timeout":  func(cfg *Config) { cfg.ChatEventPublishTimeoutMillis = -1 },
		"negative shutdown timeout": func(cfg *Config) { cfg.ChatEventShutdownTimeoutMillis = -1 },
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig()
			mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
	}
}
```

- [x] **Step 2: Run config tests to verify fail**

Run:

```bash
cd apps/api
go test ./internal/config -run ChatEvent -count=1
```

Expected: FAIL because the `Config` fields and validation do not exist.

- [x] **Step 3: Add config fields and validation**

Modify `Config` in `apps/api/internal/config/config.go`:

```go
ChatEventWorkers               int `env:"CHAT_EVENT_WORKERS" envDefault:"0"`
ChatEventQueueSize             int `env:"CHAT_EVENT_QUEUE_SIZE" envDefault:"1024"`
ChatEventPublishTimeoutMillis  int `env:"CHAT_EVENT_PUBLISH_TIMEOUT_MS" envDefault:"500"`
ChatEventShutdownTimeoutMillis int `env:"CHAT_EVENT_SHUTDOWN_TIMEOUT_MS" envDefault:"2000"`
```

Call this from `Validate` after auth login validation:

```go
if err := validateChatEventConfig(*c); err != nil {
	return err
}
```

Add:

```go
func validateChatEventConfig(c Config) error {
	if c.ChatEventWorkers < 0 {
		return errors.New("CHAT_EVENT_WORKERS must be non-negative")
	}
	if c.ChatEventQueueSize <= 0 {
		return errors.New("CHAT_EVENT_QUEUE_SIZE must be positive")
	}
	if c.ChatEventPublishTimeoutMillis < 0 {
		return errors.New("CHAT_EVENT_PUBLISH_TIMEOUT_MS must be non-negative")
	}
	if c.ChatEventShutdownTimeoutMillis < 0 {
		return errors.New("CHAT_EVENT_SHUTDOWN_TIMEOUT_MS must be non-negative")
	}
	return nil
}
```

Update `validConfig()` in `apps/api/internal/config/config_test_helpers_test.go` with the same default values.

- [x] **Step 4: Run config tests**

Run:

```bash
cd apps/api
go test ./internal/config -count=1
```

Expected: PASS.

## Task 3: App Runtime Wiring and Cleanup

**Files:**
- Modify: `apps/api/internal/app/app_composition_chat.go`
- Modify: `apps/api/internal/app/app_composition.go`
- Modify: `apps/api/internal/app/app_composition_chat_test.go`

- [x] **Step 1: Write failing app composition test**

Add to `apps/api/internal/app/app_composition_chat_test.go`:

```go
func TestComposeAppClosesAsyncChatPublisherOnCleanup(t *testing.T) {
	fakeDB := &fakeAppDatabase{client: &ent.Client{}}
	cfg := testCompositionConfig()
	cfg.ChatEventWorkers = 1
	cfg.ChatEventQueueSize = 4
	cfg.ChatEventPublishTimeoutMillis = 100
	cfg.ChatEventShutdownTimeoutMillis = 100

	_, cleanup, err := composeApp(context.Background(), cfg, testLogger(), runtimeDeps{
		openDatabase: openFakeAppDatabase(fakeDB),
	})
	if err != nil {
		t.Fatalf("composeApp() error = %v", err)
	}
	if err := cleanup(); err != nil {
		t.Fatalf("cleanup() error = %v", err)
	}
	if fakeDB.closeCalls != 1 {
		t.Fatalf("database close calls = %d, want 1", fakeDB.closeCalls)
	}
}
```

- [x] **Step 2: Run app test to verify fail**

Run:

```bash
cd apps/api
go test ./internal/app -run TestComposeAppClosesAsyncChatPublisherOnCleanup -count=1
```

Expected: FAIL because config fields may not be wired and chat runtime cleanup does not exist yet.

- [x] **Step 3: Wire async publisher into chat runtime**

Modify `chatRuntime` in `apps/api/internal/app/app_composition_chat.go`:

```go
type chatRuntime struct {
	rpcPath    string
	rpcHandler http.Handler
	wsPath     string
	wsHandler  http.Handler
	cleanup    func() error
}
```

Change `newChatRuntime` signature to include `cfg config.Config` and construct:

```go
hub := chatmodule.NewHub()
publisher := chatmodule.NewAsyncMessagePublisher(chatmodule.AsyncMessagePublisherConfig{
	Downstream: hub,
	Workers: cfg.ChatEventWorkers,
	QueueSize: cfg.ChatEventQueueSize,
	PublishTimeout: time.Duration(cfg.ChatEventPublishTimeoutMillis) * time.Millisecond,
})
publisher.Start(ctx)
service, err := newChatService(authClient, roomRepository, publisher)
```

Return cleanup:

```go
cleanup := func() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.ChatEventShutdownTimeoutMillis)*time.Millisecond)
	defer cancel()
	return publisher.Shutdown(shutdownCtx)
}
```

Keep websocket handler using `hub`, not the async wrapper.

- [x] **Step 4: Compose chat cleanup with database cleanup**

Modify `composeApp` in `apps/api/internal/app/app_composition.go`:

```go
chat, err := newChatRuntime(ctx, cfg, authClient, roomRepository, roomService, tokenMaker, deps)
```

After chat construction succeeds, cleanup should join publisher shutdown and database close:

```go
cleanup := func() error {
	return errors.Join(chat.cleanup(), db.Close())
}
```

Guard nil cleanup in `chatRuntime` by setting no-op cleanup on return when needed.

- [x] **Step 5: Run app tests**

Run:

```bash
cd apps/api
go test ./internal/app -count=1
```

Expected: PASS.

## Task 4: Verification and Performance Goal Completion

**Files:**
- Use: `.omx/goals/performance/goroutine-chat-fanout/evaluator.sh`
- Use: `.omx/goals/performance/goroutine-chat-fanout/state.json`

- [x] **Step 1: Run focused backend tests**

Run:

```bash
cd apps/api
go test -count=1 ./internal/modules/chat ./internal/app ./internal/config
go test -race -count=1 ./internal/modules/chat
go vet ./...
```

Expected: PASS.

- [x] **Step 2: Rebuild and restart local standard API**

Run the same local standard profile used for previous stress runs after rebuilding the API binary/image. The running container must expose `127.0.0.1:8080` and pass:

```bash
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/healthz
```

Expected: `ready` and `ok`.

- [x] **Step 3: Run performance evaluator**

Run:

```bash
rtk proxy bash .omx/goals/performance/goroutine-chat-fanout/evaluator.sh
```

Expected: PASS output including the latest stress report path and send-message p99 values through `send-message-c250`.

- [x] **Step 4: Record performance-goal checkpoint**

Run:

```bash
rtk omx performance-goal checkpoint --slug goroutine-chat-fanout --status pass --evidence "chat/app/config tests passed, chat race passed, evaluator stress reached send-message c250 with zero failures and p99 below 1000ms"
```

Expected: `.omx/goals/performance/goroutine-chat-fanout/state.json` has `lastValidation.status` set to `pass`.

- [x] **Step 5: Complete Codex and OMX goals**

After the completion audit confirms the implementation matches the spec and evaluator contract:

1. Call `update_goal({status: "complete"})`.
2. Call `get_goal`.
3. Save the returned JSON snapshot to `.omx/goals/performance/goroutine-chat-fanout/codex-goal-complete.json`.
4. Run:

```bash
rtk omx performance-goal complete --slug goroutine-chat-fanout --evidence "bounded async chat fanout implemented and evaluator passed" --codex-goal-json .omx/goals/performance/goroutine-chat-fanout/codex-goal-complete.json
```

Expected: OMX performance goal status is `complete`.
