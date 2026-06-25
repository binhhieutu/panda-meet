package chat

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const (
	DefaultChatEventQueueSize       = 1024
	DefaultChatEventPublishTimeout  = 500 * time.Millisecond
	DefaultChatEventShutdownTimeout = 2 * time.Second
)

// AsyncMessagePublisherConfig configures a bounded background fanout publisher.
type AsyncMessagePublisherConfig struct {
	Downstream     MessagePublisher
	Workers        int
	QueueSize      int
	PublishTimeout time.Duration
}

// AsyncMessagePublisherStats is a point-in-time snapshot of publisher counters.
type AsyncMessagePublisherStats struct {
	Enqueued  uint64
	Published uint64
	Dropped   uint64
	Failed    uint64
}

// AsyncMessagePublisher decouples persisted sends from realtime fanout.
type AsyncMessagePublisher struct {
	downstream     MessagePublisher
	queue          chan Message
	publishTimeout time.Duration
	workers        int

	ctx          context.Context
	cancel       context.CancelFunc
	startOnce    sync.Once
	shutdownOnce sync.Once
	wg           sync.WaitGroup
	closed       atomic.Bool

	enqueued  atomic.Uint64
	published atomic.Uint64
	dropped   atomic.Uint64
	failed    atomic.Uint64
}

// NewAsyncMessagePublisher creates a bounded async publisher.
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
		downstream:     config.Downstream,
		queue:          make(chan Message, queueSize),
		publishTimeout: publishTimeout,
		workers:        workers,
		ctx:            ctx,
		cancel:         cancel,
	}
}

// Start launches the fixed worker pool. Repeated calls are ignored.
func (p *AsyncMessagePublisher) Start(ctx context.Context) {
	if p == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	p.startOnce.Do(func() {
		for i := 0; i < p.workers; i++ {
			p.wg.Add(1)
			go p.worker(ctx)
		}
	})
}

// PublishMessageCreated enqueues a persisted message without blocking callers.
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

// Shutdown stops accepting new messages and waits for workers to drain queued work.
func (p *AsyncMessagePublisher) Shutdown(ctx context.Context) error {
	if p == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	p.shutdownOnce.Do(func() {
		p.closed.Store(true)
		p.cancel()
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.wg.Wait()
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Stats returns the current publisher counters.
func (p *AsyncMessagePublisher) Stats() AsyncMessagePublisherStats {
	if p == nil {
		return AsyncMessagePublisherStats{}
	}
	return AsyncMessagePublisherStats{
		Enqueued:  p.enqueued.Load(),
		Published: p.published.Load(),
		Dropped:   p.dropped.Load(),
		Failed:    p.failed.Load(),
	}
}

func (p *AsyncMessagePublisher) worker(ctx context.Context) {
	defer p.wg.Done()
	for {
		select {
		case message := <-p.queue:
			p.publish(message)
		case <-p.ctx.Done():
			p.drain()
			return
		case <-ctx.Done():
			p.drain()
			return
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
	ctx, cancel := context.WithTimeout(context.Background(), p.publishTimeout)
	defer cancel()
	if err := p.downstream.PublishMessageCreated(ctx, message); err != nil {
		p.failed.Add(1)
		return
	}
	p.published.Add(1)
}
