package filters

import (
	"context"
	"fmt"
	"time"

	"github.com/project-catalyst/pkg/database/dragonfly"
)

// FraudFilter detects suspicious patterns using velocity checks
type FraudFilter struct {
	client *dragonfly.Client
	limit  int           // Max messages
	window time.Duration // Time window
}

func NewFraudFilter(client *dragonfly.Client, limit int, window time.Duration) *FraudFilter {
	return &FraudFilter{
		client: client,
		limit:  limit,
		window: window,
	}
}

func (f *FraudFilter) Name() string {
	return "FraudFilter"
}

func (f *FraudFilter) Inspect(ctx context.Context, msg Message) (InspectionResult, error) {
	key := fmt.Sprintf("fraud:velocity:%s", msg.Sender)

	// Increment counter
	// Using "default" tenant for now as fraud detection is global or tenant context is not yet strictly defined in Message
	count, err := f.client.Increment(ctx, "default", key)
	if err != nil {
		return InspectionResult{Verdict: VerdictAllow}, fmt.Errorf("failed to increment counter: %w", err)
	}

	// Set expiry on first increment
	if count == 1 {
		_, _ = f.client.Expire(ctx, "default", key, f.window)
	}

	if int(count) > f.limit {
		return InspectionResult{
			Verdict: VerdictBlock,
			Reason:  fmt.Sprintf("Velocity limit exceeded: %d/%s", f.limit, f.window),
			RuleID:  "FRAUD-VELOCITY-001",
		}, nil
	}

	return InspectionResult{Verdict: VerdictAllow}, nil
}
