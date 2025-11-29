package messaging

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

// ErrQueueFull indicates the dispatcher buffer reached capacity.
var ErrQueueFull = errors.New("message queue is full")

// Broker coordinates high-throughput message handling using lock-free
// ring buffers backed by Go channels and worker goroutines.
type Broker struct {
	queue         chan Message
	inflight      atomic.Int64
	maxQueueDepth int
}

// NewBroker constructs a Broker with the provided buffer size.
func NewBroker(size int) *Broker {
	return &Broker{
		queue:         make(chan Message, size),
		maxQueueDepth: size,
	}
}

// Enqueue adds a message to the dispatch queue while keeping track of inflight
// operations for dynamic backpressure.
func (b *Broker) Enqueue(ctx context.Context, msg Message) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if int(b.inflight.Load()) >= b.maxQueueDepth {
		return ErrQueueFull
	}

	select {
	case b.queue <- msg:
		b.inflight.Add(1)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Dequeue returns the next message, blocking until one is available or the
// context is cancelled.
func (b *Broker) Dequeue(ctx context.Context) (Message, error) {
	select {
	case msg := <-b.queue:
		b.inflight.Add(-1)
		return msg, nil
	case <-ctx.Done():
		return Message{}, ctx.Err()
	}
}

// Drain empties the queue for graceful shutdown.
func (b *Broker) Drain(timeout time.Duration) []Message {
	deadline := time.After(timeout)
	var drained []Message
	for {
		select {
		case msg := <-b.queue:
			drained = append(drained, msg)
			b.inflight.Add(-1)
		case <-deadline:
			return drained
		default:
			return drained
		}
	}
}
