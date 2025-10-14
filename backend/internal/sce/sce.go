package sce

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/example/smsc/internal/core"
)

// Template represents a reusable service blueprint.
type Template struct {
	ID          string
	Name        string
	Description string
	Protocol    core.MessageProtocol
	Script      string
	CreatedAt   time.Time
}

// ServiceInstance is the runtime version deployed for a tenant.
type ServiceInstance struct {
	ID        string
	TenantID  string
	Template  Template
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Engine orchestrates service creation lifecycle.
type Engine struct {
	mu        sync.RWMutex
	templates map[string]Template
	services  map[string]ServiceInstance
}

func NewEngine() *Engine {
	return &Engine{templates: make(map[string]Template), services: make(map[string]ServiceInstance)}
}

// RegisterTemplate stores a template definition.
func (e *Engine) RegisterTemplate(t Template) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.templates[t.ID] = t
}

// Deploy creates a service instance for a tenant.
func (e *Engine) Deploy(templateID, tenantID string) (ServiceInstance, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	tmpl, ok := e.templates[templateID]
	if !ok {
		return ServiceInstance{}, errors.New("template not found")
	}
	instance := ServiceInstance{
		ID:        fmt.Sprintf("svc-%s-%s", tenantID, templateID),
		TenantID:  tenantID,
		Template:  tmpl,
		Enabled:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	e.services[instance.ID] = instance
	return instance, nil
}

// Invoke executes template script stub.
func (e *Engine) Invoke(ctx context.Context, svcID string, msg *core.Message) (*core.Message, error) {
	e.mu.RLock()
	svc, ok := e.services[svcID]
	e.mu.RUnlock()
	if !ok {
		return nil, errors.New("service instance missing")
	}
	if !svc.Enabled {
		return nil, errors.New("service disabled")
	}
	if msg.Metadata == nil {
		msg.Metadata = make(map[string]string)
	}
	msg.Metadata["sce_template"] = svc.Template.Name
	return msg, nil
}

// List returns all active services.
func (e *Engine) List() []ServiceInstance {
	e.mu.RLock()
	defer e.mu.RUnlock()
	services := make([]ServiceInstance, 0, len(e.services))
	for _, svc := range e.services {
		services = append(services, svc)
	}
	return services
}
