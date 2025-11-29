package firewall

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/vas/smsc/internal/messaging"
)

// Decision captures the evaluation outcome for a message.
type Decision struct {
	Action      Action
	RuleID      string
	Reason      string
	Duration    time.Duration
	EvaluatedAt time.Time
}

// Engine applies rule sets to incoming and outgoing traffic.
type Engine struct {
	mu       sync.RWMutex
	rules    []Rule
	ipRules  []IPAccessRule
	cache    map[string]Decision
	cacheTTL time.Duration
}

// NewEngine constructs an Engine with the given cache TTL.
func NewEngine(ttl time.Duration) *Engine {
	return &Engine{
		cache:    make(map[string]Decision),
		cacheTTL: ttl,
	}
}

// Configure replaces the active rule set.
func (e *Engine) Configure(rules []Rule, ipRules []IPAccessRule) {
	e.mu.Lock()
	defer e.mu.Unlock()
	sort.Slice(rules, func(i, j int) bool { return rules[i].Priority < rules[j].Priority })
	e.rules = rules
	e.ipRules = ipRules
	e.cache = make(map[string]Decision)
}

// Evaluate runs firewall policies against a message.
func (e *Engine) Evaluate(ctx context.Context, msg messaging.Message) Decision {
	key := msg.TenantID + ":" + msg.ID
	if decision, ok := e.lookupCache(key); ok {
		return decision
	}

	start := time.Now()
	decision := Decision{Action: ActionAllow, Reason: "default allow", EvaluatedAt: start}

	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, rule := range e.rules {
		if !rule.AppliesTo(msg) {
			continue
		}
		decision = Decision{Action: rule.Action, RuleID: rule.ID, Reason: rule.Description, Duration: time.Since(start), EvaluatedAt: time.Now()}
		break
	}

	e.storeCache(key, decision)
	return decision
}

// EvaluateIP checks control plane access.
func (e *Engine) EvaluateIP(addr string) Action {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, rule := range e.ipRules {
		if rule.Contains(addr) {
			return rule.Action
		}
	}
	return ActionAllow
}

func (e *Engine) lookupCache(key string) (Decision, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	decision, ok := e.cache[key]
	if !ok {
		return Decision{}, false
	}
	if e.cacheTTL > 0 && time.Since(decision.EvaluatedAt) > e.cacheTTL {
		return Decision{}, false
	}
	return decision, true
}

func (e *Engine) storeCache(key string, decision Decision) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cache[key] = decision
}
