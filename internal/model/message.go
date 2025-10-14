package model

import "time"

// Message is the canonical representation used throughout the SMSC pipeline.
type Message struct {
	ID          string
	TenantID    string
	Source      string
	Destination string
	Payload     string
	Protocol    string
	ReceivedAt  time.Time
	Metadata    map[string]string
}
