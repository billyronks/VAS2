package adapters

import (
	"net/http"
)

// IngressRequest represents a normalized USSD request from any Telco
type IngressRequest struct {
	SessionID   string `json:"sessionId"`
	MSISDN      string `json:"msisdn"`
	Input       string `json:"input"`
	ServiceCode string `json:"serviceCode"`
	Operator    string `json:"operator,omitempty"`
}

// IngressResponse represents a normalized response to the Telco
type IngressResponse struct {
	Message   string `json:"message"`
	Action    string `json:"action"` // "PROMPT" or "END"
	SessionID string `json:"sessionId"`
}

// Adapter defines the interface for Telco-specific protocol adaptation
type Adapter interface {
	// Name returns the adapter ID (e.g., "standard", "huawei-xml")
	Name() string
	
	// Decode parses the raw HTTP request into a normalized IngressRequest
	Decode(r *http.Request) (*IngressRequest, error)
	
	// Encode decodes the normalized IngressResponse into the Telco's expected format
	Encode(w http.ResponseWriter, resp *IngressResponse) error
}
