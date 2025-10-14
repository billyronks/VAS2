package sdp

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/storage"
)

// ServiceConnector bridges partner applications with internal services.
type ServiceConnector interface {
	Invoke(ctx context.Context, msg messaging.Message) (messaging.Message, error)
	Name() string
}

// Orchestrator coordinates connectors and handles lifecycle callbacks.
type Orchestrator struct {
	mu         sync.RWMutex
	connectors map[string]ServiceConnector
	store      storage.Repository
}

// NewOrchestrator constructs an Orchestrator.
func NewOrchestrator(store storage.Repository) *Orchestrator {
	return &Orchestrator{
		connectors: make(map[string]ServiceConnector),
		store:      store,
	}
}

// RegisterConnector adds a new connector to the orchestrator.
func (o *Orchestrator) RegisterConnector(c ServiceConnector) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.connectors[c.Name()] = c
}

// Execute dispatches a message through a named connector.
func (o *Orchestrator) Execute(ctx context.Context, connector string, msg messaging.Message) (messaging.Message, error) {
	o.mu.RLock()
	c, ok := o.connectors[connector]
	o.mu.RUnlock()
	if !ok {
		return msg, fmt.Errorf("sdp: connector %s not found", connector)
	}

	start := time.Now()
	enriched, err := c.Invoke(ctx, msg)
	if err != nil {
		return msg, err
	}

	if enriched.Metadata == nil {
		enriched.Metadata = make(map[string]string)
	}
	enriched.Metadata["connector"] = connector
	enriched.Metadata["connector_duration"] = time.Since(start).String()
	go func(payload messaging.Message) {
		_ = o.store.StoreMessage(context.Background(), payload)
	}(enriched)
	return enriched, nil
}

// HTTPConnector is a lightweight example connector that posts to partner APIs.
type HTTPConnector struct {
	Client HTTPClient
	URL    string
}

// HTTPClient abstracts HTTP operations for testability.
type HTTPClient interface {
	Do(req *HTTPRequest) (*HTTPResponse, error)
}

// HTTPRequest is a simplified HTTP request representation.
type HTTPRequest struct {
	Method string
	URL    string
	Body   []byte
	Header map[string]string
}

// HTTPResponse stores status code and body.
type HTTPResponse struct {
	StatusCode int
	Body       []byte
}

// Name identifies the connector.
func (h *HTTPConnector) Name() string { return "http" }

// Invoke posts the message payload to the configured URL.
func (h *HTTPConnector) Invoke(ctx context.Context, msg messaging.Message) (messaging.Message, error) {
	if h.Client == nil {
		return msg, fmt.Errorf("sdp: http client not configured")
	}
	req := &HTTPRequest{Method: "POST", URL: h.URL, Body: []byte(msg.Text), Header: map[string]string{"X-Tenant": msg.TenantID}}
	resp, err := h.Client.Do(req)
	if err != nil {
		return msg, err
	}
	if msg.Metadata == nil {
		msg.Metadata = make(map[string]string)
	}
	msg.Metadata["http_status"] = fmt.Sprintf("%d", resp.StatusCode)
	return msg, nil
}
