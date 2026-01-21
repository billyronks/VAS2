package messaging

import (
	"context"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// DynamicProducer manages writers for multiple topics
type DynamicProducer struct {
	brokers []string
	writers map[string]*kafka.Writer
	mu      sync.RWMutex
}

// NewDynamicProducer creates a producer that can publish to any topic
func NewDynamicProducer(brokers []string) *DynamicProducer {
	return &DynamicProducer{
		brokers: brokers,
		writers: make(map[string]*kafka.Writer),
	}
}

// getOrCreateWriter returns existing writer or creates new one
func (p *DynamicProducer) getOrCreateWriter(topic string) *kafka.Writer {
	p.mu.RLock()
	w, exists := p.writers[topic]
	p.mu.RUnlock()
	
	if exists {
		return w
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// Double-check after acquiring write lock
	if w, exists = p.writers[topic]; exists {
		return w
	}

	w = &kafka.Writer{
		Addr:         kafka.TCP(p.brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
	}
	p.writers[topic] = w
	return w
}

// Publish sends a message to the specified topic
func (p *DynamicProducer) Publish(ctx context.Context, topic string, key, value []byte) error {
	w := p.getOrCreateWriter(topic)
	return w.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
		Time:  time.Now(),
	})
}

// PublishBatch sends multiple messages to the specified topic
func (p *DynamicProducer) PublishBatch(ctx context.Context, topic string, messages []kafka.Message) error {
	w := p.getOrCreateWriter(topic)
	return w.WriteMessages(ctx, messages...)
}

// Close closes all writers
func (p *DynamicProducer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	var lastErr error
	for _, w := range p.writers {
		if err := w.Close(); err != nil {
			lastErr = err
		}
	}
	p.writers = make(map[string]*kafka.Writer)
	return lastErr
}

// DynamicConsumer manages readers for multiple topics
type DynamicConsumer struct {
	brokers []string
	readers map[string]*kafka.Reader
	mu      sync.RWMutex
}

// NewDynamicConsumer creates a consumer that can read from any topic
func NewDynamicConsumer(brokers []string) *DynamicConsumer {
	return &DynamicConsumer{
		brokers: brokers,
		readers: make(map[string]*kafka.Reader),
	}
}

// Subscribe creates a reader for a topic with given group ID
func (c *DynamicConsumer) Subscribe(topic, groupID string) *kafka.Reader {
	key := topic + ":" + groupID

	c.mu.RLock()
	r, exists := c.readers[key]
	c.mu.RUnlock()

	if exists {
		return r
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if r, exists = c.readers[key]; exists {
		return r
	}

	r = kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6,
		MaxWait:  500 * time.Millisecond,
	})
	c.readers[key] = r
	return r
}

// Close closes all readers
func (c *DynamicConsumer) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var lastErr error
	for _, r := range c.readers {
		if err := r.Close(); err != nil {
			lastErr = err
		}
	}
	c.readers = make(map[string]*kafka.Reader)
	return lastErr
}
