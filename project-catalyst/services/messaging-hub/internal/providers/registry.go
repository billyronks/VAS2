package providers

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Provider defines the interface for an SMS provider (SMPP, HTTP, etc.)
type Provider interface {
	// Send sends an SMS message.
	// senderID can be alphanumeric (e.g. "Catalyst") or numeric.
	Send(ctx context.Context, to, text, senderID string) (messageID string, err error)
	// ID returns the unique identifier for this provider instance (e.g., "smpp-1", "whatsapp-1")
	ID() string
	// Type returns the protocol type (e.g., "smpp", "http")
	Type() string
	// Status returns the current connection status (e.g., "connected", "disconnected", "error")
	Status() string
	// Close cleans up resources
	Close() error
}

// Registry holds the active providers and handles routing
type Registry struct {
	mu        sync.RWMutex
	providers map[string]Provider
	defaultID string
}

func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[string]Provider),
	}
}

func (r *Registry) Register(p Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[p.ID()] = p
	// Set first registered as default if none set
	if r.defaultID == "" {
		r.defaultID = p.ID()
	}
}

func (r *Registry) SetDefault(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.providers[id]; !ok {
		return fmt.Errorf("provider %s not found", id)
	}
	r.defaultID = id
	return nil
}

func (r *Registry) Get(id string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[id]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", id)
	}
	return p, nil
}

func (r *Registry) GetDefault() (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.defaultID == "" {
		return nil, errors.New("no providers registered")
	}
	return r.providers[r.defaultID], nil
}

// Route determines which provider to use based on destination or configuration
// For now, it simply returns the default provider, but can be expanded for per-mcc/mnc routing
func (r *Registry) Route(to string) (Provider, error) {
	// Future: Implement Prefix/LCR routing here
	return r.GetDefault()
}

func (r *Registry) Unregister(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	p, ok := r.providers[id]
	if !ok {
		return fmt.Errorf("provider %s not found", id)
	}
	
	// Close the provider
	_ = p.Close()
	
	// Remove from map
	delete(r.providers, id)
	
	// If this was the default, clear it
	if r.defaultID == id {
		r.defaultID = ""
	}
	
	return nil
}

func (r *Registry) CloseAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.providers {
		_ = p.Close()
	}
}
