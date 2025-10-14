package firewall

import (
	"errors"
	"strings"
	"sync"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/model"
	"vas/smsc/internal/storage"
)

type Engine struct {
	cfg    config.FirewallConfig
	logger *logging.Logger
	stores *storage.Stores

	rules []Rule
	mu    sync.RWMutex
}

type Rule struct {
	ID          string
	Description string
	Priority    int
	Action      string
	Match       MatchCriteria
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type MatchCriteria struct {
	TenantID    string
	Source      string
	Destination string
	Protocol    string
	Contains    string
	RateLimit   int
}

func NewEngine(cfg config.FirewallConfig, logger *logging.Logger, stores *storage.Stores) *Engine {
	return &Engine{cfg: cfg, logger: logger, stores: stores, rules: []Rule{}}
}

func (e *Engine) Evaluate(msg model.Message) error {
	if !e.cfg.Enabled {
		return nil
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, rule := range e.rules {
		if rule.Match.matches(msg) {
			switch rule.Action {
			case "allow":
				return nil
			case "deny":
				return errors.New("denied by firewall rule")
			case "quarantine":
				return errors.New("quarantined by firewall rule")
			}
		}
	}

	return nil
}

func (m MatchCriteria) matches(msg model.Message) bool {
	if m.TenantID != "" && m.TenantID != msg.TenantID {
		return false
	}
	if m.Source != "" && m.Source != msg.Source {
		return false
	}
	if m.Destination != "" && m.Destination != msg.Destination {
		return false
	}
	if m.Protocol != "" && m.Protocol != msg.Protocol {
		return false
	}
	if m.Contains != "" && !containsInsensitive(msg.Payload, m.Contains) {
		return false
	}
	return true
}

func containsInsensitive(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}

func (e *Engine) UpdateRules(rules []Rule) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rules = rules
	e.logger.Info("firewall rules updated", len(rules))
}
