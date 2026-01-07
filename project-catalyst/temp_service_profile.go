package models

import "time"

type ServiceProfile struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Shortcode   string    `json:"shortcode"`
	Telcos      []string  `json:"telcos"`
	FlowID      string    `json:"flowId,omitempty"`
	ExternalURL string    `json:"externalUrl,omitempty"`
	TenantID    string    `json:"tenantId"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (s ServiceProfile) IsTelcoAllowed(telco string) bool {
	for _, t := range s.Telcos {
		if t == telco {
			return true
		}
	}
	return false
}
