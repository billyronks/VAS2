package security

import (
	"context"
	"sync"
	"time"

	"github.com/example/smsc/internal/core"
)

// RateLimiter enforces tenant TPS ceilings using token buckets.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	limit   int
	refill  time.Duration
}

type bucket struct {
	tokens      int
	lastRefill  time.Time
	capacity    int
	refillEvery time.Duration
}

func NewRateLimiter(limit int, refill time.Duration) *RateLimiter {
	return &RateLimiter{buckets: make(map[string]*bucket), limit: limit, refill: refill}
}

func (r *RateLimiter) Name() string { return "rate-limiter" }

// Handle implements core.Handler.
func (r *RateLimiter) Handle(ctx context.Context, msg *core.Message) (*core.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, ok := r.buckets[msg.TenantID]
	if !ok {
		b = &bucket{tokens: r.limit, lastRefill: time.Now(), capacity: r.limit, refillEvery: r.refill}
		r.buckets[msg.TenantID] = b
	}

	now := time.Now()
	elapsed := now.Sub(b.lastRefill)
	if elapsed >= b.refillEvery {
		refillCount := int(elapsed / b.refillEvery)
		b.tokens += refillCount * r.limit
		if b.tokens > b.capacity {
			b.tokens = b.capacity
		}
		b.lastRefill = now
	}

	if b.tokens <= 0 {
		return nil, ErrRateLimited
	}
	b.tokens--
	return msg, nil
}

// ErrRateLimited indicates the message exceeded TPS budget.
var ErrRateLimited = &RateLimitError{Message: "tenant TPS exceeded"}

// RateLimitError provides typed error.
type RateLimitError struct {
	Message string
}

func (r *RateLimitError) Error() string { return r.Message }
