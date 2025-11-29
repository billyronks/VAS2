package security

import (
	"context"
	"strings"

	"github.com/example/smsc/internal/core"
)

// FlexProfiler enriches messages with Acrobatic Flexibility metadata to show supported deployment options.
type FlexProfiler struct {
	deployment []string
	payments   []string
	tiers      []string
}

// NewFlexProfiler constructs a profiler handler.
func NewFlexProfiler(deployment, payments, tiers []string) *FlexProfiler {
	return &FlexProfiler{deployment: deployment, payments: payments, tiers: tiers}
}

// Name implements core.Handler.
func (f *FlexProfiler) Name() string { return "flex-profiler" }

// Handle annotates messages with flexibility capabilities.
func (f *FlexProfiler) Handle(ctx context.Context, msg *core.Message) (*core.Message, error) {
	if msg == nil {
		return nil, nil
	}
	if msg.Metadata == nil {
		msg.Metadata = make(map[string]string)
	}
	if len(f.deployment) > 0 {
		msg.Metadata["flex.deployment_modes"] = strings.Join(f.deployment, ",")
	}
	if len(f.payments) > 0 {
		msg.Metadata["flex.payment_options"] = strings.Join(f.payments, ",")
	}
	if len(f.tiers) > 0 {
		msg.Metadata["flex.service_tiers"] = strings.Join(f.tiers, ",")
	}
	return msg, nil
}
