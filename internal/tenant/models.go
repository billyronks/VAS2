package tenant

import "time"

// Tenant holds partner profile and throughput configuration.
type Tenant struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	ContactEmail     string    `json:"contact_email"`
	MaxTPS           int       `json:"max_tps"`
	AllowedProtocols []string  `json:"allowed_protocols"`
	WebhookURL       string    `json:"webhook_url"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Service represents an application exposed through the Service Creation Environment.
type Service struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	EntryPoint  string    `json:"entry_point"`
	Script      string    `json:"script"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
