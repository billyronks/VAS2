package filters

import (
	"context"
	"strings"
)

// GeoFilter blocks traffic based on geographic rules
type GeoFilter struct {
	BlockedCountries map[string]bool
}

func NewGeoFilter(blockedCountries []string) *GeoFilter {
	blocked := make(map[string]bool)
	for _, c := range blockedCountries {
		blocked[strings.ToUpper(c)] = true
	}
	return &GeoFilter{BlockedCountries: blocked}
}

func (f *GeoFilter) Name() string {
	return "GeoFilter"
}

func (f *GeoFilter) Inspect(ctx context.Context, msg Message) (InspectionResult, error) {
	// In a real implementation, we would look up the IP -> Country
	// For this implementation, we assume the country is passed in Metadata
	country, ok := msg.Metadata["country_code"]
	if !ok {
		// If country is unknown, we might allow or block based on strictness
		// Defaulting to allow to avoid false positives
		return InspectionResult{Verdict: VerdictAllow}, nil
	}

	if f.BlockedCountries[strings.ToUpper(country)] {
		return InspectionResult{
			Verdict: VerdictBlock,
			Reason:  "Traffic from blocked country: " + country,
			RuleID:  "GEO-001",
		}, nil
	}

	return InspectionResult{Verdict: VerdictAllow}, nil
}
