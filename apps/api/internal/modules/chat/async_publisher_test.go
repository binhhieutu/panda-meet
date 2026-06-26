package chat

import (
	"context"
	"errors"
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

func TestAsyncMessagePublisherDropsWhenQueueIsFull(t *testing.T) {
	downstream := &blockingPublisher{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	publisher := NewAsyncMessagePublisher(AsyncMessagePublisherConfig{
		Downstream:     downstream,
		Workers:        1,
		QueueSize:      1,
		PublishTimeout: time.Second,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	publisher.Start(ctx)
	released := false
	t.Cleanup(func() {
		if !released {
			close(downstream.release)
		}
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), time.Second)
		defer shutdownCancel()
		_ = publisher.Shutdown(shutdownCtx)
	})

	if err := publisher.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
		t.Fatalf("PublishMessageCreated() first error = %v", err)
	}
	waitForBlockingPublisher(t, downstream)
	if err := publisher.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
		t.Fatalf("PublishMessageCreated() second error = %v", err)
	}
	if err := publisher.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
		t.Fatalf("PublishMessageCreated() third error = %v", err)
	}

	if stats := publisher.Stats(); stats.Enqueued != 2 || stats.Dropped != 1 {
		t.Fatalf("Stats() = %#v, want two enqueued and one dropped", stats)
	}
	close(downstream.release)
	released = true
	waitForAsyncPublisherStats(t, publisher, func(stats AsyncMessagePublisherStats) bool {
		return stats.Published == 2
	})
}

func TestAsyncMessagePublisherRecordsPublishFailures(t *testing.T) {
	downstream := &recordingPublisher{err: errors.New("publish failed")}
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

	waitForAsyncPublisherStats(t, publisher, func(stats AsyncMessagePublisherStats) bool {
		return stats.Enqueued == 1 && stats.Failed == 1
	})
	if stats := publisher.Stats(); stats.Published != 0 || stats.Dropped != 0 {
		t.Fatalf("Stats() = %#v, want one failed publish only", stats)
	}
}

func TestAsyncMessagePublisherShutdownDrainsQueuedMessages(t *testing.T) {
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

	for i := 0; i < 3; i++ {
		if err := publisher.PublishMessageCreated(context.Background(), testChatMessage(testRoomID)); err != nil {
			t.Fatalf("PublishMessageCreated(%d) error = %v", i, err)
		}
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), time.Second)
	defer shutdownCancel()
	if err := publisher.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if calls, _ := downstream.snapshot(); calls != 3 {
		t.Fatalf("downstream calls = %d, want 3", calls)
	}
	if stats := publisher.Stats(); stats.Enqueued != 3 || stats.Published != 3 || stats.Dropped != 0 || stats.Failed != 0 {
		t.Fatalf("Stats() = %#v, want three drained publishes", stats)
	}
}

type blockingPublisher struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (p *blockingPublisher) PublishMessageCreated(_ context.Context, _ Message) error {
	p.once.Do(func() { close(p.started) })
	<-p.release
	return nil
}

func waitForAsyncPublisher(t *testing.T, publisher *recordingPublisher, calls int) {
	t.Helper()
	deadline := time.After(time.Second)
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		got, _ := publisher.snapshot()
		if got >= calls {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for %d publish calls, got %d", calls, got)
		case <-tick.C:
		}
	}
}

func waitForBlockingPublisher(t *testing.T, publisher *blockingPublisher) {
	t.Helper()
	select {
	case <-publisher.started:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for downstream publish to start")
	}
}

func waitForAsyncPublisherStats(t *testing.T, publisher *AsyncMessagePublisher, done func(AsyncMessagePublisherStats) bool) {
	t.Helper()
	deadline := time.After(time.Second)
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		stats := publisher.Stats()
		if done(stats) {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for async publisher stats, last stats = %#v", stats)
		case <-tick.C:
		}
	}
}
