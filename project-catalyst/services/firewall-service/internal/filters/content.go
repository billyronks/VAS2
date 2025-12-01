package filters

import (
	"context"
	"regexp"
)

// ContentFilter blocks messages matching regex patterns
type ContentFilter struct {
	Patterns []*regexp.Regexp
}

func NewContentFilter(patterns []string) *ContentFilter {
	var regexps []*regexp.Regexp
	for _, p := range patterns {
		if r, err := regexp.Compile(p); err == nil {
			regexps = append(regexps, r)
		}
	}
	return &ContentFilter{Patterns: regexps}
}

func (f *ContentFilter) Name() string {
	return "ContentFilter"
}

func (f *ContentFilter) Inspect(ctx context.Context, msg Message) (InspectionResult, error) {
	for _, p := range f.Patterns {
		if p.MatchString(msg.Content) {
			return InspectionResult{
				Verdict: VerdictBlock,
				Reason:  "Content matched forbidden pattern",
				RuleID:  "CONTENT-001",
			}, nil
		}
	}
	return InspectionResult{Verdict: VerdictAllow}, nil
}
