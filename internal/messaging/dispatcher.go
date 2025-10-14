package messaging

import (
	"context"
	"log"
	"math/rand"
	"sync"
	"time"
)

// Dispatcher streams messages from the broker to downstream protocol handlers.
type Dispatcher struct {
	broker      *Broker
	middlewares []Middleware
	handlers    []Handler
	wg          sync.WaitGroup
}

// Middleware represents a pluggable function executed before message delivery.
type Middleware func(context.Context, Message) (Message, error)

// Handler consumes messages after middleware execution.
type Handler interface {
	Handle(context.Context, Message) error
	Name() string
}

// NewDispatcher constructs a Dispatcher bound to a broker.
func NewDispatcher(broker *Broker) *Dispatcher {
	return &Dispatcher{broker: broker}
}

// Use registers middleware executed sequentially.
func (d *Dispatcher) Use(m Middleware) {
	d.middlewares = append(d.middlewares, m)
}

// Register attaches a delivery handler.
func (d *Dispatcher) Register(h Handler) {
	d.handlers = append(d.handlers, h)
}

// Start boots the worker pool using the provided concurrency factor.
func (d *Dispatcher) Start(ctx context.Context, concurrency int) {
	for i := 0; i < concurrency; i++ {
		d.wg.Add(1)
		go d.worker(ctx, i)
	}
}

// Wait blocks until all workers exit.
func (d *Dispatcher) Wait() {
	d.wg.Wait()
}

func (d *Dispatcher) worker(ctx context.Context, id int) {
	defer d.wg.Done()
	for {
		msg, err := d.broker.Dequeue(ctx)
		if err != nil {
			return
		}

		nextMsg := msg
		skip := false
		for _, middleware := range d.middlewares {
			processed, err := middleware(ctx, nextMsg)
			if err != nil {
				log.Printf("dispatcher middleware error: %v", err)
				skip = true
				break
			}
			nextMsg = processed
		}

		if skip {
			if ctx.Err() != nil {
				return
			}
			continue
		}

		if len(d.handlers) == 0 {
			log.Printf("dispatcher worker %d dropped message %s: no handlers", id, msg.ID)
			continue
		}

		// simple sharding to balance load.
		handler := d.handlers[rand.Intn(len(d.handlers))]
		if err := handler.Handle(ctx, nextMsg); err != nil {
			log.Printf("dispatcher handler %s error: %v", handler.Name(), err)
		}

		if ctx.Err() != nil {
			return
		}
	}
}

// LoggingMiddleware prints message metadata at high volume without blocking.
func LoggingMiddleware() Middleware {
	return func(ctx context.Context, msg Message) (Message, error) {
		select {
		case <-ctx.Done():
			return msg, ctx.Err()
		default:
			log.Printf("msg %s tenant=%s dir=%s protocol=%s", msg.ID, msg.TenantID, msg.Direction, msg.Protocol)
			return msg, nil
		}
	}
}

// LatencyInjector simulates downstream protocol variance for load testing.
func LatencyInjector(max time.Duration) Middleware {
	return func(ctx context.Context, msg Message) (Message, error) {
		jitter := time.Duration(rand.Int63n(int64(max)))
		timer := time.NewTimer(jitter)
		select {
		case <-ctx.Done():
			timer.Stop()
			return msg, ctx.Err()
		case <-timer.C:
			return msg, nil
		}
	}
}
