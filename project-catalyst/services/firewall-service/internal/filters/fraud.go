package filters

import (
	"context"
	"fmt"

	"github.com/project-catalyst/pkg/database/dragonfly"
)

// FraudFilter detects suspicious patterns using velocity checks
type FraudFilter struct {
	client       *dragonfly.Client
	limitFetcher LimitFetcher
}

func NewFraudFilter(client *dragonfly.Client, limitFetcher LimitFetcher) *FraudFilter {
	return &FraudFilter{
		client:       client,
		limitFetcher: limitFetcher,
	}
}

func (f *FraudFilter) Name() string {
	return "FraudFilter"
}

func (f *FraudFilter) Inspect(ctx context.Context, msg Message) (InspectionResult, error) {
	// Get dynamic limit for sender
	limit, window, err := f.limitFetcher.GetLimit(ctx, msg.Sender)
	if err != nil {
		// Log error and fall back to safe defaults or fail closed?
		// For now, let's return error to trigger Fail-Closed policy in engine
		return InspectionResult{Verdict: VerdictAllow}, fmt.Errorf("failed to fetch rate limit: %w", err)
	}

	key := fmt.Sprintf("fraud:velocity:%s", msg.Sender)

	// Increment counter and set expiry atomically
	// Using "default" tenant for now as fraud detection is global or tenant context is not yet strictly defined in Message
	count, err := f.client.IncrementWithExpire(ctx, "default", key, window)
	if err != nil {
		return InspectionResult{Verdict: VerdictAllow}, fmt.Errorf("failed to increment counter: %w", err)
	}

	if int(count) > limit {
		return InspectionResult{
			Verdict: VerdictBlock,
			Reason:  fmt.Sprintf("Velocity limit exceeded: %d/%s", limit, window),
			RuleID:  "FRAUD-VELOCITY-001",
		}, nil
	}

	return InspectionResult{Verdict: VerdictAllow}, nil
}
