package auth

import (
	"context"
	"runtime"
	"sync"
	"time"
)

// LoginBackpressureConfig limits expensive password verification work.
type LoginBackpressureConfig struct {
	MaxConcurrent int
	QueueLimit    int
	QueueTimeout  time.Duration
}

type loginGate struct {
	workers chan struct{}
	slots   chan struct{}
	timeout time.Duration
}

func newLoginGate(config LoginBackpressureConfig) *loginGate {
	maxConcurrent := config.MaxConcurrent
	if maxConcurrent == 0 {
		maxConcurrent = runtime.GOMAXPROCS(0)
	}
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	queueLimit := config.QueueLimit
	if queueLimit < 0 {
		queueLimit = 0
	}
	return &loginGate{
		workers: make(chan struct{}, maxConcurrent),
		slots:   make(chan struct{}, maxConcurrent+queueLimit),
		timeout: config.QueueTimeout,
	}
}

func (g *loginGate) acquire(ctx context.Context) (func(), error) {
	if g == nil {
		return func() {}, nil
	}
	select {
	case g.slots <- struct{}{}:
	default:
		return nil, ErrLoginOverloaded
	}

	releaseSlot := func() {
		<-g.slots
	}
	if g.timeout <= 0 {
		select {
		case g.workers <- struct{}{}:
			return g.release(releaseSlot), nil
		default:
			releaseSlot()
			return nil, ErrLoginOverloaded
		}
	}

	timer := time.NewTimer(g.timeout)
	defer timer.Stop()
	select {
	case g.workers <- struct{}{}:
		return g.release(releaseSlot), nil
	case <-ctx.Done():
		releaseSlot()
		return nil, ctx.Err()
	case <-timer.C:
		releaseSlot()
		return nil, ErrLoginOverloaded
	}
}

func (g *loginGate) release(releaseSlot func()) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			<-g.workers
			releaseSlot()
		})
	}
}
