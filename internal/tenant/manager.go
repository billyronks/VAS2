package tenant

import (
	"context"
	"errors"
	"sync"
)

// Manager coordinates tenant provisioning and lookup.
type Manager struct {
	mu    sync.RWMutex
	cache map[string]Tenant
}

// NewManager initialises an empty tenant manager.
func NewManager() *Manager {
	return &Manager{cache: make(map[string]Tenant)}
}

// Upsert stores a tenant definition in memory.
func (m *Manager) Upsert(_ context.Context, t Tenant) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cache[t.ID] = t
}

// Resolve loads a tenant from the local cache.
func (m *Manager) Resolve(_ context.Context, id string) (Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.cache[id]
	if !ok {
		return Tenant{}, errors.New("tenant not found in manager cache")
	}
	return t, nil
}

// List returns all cached tenants.
func (m *Manager) List(_ context.Context) []Tenant {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tenants := make([]Tenant, 0, len(m.cache))
	for _, t := range m.cache {
		tenants = append(tenants, t)
	}
	return tenants
}
