package models

import "time"

// ServiceProfile represents a USSD service configuration
type ServiceProfile struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Shortcode string    `json:"shortcode"` // e.g. *44004#
	Telcos    []string  `json:"telcos"`    // Allowed providers: MTN, Airtel, Glo, 9Mobile
	FlowID    string    `json:"flowId"`    // Linked Workflow ID
	TenantID  string    `json:"tenantId"`
	CreatedAt time.Time `json:"createdAt"`
}

// IsTelcoAllowed checks if the given provider is permitted for this service
func (s ServiceProfile) IsTelcoAllowed(telco string) bool {
	for _, t := range s.Telcos {
		if t == telco {
			return true
		}
	}
	return false
}
