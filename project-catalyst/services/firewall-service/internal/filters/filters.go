package filters

import (
	"context"
	"time"
)

// Verdict represents the result of a firewall inspection
type Verdict string

const (
	VerdictAllow Verdict = "allow"
	VerdictBlock Verdict = "block"
	VerdictFlag  Verdict = "flag"
)

// Message represents the message to be inspected
type Message struct {
	ID        string
	Sender    string
	Recipient string
	Content   string
	ClientIP  string
	Protocol  string
	Timestamp time.Time
	Metadata  map[string]string
}

// InspectionResult contains the result of an inspection
type InspectionResult struct {
	Verdict Verdict
	Reason  string
	RuleID  string
}

// Filter is the interface for all firewall filters
type Filter interface {
	Name() string
	Inspect(ctx context.Context, msg Message) (InspectionResult, error)
}
