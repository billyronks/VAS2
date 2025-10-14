package firewall

import (
	"net"
	"strings"
	"time"

	"github.com/vas/smsc/internal/messaging"
)

// Action enumerates firewall decisions.
type Action string

const (
	ActionAllow      Action = "allow"
	ActionBlock      Action = "block"
	ActionQuarantine Action = "quarantine"
)

// Rule defines a filtering condition.
type Rule struct {
	ID            string            `json:"id"`
	Description   string            `json:"description"`
	Priority      int               `json:"priority"`
	Action        Action            `json:"action"`
	SourcePrefix  string            `json:"source_prefix"`
	Destination   string            `json:"destination"`
	Countries     []string          `json:"countries"`
	ContainsWords []string          `json:"contains_words"`
	MetadataMatch map[string]string `json:"metadata_match"`
	ExpiresAt     *time.Time        `json:"expires_at"`
}

// AppliesTo determines whether a rule matches a message.
func (r Rule) AppliesTo(msg messaging.Message) bool {
	if r.SourcePrefix != "" && !strings.HasPrefix(msg.From, r.SourcePrefix) {
		return false
	}
	if r.Destination != "" && !strings.HasPrefix(msg.To, r.Destination) {
		return false
	}
	if len(r.Countries) > 0 {
		found := false
		for _, c := range r.Countries {
			if strings.HasPrefix(msg.To, c) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	for _, word := range r.ContainsWords {
		if strings.Contains(strings.ToLower(msg.Text), strings.ToLower(word)) {
			goto checkMetadata
		}
	}
	if len(r.ContainsWords) > 0 {
		return false
	}

checkMetadata:
	if len(r.MetadataMatch) > 0 {
		for k, v := range r.MetadataMatch {
			if msg.Metadata[k] != v {
				return false
			}
		}
	}

	if r.ExpiresAt != nil && time.Now().After(*r.ExpiresAt) {
		return false
	}

	return true
}

// IPAccessRule secures HTTP/SMPP control planes.
type IPAccessRule struct {
	CIDR   string `json:"cidr"`
	Action Action `json:"action"`
}

// Contains verifies if the remote address is inside the CIDR block.
func (r IPAccessRule) Contains(addr string) bool {
	ip := net.ParseIP(addr)
	if ip == nil {
		return false
	}
	_, network, err := net.ParseCIDR(r.CIDR)
	if err != nil {
		return false
	}
	return network.Contains(ip)
}
