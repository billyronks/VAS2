package fraud

import (
	"sync"
	"time"
)

// Detector analyzes traffic patterns for fraudulent activity.
type Detector struct {
	mu           sync.Mutex
	messageRates map[string][]time.Time
	window       time.Duration
	threshold    int
}

// NewDetector creates a detector with a time window and count threshold.
func NewDetector(window time.Duration, threshold int) *Detector {
	return &Detector{
		messageRates: make(map[string][]time.Time),
		window:       window,
		threshold:    threshold,
	}
}

// Check analyzes a message event and returns true if it looks fraudulent (e.g. rate limit exceeded).
func (d *Detector) Check(source string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	times, exists := d.messageRates[source]
	if !exists {
		d.messageRates[source] = []time.Time{now}
		return false
	}

	// Filter out old events
	var recent []time.Time
	for _, t := range times {
		if now.Sub(t) <= d.window {
			recent = append(recent, t)
		}
	}
	recent = append(recent, now)
	d.messageRates[source] = recent

	return len(recent) > d.threshold
}
