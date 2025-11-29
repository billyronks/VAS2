package core

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// HTTPAdapter emits processed messages to partner callbacks.
type HTTPAdapter struct {
	endpoint string
	client   *http.Client
}

func NewHTTPAdapter(endpoint string) *HTTPAdapter {
	return &HTTPAdapter{endpoint: endpoint, client: &http.Client{Timeout: 5 * time.Second}}
}

func (a *HTTPAdapter) Name() string { return "http-adapter" }

func (a *HTTPAdapter) Deliver(ctx context.Context, msg *Message) error {
	payload := struct {
		ID          string            `json:"id"`
		Protocol    MessageProtocol   `json:"protocol"`
		TenantID    string            `json:"tenant_id"`
		Source      string            `json:"source"`
		Destination string            `json:"destination"`
		Payload     []byte            `json:"payload"`
		Metadata    map[string]string `json:"metadata"`
	}{
		ID:          msg.ID,
		Protocol:    msg.Protocol,
		TenantID:    msg.TenantID,
		Source:      msg.Source,
		Destination: msg.Destination,
		Payload:     msg.Payload,
		Metadata:    msg.Metadata,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	log.Printf("message %s (%s) delivered to %s", msg.ID, msg.Protocol, a.endpoint)
	return nil
}
