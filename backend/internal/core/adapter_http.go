package core

import (
	"context"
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
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	log.Printf("message %s delivered to %s", msg.ID, a.endpoint)
	return nil
}
