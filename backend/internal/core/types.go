package core

import (
	"context"
	"time"
)

// MessageProtocol enumerates supported message transports.
type MessageProtocol string

const (
	ProtocolSMPP    MessageProtocol = "SMPP"
	ProtocolHTTP    MessageProtocol = "HTTP"
	ProtocolHTTPS   MessageProtocol = "HTTPS"
	ProtocolSIGTRAN MessageProtocol = "SIGTRAN"
	ProtocolUSSD    MessageProtocol = "USSD"
)

// Message represents a unit of work moving through the pipeline.
type Message struct {
	ID          string
	TenantID    string
	Protocol    MessageProtocol
	Source      string
	Destination string
	Payload     []byte
	SubmitTime  time.Time
	Metadata    map[string]string
}

// DeliveryResult captures processing outcome.
type DeliveryResult struct {
	MessageID string
	Status    string
	Error     error
	Latency   time.Duration
}

// Handler defines pipeline stage behaviour.
type Handler interface {
	Name() string
	Handle(context.Context, *Message) (*Message, error)
}

// BatchProcessor allows batch processing.
type BatchProcessor interface {
	Name() string
	HandleBatch(context.Context, []*Message) ([]*Message, error)
}
