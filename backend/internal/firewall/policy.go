package firewall

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/example/smsc/internal/core"
)

// RuleAction enumerates firewall actions.
type RuleAction string

const (
	ActionAllow RuleAction = "allow"
	ActionBlock RuleAction = "block"
	ActionFlag  RuleAction = "flag"
)

// Rule describes firewall policy.
type Rule struct {
	ID          string
	Name        string
	Priority    int
	Tenants     []string
	Protocols   []core.MessageProtocol
	SourceMatch string
	DestMatch   string
	Contains    []string
	Action      RuleAction
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PolicyEngine implements core.Handler for firewall enforcement.
type PolicyEngine struct {
	mu    sync.RWMutex
	rules []Rule
}

func NewPolicyEngine() *PolicyEngine {
	return &PolicyEngine{}
}

func (p *PolicyEngine) Name() string { return "firewall-policy" }

// Handle enforces firewall rules.
func (p *PolicyEngine) Handle(ctx context.Context, msg *core.Message) (*core.Message, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for _, rule := range p.rules {
		if !p.matches(rule, msg) {
			continue
		}
		switch rule.Action {
		case ActionAllow:
			return msg, nil
		case ActionBlock:
			return nil, errors.New("blocked by firewall")
		case ActionFlag:
			if msg.Metadata == nil {
				msg.Metadata = make(map[string]string)
			}
			msg.Metadata["flagged_by"] = rule.ID
			return msg, nil
		}
	}
	return msg, nil
}

// UpdateRules replaces rules.
func (p *PolicyEngine) UpdateRules(rules []Rule) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rules = append([]Rule(nil), rules...)
}

func (p *PolicyEngine) matches(rule Rule, msg *core.Message) bool {
	if len(rule.Tenants) > 0 && !contains(rule.Tenants, msg.TenantID) {
		return false
	}
	if len(rule.Protocols) > 0 {
		found := false
		for _, proto := range rule.Protocols {
			if proto == msg.Protocol {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if rule.SourceMatch != "" && !strings.Contains(msg.Source, rule.SourceMatch) {
		return false
	}
	if rule.DestMatch != "" && !strings.Contains(msg.Destination, rule.DestMatch) {
		return false
	}
	if len(rule.Contains) > 0 {
		payload := strings.ToLower(string(msg.Payload))
		for _, pattern := range rule.Contains {
			if strings.Contains(payload, strings.ToLower(pattern)) {
				return true
			}
		}
		return false
	}
	return true
}

func contains(arr []string, v string) bool {
	for _, item := range arr {
		if item == v {
			return true
		}
	}
	return false
}

// Describe returns policy summary.
func (p *PolicyEngine) Describe() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return fmt.Sprintf("%d rules", len(p.rules))
}
