package utils

import (
	"sync/atomic"
	"time"
)

// TPSCounter estimates throughput using EWMA.
type TPSCounter struct {
	lastTick int64
	counter  uint64
}

func NewTPSCounter() *TPSCounter { return &TPSCounter{lastTick: time.Now().UnixNano()} }

func (t *TPSCounter) Increment() {
	atomic.AddUint64(&t.counter, 1)
}

func (t *TPSCounter) Snapshot() float64 {
	now := time.Now().UnixNano()
	prev := atomic.SwapInt64(&t.lastTick, now)
	elapsed := float64(now-prev) / float64(time.Second)
	if elapsed == 0 {
		return 0
	}
	count := atomic.SwapUint64(&t.counter, 0)
	return float64(count) / elapsed
}
