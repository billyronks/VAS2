package adapters

import (
	"encoding/json"
	"net/http"
)

type LegacyAdapter struct{}

func NewLegacyAdapter() *LegacyAdapter {
	return &LegacyAdapter{}
}

func (a *LegacyAdapter) Name() string {
	return "legacy"
}

// Legacy Payload Structure
type legacyRequest struct {
	MessageType int    `json:"messageType"` // 0=Start, 1=Continue
	MSISDN      string `json:"msisdn"`
	ServiceCode string `json:"serviceCode"`
	USSDString  string `json:"ussdString"`
	SessionID   string `json:"sessionId"` // Optional, helpful if provided
}

func (a *LegacyAdapter) Decode(r *http.Request) (*IngressRequest, error) {
	var req legacyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}

	// Session ID Handling
	sessID := req.SessionID
	if sessID == "" {
		// If missing, use MSISDN to allow session stickiness for legacy clients
		// forcing 1 active session per user (standard USSD behavior).
		sessID = req.MSISDN
	}

	return &IngressRequest{
		SessionID:   sessID,
		MSISDN:      req.MSISDN,
		ServiceCode: req.ServiceCode,
		Input:       req.USSDString,
		// We could map MessageType to something if needed, but Gateway uses Input/Session state
	}, nil
}

func (a *LegacyAdapter) Encode(w http.ResponseWriter, resp *IngressResponse) error {
	w.Header().Set("Content-Type", "application/json")
	
	// Map Action to MessageType
	msgType := 1 // Continue
	if resp.Action == "END" {
		msgType = 2 // End
	}

	// Legacy Response Format
	type legacyResponse struct {
		MessageType int    `json:"messageType"`
		USSDString  string `json:"ussdString"`
		// Some legacy systems expect boolean "EndSession" instead?
		// User example didn't show response, mirroring Request format usually works.
	}

	out := legacyResponse{
		MessageType: msgType,
		USSDString:  resp.Message,
	}

	return json.NewEncoder(w).Encode(out)
}
