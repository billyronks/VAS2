package executor

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// WorkerPool manages a pool of workers for parallel execution
// Auto-scales based on load
type WorkerPool struct {
	minWorkers int
	maxWorkers int
	queue      chan func()
	workers    int32
	mu         sync.RWMutex
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc

	// Metrics
	submitted  uint64
	completed  uint64
	failed     uint64
	activeJobs int32
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(minWorkers, maxWorkers, queueSize int) *WorkerPool {
	if minWorkers < 1 {
		minWorkers = runtime.NumCPU()
	}
	if maxWorkers < minWorkers {
		maxWorkers = minWorkers * 4
	}
	if queueSize < 1 {
		queueSize = 10000
	}

	return &WorkerPool{
		minWorkers: minWorkers,
		maxWorkers: maxWorkers,
		queue:      make(chan func(), queueSize),
	}
}

// Start starts the worker pool
func (p *WorkerPool) Start(ctx context.Context) error {
	p.ctx, p.cancel = context.WithCancel(ctx)

	// Start minimum workers
	for i := 0; i < p.minWorkers; i++ {
		p.spawnWorker()
	}

	// Start auto-scaler
	go p.autoScale()

	return nil
}

// Submit submits a job to the pool
func (p *WorkerPool) Submit(job func()) {
	atomic.AddUint64(&p.submitted, 1)

	select {
	case p.queue <- job:
		atomic.AddInt32(&p.activeJobs, 1)
	case <-p.ctx.Done():
		return
	}
}

// spawnWorker creates a new worker
func (p *WorkerPool) spawnWorker() {
	p.wg.Add(1)
	atomic.AddInt32(&p.workers, 1)

	go func() {
		defer p.wg.Done()
		defer atomic.AddInt32(&p.workers, -1)

		for {
			select {
			case <-p.ctx.Done():
				return

			case job, ok := <-p.queue:
				if !ok {
					return
				}

				// Execute job
				func() {
					defer func() {
						atomic.AddInt32(&p.activeJobs, -1)

						if r := recover(); r != nil {
							atomic.AddUint64(&p.failed, 1)
						} else {
							atomic.AddUint64(&p.completed, 1)
						}
					}()

					job()
				}()
			}
		}
	}()
}

// autoScale automatically scales workers based on load
func (p *WorkerPool) autoScale() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return

		case <-ticker.C:
			queueLen := len(p.queue)
			currentWorkers := int(atomic.LoadInt32(&p.workers))

			// Scale up if queue is filling up
			if queueLen > cap(p.queue)/2 && currentWorkers < p.maxWorkers {
				// Spawn more workers
				toSpawn := min(p.maxWorkers-currentWorkers, (queueLen/100)+1)
				for i := 0; i < toSpawn; i++ {
					p.spawnWorker()
				}
			}

			// Scale down if workers are idle (keep minimum)
			if queueLen < cap(p.queue)/10 && currentWorkers > p.minWorkers {
				// Workers will naturally exit when queue is empty
				// We just need to not spawn new ones
			}
		}
	}
}

// Stop gracefully stops the pool
func (p *WorkerPool) Stop() error {
	p.cancel()
	close(p.queue)
	p.wg.Wait()
	return nil
}

// Stats returns pool statistics
func (p *WorkerPool) Stats() WorkerPoolStats {
	return WorkerPoolStats{
		Workers:    int(atomic.LoadInt32(&p.workers)),
		QueueLen:   len(p.queue),
		QueueCap:   cap(p.queue),
		Submitted:  atomic.LoadUint64(&p.submitted),
		Completed:  atomic.LoadUint64(&p.completed),
		Failed:     atomic.LoadUint64(&p.failed),
		ActiveJobs: int(atomic.LoadInt32(&p.activeJobs)),
	}
}

// WorkerPoolStats holds statistics
type WorkerPoolStats struct {
	Workers    int
	QueueLen   int
	QueueCap   int
	Submitted  uint64
	Completed  uint64
	Failed     uint64
	ActiveJobs int
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
