// SMS Enhancement Additions for messaging-hub/main.go
// Insert this code AFTER the existing /api/v1/messages handler (around line 382)

// Message Type Classification
type MessageType string

const (
	MessageTypeTransactional MessageType = "transactional"
	MessageTypePromotional   MessageType = "promotional"
)

var messagePricing = map[MessageType]float64{
	MessageTypeTransactional: 4.00,
	MessageTypePromotional:   2.00,
}

// Enhanced Single Message Handler (replaces existing /api/v1/messages POST logic)
func handleEnhancedMessage(w http.ResponseWriter, r *http.Request, tenantID string, reg *providers.Registry, rawRedisClient *redis.Client, logger *slog.Logger) {
	var req struct {
		To          string      `json:"to"`
		Text        string      `json:"text"`
		MessageType MessageType `json:"message_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Default to transactional
	if req.MessageType == "" {
		req.MessageType = MessageTypeTransactional
	}

	// Validate
	if req.MessageType != MessageTypeTransactional && req.MessageType != MessageTypePromotional {
		http.Error(w, "Invalid message_type", http.StatusBadRequest)
		return
	}

	// DND Check for promotional
	if req.MessageType == MessageTypePromotional {
		isDND, _ := rawRedisClient.SIsMember(r.Context(), "dnd:registry", req.To).Result()
		if isDND {
			logger.Warn("blocked by DND", "to", req.To)
			http.Error(w, "Recipient opted out of promotional messages", http.StatusForbidden)
			return
		}
	}

	// Firewall check
	fwURL := os.Getenv("FIREWALL_API_URL")
	if fwURL == "" {
		fwURL = "http://firewall-service:8082"
	}
	fwPayload := map[string]interface{}{
		"id":        "msg-" + time.Now().Format("20060102150405"),
		"sender":    tenantID,
		"recipient": req.To,
		"content":   req.Text,
		"protocol":  "sms",
	}
	if fwBody, err := json.Marshal(fwPayload); err == nil {
		fwResp, err := http.Post(fwURL+"/api/v1/check", "application/json", bytes.NewBuffer(fwBody))
		if err == nil {
			defer fwResp.Body.Close()
			var fwRes struct{ Verdict string `json:"verdict"` }
			if json.NewDecoder(fwResp.Body).Decode(&fwRes) == nil && fwRes.Verdict == "block" {
				logger.Warn("message blocked by firewall", "to", req.To)
				http.Error(w, "Message blocked by security policy", http.StatusForbidden)
				return
			}
		}
	}

	// OCS Charging with differential pricing
	amount := messagePricing[req.MessageType]
	ocsURL := os.Getenv("OCS_API_URL")
	if ocsURL == "" {
		ocsURL = "http://ocs:8086"
	}
	chargePayload := map[string]interface{}{
		"subscriber_id": tenantID,
		"amount":        amount,
		"currency":      "NGN",
		"service_type":  string(req.MessageType),
	}
	chargeBody, _ := json.Marshal(chargePayload)
	chargeResp, err := http.Post(ocsURL+"/api/v1/ocs/charge", "application/json", bytes.NewBuffer(chargeBody))
	if err != nil || chargeResp.StatusCode != http.StatusOK {
		logger.Error("payment failed", "error", err)
		http.Error(w, "Payment Required (Insufficient Funds)", http.StatusPaymentRequired)
		return
	}
	chargeResp.Body.Close()

	// Send message
	provider, err := reg.Route(req.To)
	if err != nil {
		logger.Error("no provider available", "error", err)
		http.Error(w, "No route available", http.StatusServiceUnavailable)
		return
	}

	msgID, err := provider.Send(r.Context(), req.To, req.Text, "Catalyst")
	if err != nil {
		logger.Error("failed to send message", "provider", provider.ID(), "error", err)
		http.Error(w, "Failed to send message", http.StatusInternalServerError)
		return
	}

	// Store in history
	msgData := map[string]string{
		"to":           req.To,
		"text":         req.Text,
		"status":       "sent",
		"timestamp":    time.Now().Format(time.RFC3339),
		"id":           msgID,
		"provider":     provider.ID(),
		"tenant_id":    tenantID,
		"message_type": string(req.MessageType),
		"amount":       fmt.Sprintf("%.2f", amount),
	}
	if data, err := json.Marshal(msgData); err == nil {
		rawRedisClient.LPush(context.Background(), "messages:history", data)
	}

	resp := map[string]interface{}{
		"status":   "sent",
		"provider": provider.ID(),
		"messages": []map[string]string{{"id": msgID}},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
