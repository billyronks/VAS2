package engine

import (
	"context"
	"log"

	"github.com/project-catalyst/services/firewall-service/internal/filters"
)

// FirewallEngine orchestrates the inspection process
type FirewallEngine struct {
	filters []filters.Filter
}

func NewFirewallEngine(filters ...filters.Filter) *FirewallEngine {
	return &FirewallEngine{filters: filters}
}

func (e *FirewallEngine) Inspect(ctx context.Context, msg filters.Message) filters.InspectionResult {
	for _, f := range e.filters {
		res, err := f.Inspect(ctx, msg)
		if err != nil {
			log.Printf("Error in filter %s: %v", f.Name(), err)
			// Fail-Closed: Block traffic if a security control fails
			return filters.InspectionResult{
				Verdict: filters.VerdictBlock,
				Reason:  "Internal Error: Filter failed",
				RuleID:  "FAIL-CLOSED",
			}
		}

		if res.Verdict == filters.VerdictBlock {
			return res
		}
	}

	return filters.InspectionResult{Verdict: filters.VerdictAllow}
}
