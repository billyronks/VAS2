package messaging

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

// Producer wraps kafka-go writer with sensible defaults.
type Producer struct {
	writer *kafka.Writer
}

// NewProducer builds a Kafka writer for the specified topic.
func NewProducer(brokers []string, topic string, clientID string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Balancers:    []kafka.Balancer{kafka.Murmur2Balancer{}},
			RequiredAcks: kafka.RequireAll,
			Async:        false,
			Logger:       kafka.LoggerFunc(func(msg string, args ...interface{}) {}),
			ErrorLogger:  kafka.LoggerFunc(func(msg string, args ...interface{}) {}),
			Completion: func(messages []kafka.Message, err error) {
				// no-op hook; pluggable for metrics
			},
		},
	}
}

// Publish sends bytes to Kafka with context cancellation support.
func (p *Producer) Publish(ctx context.Context, key []byte, value []byte) error {
	return p.writer.WriteMessages(ctx, kafka.Message{Key: key, Value: value, Time: time.Now()})
}

// Close releases the underlying writer resources.
func (p *Producer) Close() error {
	if p.writer == nil {
		return nil
	}
	return p.writer.Close()
}

// Consumer wraps kafka-go reader.
type Consumer struct {
	reader *kafka.Reader
}

// NewConsumer builds a kafka reader.
func NewConsumer(brokers []string, topic, groupID string) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  brokers,
			Topic:    topic,
			GroupID:  groupID,
			MinBytes: 1,
			MaxBytes: 10e6,
			MaxWait:  500 * time.Millisecond,
		}),
	}
}

// Fetch returns the next message.
func (c *Consumer) Fetch(ctx context.Context) (kafka.Message, error) {
	return c.reader.FetchMessage(ctx)
}

// Commit marks the message as processed.
func (c *Consumer) Commit(ctx context.Context, msg kafka.Message) error {
	return c.reader.CommitMessages(ctx, msg)
}

// Close closes the reader.
func (c *Consumer) Close() error {
	if c.reader == nil {
		return nil
	}
	return c.reader.Close()
}
