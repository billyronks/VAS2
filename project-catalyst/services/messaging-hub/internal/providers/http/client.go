package http

import (
	"context"

	"github.com/catalyst/vas/services/messaging-hub/internal/channels/whatsapp"
)

type Provider struct {
	id     string
	client *whatsapp.Client
}

func New(id string, client *whatsapp.Client) *Provider {
	return &Provider{
		id:     id,
		client: client,
	}
}

func (p *Provider) ID() string {
	return p.id
}

func (p *Provider) Type() string {
	return "http"
}

func (p *Provider) Status() string {
	return "active"
}

func (p *Provider) Send(ctx context.Context, to, text, senderID string) (string, error) {
	// Use existing WhatsApp client logic
	// Note: Existing client splits messages and returns *response*. 
	// We need to adapt it to return just the first message ID for now, or a comma-separated list.
	
	resp, err := p.client.SendTextMessage(ctx, to, text, false)
	if err != nil {
		return "", err
	}
	
	if len(resp.Messages) > 0 {
		return resp.Messages[0].ID, nil
	}
	
	return "unknown", nil
}

func (p *Provider) Close() error {
	// HTTP client doesn't need explicit close usually, but if client has one call it
	return nil
}
