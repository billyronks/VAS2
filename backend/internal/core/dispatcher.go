package core

import (
	"context"
	"log"
	"sync"
	"time"
)

// Connector abstracts protocol-specific ingestion.
type Connector interface {
	Name() string
	Start(context.Context, chan<- *Message) error
	Stop() error
}

// DeliveryAdapter handles message emission to downstream SMSCs or applications.
type DeliveryAdapter interface {
	Name() string
	Deliver(context.Context, *Message) error
}

// Dispatcher coordinates connectors, pipeline, and delivery adapters.
type Dispatcher struct {
	connectors []Connector
	adapters   map[MessageProtocol]DeliveryAdapter
	pipeline   *Pipeline
	mu         sync.RWMutex
}

// NewDispatcher creates a dispatcher.
func NewDispatcher(pipeline *Pipeline) *Dispatcher {
	return &Dispatcher{pipeline: pipeline, adapters: make(map[MessageProtocol]DeliveryAdapter)}
}

// RegisterConnector registers an ingress connector.
func (d *Dispatcher) RegisterConnector(conn Connector) {
	d.connectors = append(d.connectors, conn)
}

// RegisterAdapter registers a protocol delivery adapter.
func (d *Dispatcher) RegisterAdapter(protocol MessageProtocol, adapter DeliveryAdapter) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.adapters[protocol] = adapter
}

// Start launches connectors and pipeline workers.
func (d *Dispatcher) Start(ctx context.Context) error {
	d.pipeline.Start(ctx)

	for _, conn := range d.connectors {
		connector := conn
		go func() {
			if err := connector.Start(ctx, func() chan<- *Message {
				queue := make(chan *Message, 1024)
				go func() {
					for msg := range queue {
						if err := d.pipeline.Enqueue(msg); err != nil {
							log.Printf("enqueue failed for %s: %v", msg.ID, err)
						}
					}
				}()
				return queue
			}()); err != nil {
				log.Printf("connector %s stopped: %v", connector.Name(), err)
			}
		}()
	}

	go func() {
		for result := range d.pipeline.Results() {
			if result.Error != nil {
				log.Printf("message %s failed: %v", result.MessageID, result.Error)
				continue
			}
			if result.Message == nil {
				continue
			}
			d.mu.RLock()
			adapter := d.adapters[result.Message.Protocol]
			if adapter == nil {
				adapter = d.adapters[ProtocolHTTP]
			}
			d.mu.RUnlock()
			if adapter == nil {
				log.Printf("no adapter for message %s (%s)", result.MessageID, result.Message.Protocol)
				continue
			}
			deliverCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			if err := adapter.Deliver(deliverCtx, result.Message); err != nil {
				log.Printf("adapter delivery failed for %s: %v", result.MessageID, err)
			}
			cancel()
		}
	}()

	return nil
}

// Stop halts processing.
func (d *Dispatcher) Stop() {
	d.pipeline.Stop()
	for _, conn := range d.connectors {
		if err := conn.Stop(); err != nil {
			log.Printf("connector %s stop error: %v", conn.Name(), err)
		}
	}
}
