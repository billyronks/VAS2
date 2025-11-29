package messaging

import (
	"time"
)

// Direction expresses message flow.
type Direction string

const (
	// Mobile originated messages.
	DirectionMO Direction = "MO"
	// Mobile terminated messages.
	DirectionMT Direction = "MT"
)

// Status enumerates message lifecycle states.
type Status string

const (
	StatusQueued     Status = "queued"
	StatusDispatched Status = "dispatched"
	StatusDelivered  Status = "delivered"
	StatusFailed     Status = "failed"
)

// Message is the canonical SMS/USSD data transfer object.
type Message struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	From      string            `json:"from"`
	To        string            `json:"to"`
	Text      string            `json:"text"`
	Protocol  string            `json:"protocol"`
	Direction Direction         `json:"direction"`
	Status    Status            `json:"status"`
	Priority  int               `json:"priority"`
	Metadata  map[string]string `json:"metadata"`
	CreatedAt time.Time         `json:"created_at"`
}

// Batch represents a slice of messages processed together.
type Batch struct {
	Messages []Message
}

// DLR captures delivery receipts for partner callbacks.
type DLR struct {
	ID        string    `json:"id"`
	MessageID string    `json:"message_id"`
	Status    Status    `json:"status"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}
