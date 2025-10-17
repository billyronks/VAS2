package core

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

// Pipeline orchestrates handler execution using worker pools.
type Pipeline struct {
	handlers []Handler
	queue    chan *Message
	workers  int
	wg       sync.WaitGroup
	results  chan DeliveryResult
	shutdown chan struct{}
}

// NewPipeline constructs a pipeline tuned for a target TPS.
func NewPipeline(queueSize, workers int) *Pipeline {
	return &Pipeline{
		queue:    make(chan *Message, queueSize),
		workers:  workers,
		results:  make(chan DeliveryResult, queueSize),
		shutdown: make(chan struct{}),
	}
}

// Use appends a handler to the pipeline.
func (p *Pipeline) Use(handler Handler) {
	p.handlers = append(p.handlers, handler)
}

// Enqueue submits a message for processing.
func (p *Pipeline) Enqueue(msg *Message) error {
	select {
	case <-p.shutdown:
		return errors.New("pipeline shutting down")
	case p.queue <- msg:
		return nil
	default:
		return errors.New("pipeline queue full")
	}
}

// Results exposes processed delivery results channel.
func (p *Pipeline) Results() <-chan DeliveryResult {
	return p.results
}

// Start begins worker goroutines.
func (p *Pipeline) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go func(workerID int) {
			defer p.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case <-p.shutdown:
					return
				case msg := <-p.queue:
					if msg == nil {
						continue
					}
					start := time.Now()
					updated := msg
					var err error
					for _, handler := range p.handlers {
						updated, err = handler.Handle(ctx, updated)
						if err != nil {
							log.Printf("handler %s failed: %v", handler.Name(), err)
							p.results <- DeliveryResult{MessageID: msg.ID, Status: "failed", Error: err, Latency: time.Since(start), Message: msg}
							goto next
						}
						if updated == nil {
							p.results <- DeliveryResult{MessageID: msg.ID, Status: "dropped", Latency: time.Since(start), Message: msg}
							goto next
						}
					}
					p.results <- DeliveryResult{MessageID: msg.ID, Status: "delivered", Latency: time.Since(start), Message: updated}
				next:
				}
			}
		}(i)
	}
}

// Stop gracefully terminates the pipeline.
func (p *Pipeline) Stop() {
	close(p.shutdown)
	p.wg.Wait()
	close(p.results)
}
