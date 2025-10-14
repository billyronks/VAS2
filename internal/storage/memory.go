package storage

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/tenant"
)

// MemoryStore is a high-speed in-memory implementation used for prototyping
// and single-node deployments. Production systems can swap this for
// distributed databases without touching the application layer because it
// satisfies the Repository interface.
type MemoryStore struct {
	mu       sync.RWMutex
	tenants  map[string]tenant.Tenant
	services map[string]tenant.Service
	messages map[string]messaging.Message
	dlr      map[string]messaging.DLR
}

// NewMemoryStore creates an empty MemoryStore instance.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants:  make(map[string]tenant.Tenant),
		services: make(map[string]tenant.Service),
		messages: make(map[string]messaging.Message),
		dlr:      make(map[string]messaging.DLR),
	}
}

// StoreTenant persists or updates a tenant definition.
func (m *MemoryStore) StoreTenant(ctx context.Context, t tenant.Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t.UpdatedAt = time.Now()
	if _, exists := m.tenants[t.ID]; !exists {
		t.CreatedAt = t.UpdatedAt
	}
	m.tenants[t.ID] = t
	return nil
}

// GetTenant returns a tenant by ID if it exists.
func (m *MemoryStore) GetTenant(_ context.Context, id string) (tenant.Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tenants[id]
	if !ok {
		return tenant.Tenant{}, errors.New("tenant not found")
	}
	return t, nil
}

// ListTenants returns every tenant registered on the node.
func (m *MemoryStore) ListTenants(_ context.Context) ([]tenant.Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tenants := make([]tenant.Tenant, 0, len(m.tenants))
	for _, t := range m.tenants {
		tenants = append(tenants, t)
	}
	return tenants, nil
}

// StoreService upserts a service definition for a given tenant.
func (m *MemoryStore) StoreService(ctx context.Context, s tenant.Service) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s.UpdatedAt = time.Now()
	if _, exists := m.services[s.ID]; !exists {
		s.CreatedAt = s.UpdatedAt
	}
	m.services[s.ID] = s
	return nil
}

// ListServices returns services filtered by tenant.
func (m *MemoryStore) ListServices(_ context.Context, tenantID string) ([]tenant.Service, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var services []tenant.Service
	for _, s := range m.services {
		if s.TenantID == tenantID {
			services = append(services, s)
		}
	}
	return services, nil
}

// StoreMessage stores a message lifecycle record.
func (m *MemoryStore) StoreMessage(_ context.Context, msg messaging.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages[msg.ID] = msg
	return nil
}

// UpdateMessageStatus changes the status of a message record.
func (m *MemoryStore) UpdateMessageStatus(_ context.Context, id string, status messaging.Status) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	msg, ok := m.messages[id]
	if !ok {
		return errors.New("message not found")
	}
	msg.Status = status
	m.messages[id] = msg
	return nil
}

// StoreDLR stores a delivery receipt.
func (m *MemoryStore) StoreDLR(_ context.Context, d messaging.DLR) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dlr[d.ID] = d
	return nil
}
