package pipeline

import (
	"sync"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/firewall"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/metrics"
	"vas/smsc/internal/model"
	"vas/smsc/internal/storage"
)

type Engine struct {
	cfg      config.PipelineConfig
	logger   *logging.Logger
	metrics  *metrics.Server
	stores   *storage.Stores
	firewall *firewall.Engine

	in   chan model.Message
	wg   sync.WaitGroup
	quit chan struct{}
}

func NewEngine(cfg config.PipelineConfig, logger *logging.Logger, metrics *metrics.Server, stores *storage.Stores, fw *firewall.Engine) *Engine {
	return &Engine{
		cfg:      cfg,
		logger:   logger,
		metrics:  metrics,
		stores:   stores,
		firewall: fw,
		in:       make(chan model.Message, cfg.MessageBuffer),
		quit:     make(chan struct{}),
	}
}

func (e *Engine) Start() {
	e.logger.Info("starting pipeline", e.cfg.Workers, "workers")
	for i := 0; i < e.cfg.Workers; i++ {
		e.wg.Add(1)
		go e.worker()
	}
}

func (e *Engine) worker() {
	defer e.wg.Done()
	for {
		select {
		case msg := <-e.in:
			e.process(msg)
		case <-e.quit:
			return
		}
	}
}

func (e *Engine) process(msg model.Message) {
	if msg.ID == "" {
		msg.ID = metrics.GenerateID()
	}

	if err := e.firewall.Evaluate(msg); err != nil {
		e.metrics.IncRejected()
		e.logger.Warn("message rejected", msg.ID, err)
		return
	}

	start := time.Now()
	if err := e.stores.MessageStore.Store(msg); err != nil {
		e.logger.Error("failed to persist message", msg.ID, err)
		return
	}

	e.metrics.IncAccepted()
	e.metrics.ObserveLatency(time.Since(start))
}

func (e *Engine) Submit(msg model.Message) {
	select {
	case e.in <- msg:
	default:
		e.logger.Error("pipeline overloaded", cap(e.in))
	}
}

func (e *Engine) Stop() {
	close(e.quit)
	e.wg.Wait()
}
