package models

import "time"

type ProviderType string

const (
	ProviderTypeSMPP ProviderType = "smpp"
	ProviderTypeHTTP ProviderType = "http"
)

type ProviderConfig struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Type      ProviderType      `json:"type"`
	IsDefault bool              `json:"isDefault"`
	Config    map[string]string `json:"config"` // Stores Host, Port, User, Password, etc.
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

// Helper methods to validate config based on Type
func (p *ProviderConfig) Validate() bool {
	if p.ID == "" || p.Name == "" {
		return false
	}
	switch p.Type {
	case ProviderTypeSMPP:
		return p.Config["addr"] != "" && p.Config["user"] != ""
	case ProviderTypeHTTP:
		return p.Config["url"] != ""
	default:
		return false
	}
}
