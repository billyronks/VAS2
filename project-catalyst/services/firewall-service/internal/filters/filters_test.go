package filters

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGeoFilter(t *testing.T) {
	filter := NewGeoFilter([]string{"NK", "IR"})

	tests := []struct {
		name    string
		country string
		verdict Verdict
	}{
		{"Allowed Country", "US", VerdictAllow},
		{"Blocked Country NK", "NK", VerdictBlock},
		{"Blocked Country IR", "IR", VerdictBlock},
		{"Unknown Country", "", VerdictAllow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := Message{Metadata: map[string]string{}}
			if tt.country != "" {
				msg.Metadata["country_code"] = tt.country
			}
			res, err := filter.Inspect(context.Background(), msg)
			assert.NoError(t, err)
			assert.Equal(t, tt.verdict, res.Verdict)
		})
	}
}

func TestContentFilter(t *testing.T) {
	filter := NewContentFilter([]string{"spam", "phishing"})

	tests := []struct {
		name    string
		content string
		verdict Verdict
	}{
		{"Clean Content", "Hello world", VerdictAllow},
		{"Spam Content", "This is spam message", VerdictBlock},
		{"Phishing Content", "Click here for phishing", VerdictBlock},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := Message{Content: tt.content}
			res, err := filter.Inspect(context.Background(), msg)
			assert.NoError(t, err)
			assert.Equal(t, tt.verdict, res.Verdict)
		})
	}
}
