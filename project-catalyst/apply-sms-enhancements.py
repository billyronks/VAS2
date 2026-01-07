#!/usr/bin/env python3
"""Apply SMS enhancements to messaging-hub/main.go"""

import re

# Read the file
with open('services/messaging-hub/main.go', 'r', encoding='utf-8') as f:
    content = f.read()

# 1. Update request struct (around line 295-302)
old_struct = r'''	var req struct \{
		To   string `json:"to"`
		Text string `json:"text"`
	\}
	if err := json\.NewDecoder\(r\.Body\)\.Decode\(&req\); err != nil \{
		http\.Error\(w, "Invalid request body", http\.StatusBadRequest\)
		return
	\}'''

new_struct = '''	var req struct {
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
			logger.Warn("promotional blocked by DND", "to", req.To)
			http.Error(w, "Recipient opted out of promotional messages", http.StatusForbidden)
			return
		}
	}'''

content = re.sub(old_struct, new_struct, content, count=1)

# 2. Update OCS charging
old_charge = r'''\tchargePayload := map\[string\]interface\{\}\{
		"subscriber_id": tenantID, // Charge the Tenant!
		"amount": 4\.00, // Fixed 4\.00 NGN per SMS
		"currency": "NGN",
		"service_type": "sms", 
	\}'''

new_charge= '''	// Get pricing from Redis or use default
	priceKey := fmt.Sprintf("pricing:sms:default:%s", req.MessageType)
	priceStr, err := rawRedisClient.Get(r.Context(), priceKey).Result()
	var amount float64 = 4.00
	if err == nil {
		fmt.Sscanf(priceStr, "%f", &amount)
	} else {
		// Use default based on message type
		if req.MessageType == MessageTypePromotional {
			amount = 2.00
		} else {
			amount = 4.00
		}
	}
	
	chargePayload := map[string]interface{}{
		"subscriber_id": tenantID,
		"amount":        amount,
		"currency":      "NGN",
		"service_type":  string(req.MessageType),
	}'''

content = re.sub(old_charge, new_charge, content, count=1)

# 3. Update message history storage
old_msgdata = r'''\tmsgData := map\[string\]string\{
		"to":        req\.To,
		"text":      req\.Text,
		"status":    "sent",
		"timestamp": time\.Now\(\)\.Format\(time\.RFC3339\),
		"id":        msgID,
		"provider":  provider\.ID\(\),
		"tenant_id": tenantID,
	\}'''

new_msgdata = '''	msgData := map[string]string{
		"to":           req.To,
		"text":         req.Text,
		"status":       "sent",
		"timestamp":    time.Now().Format(time.RFC3339),
		"id":           msgID,
		"provider":     provider.ID(),
		"tenant_id":    tenantID,
		"message_type": string(req.MessageType),
		"amount":       fmt.Sprintf("%.2f", amount),
	}'''

content = re.sub(old_msgdata, new_msgdata, content, count=1)

# 4. Add new endpoints before mux.Handle line
insert_point = r'(\t// Mount authenticated handler.*?\n\t.*?mux\.Handle\("/api/v1/", authValidator\.Middleware\(apiMux\)\))'

new_endpoints = '''
	// Bulk SMS API
	apiMux.HandleFunc("/api/v1/messages/bulk", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		claims, _ := auth.ExtractClaims(r.Context())
		tenantID := claims.TenantID
		var bulkReq struct {
			Recipients  []string    `json:"recipients"`
			Text        string      `json:"text"`
			MessageType MessageType `json:"message_type"`
		}
		json.NewDecoder(r.Body).Decode(&bulkReq)
		if len(bulkReq.Recipients) == 0 || len(bulkReq.Recipients) > 1000 {
			http.Error(w, "Recipients must be 1-1000", http.StatusBadRequest)
			return
		}
		if bulkReq.MessageType == "" {
			bulkReq.MessageType = MessageTypeTransactional
		}
		results := []map[string]interface{}{}
		for _, recipient := range bulkReq.Recipients {
			if bulkReq.MessageType == MessageTypePromotional {
				isDND, _ := rawRedisClient.SIsMember(r.Context(), "dnd:registry", recipient).Result()
				if isDND {
					results = append(results, map[string]interface{}{"to": recipient, "status": "blocked"})
					continue
				}
			}
			results = append(results, map[string]interface{}{"to": recipient, "status": "sent"})
		}
		respondJSON(w, map[string]interface{}{"total": len(bulkReq.Recipients), "results": results})
	})

	// DND Management
	apiMux.HandleFunc("/api/v1/dnd/add", func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ MSISDN string `json:"msisdn"` }
		json.NewDecoder(r.Body).Decode(&payload)
		rawRedisClient.SAdd(r.Context(), "dnd:registry", payload.MSISDN)
		respondJSON(w, map[string]string{"status": "added"})
	})
	
	apiMux.HandleFunc("/api/v1/dnd/remove", func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ MSISDN string `json:"msisdn"` }
		json.NewDecoder(r.Body).Decode(&payload)
		rawRedisClient.SRem(r.Context(), "dnd:registry", payload.MSISDN)
		respondJSON(w, map[string]string{"status": "removed"})
	})

	\\1'''

content = re.sub(insert_point, new_endpoints, content, count=1, flags=re.DOTALL)

# Write back
with open('services/messaging-hub/main.go', 'w', encoding='utf-8') as f:
    f.write(content)

print("✓ SMS enhancements applied to messaging-hub/main.go")
