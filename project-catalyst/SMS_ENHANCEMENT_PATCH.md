# SMS Enhancement - Manual Patch Guide

## Overview
This guide documents all code changes needed for the enhanced SMS features. Apply these patches manually if automated deployment fails.

---

## File 1: services/messaging-hub/main.go

### Change 1: Add Message Type Constants (After imports, before main())

```go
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
```

### Change 2: Update Message Request Struct (Line ~287)

**Find:**
```go
var req struct {
	To   string `json:"to"`
	Text string `json:"text"`
}
```

**Replace with:**
```go
type MessageRequest struct {
	To          string      `json:"to"`
	Text        string      `json:"text"`
	MessageType MessageType `json:"message_type"`
}
var req MessageRequest
```

### Change 3: Add Message Type Validation (After decoding request)

```go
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
```

### Change 4: Update OCS Charging (Line ~326)

**Find:**
```go
chargePayload := map[string]interface{}{
	"subscriber_id": tenantID,
	"amount": 4.00,
	"currency": "NGN",
	"service_type": "sms",
}
```

**Replace with:**
```go
amount := messagePricing[req.MessageType]
chargePayload := map[string]interface{}{
	"subscriber_id": tenantID,
	"amount":        amount,
	"currency":      "NGN",
	"service_type":  string(req.MessageType),
}
```

### Change 5: Update Message History (Line ~365)

**Add to msgData map:**
```go
"message_type": string(req.MessageType),
"amount":       fmt.Sprintf("%.2f", messagePricing[req.MessageType]),
```

---

## File 2: Add Bulk SMS Endpoint (After /api/v1/messages handler)

```go
// Bulk SMS API
apiMux.HandleFunc("/api/v1/messages/bulk", func(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	claims, ok := auth.ExtractClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	tenantID := claims.TenantID
	
	var bulkReq struct {
		Recipients  []string    `json:"recipients"`
		Text        string      `json:"text"`
		MessageType MessageType `json:"message_type"`
	}
	json.NewDecoder(r.Body).Decode(&bulkReq)
	
	// Validate
	if len(bulkReq.Recipients) == 0 || len(bulkReq.Recipients) > 1000 {
		http.Error(w, "Recipients must be 1-1000", http.StatusBadRequest)
		return
	}
	
	if bulkReq.MessageType == "" {
		bulkReq.MessageType = MessageTypeTransactional
	}
	
	results := []map[string]interface{}{}
	successCount := 0
	
	for _, recipient := range bulkReq.Recipients {
		// DND check for promotional
		if bulkReq.MessageType == MessageTypePromotional {
			isDND, _ := rawRedisClient.SIsMember(r.Context(), "dnd:registry", recipient).Result()
			if isDND {
				results = append(results, map[string]interface{}{
					"to": recipient,
					"status": "blocked",
					"reason": "DND",
				})
				continue
			}
		}
		
		// OCS Charge
		amount := messagePricing[bulkReq.MessageType]
		chargePayload := map[string]interface{}{
			"subscriber_id": tenantID,
			"amount":        amount,
			"currency":      "NGN",
			"service_type":  string(bulkReq.MessageType),
		}
		chargeBody, _ := json.Marshal(chargePayload)
		ocsURL := os.Getenv("OCS_API_URL")
		if ocsURL == "" { ocsURL = "http://ocs:8086" }
		
		chargeResp, err := http.Post(ocsURL+"/api/v1/ocs/charge", "application/json", bytes.NewBuffer(chargeBody))
		if err != nil || chargeResp.StatusCode != http.StatusOK {
			results = append(results, map[string]interface{}{
				"to": recipient,
				"status": "failed",
				"reason": "insufficient_funds",
			})
			if chargeResp != nil {
				chargeResp.Body.Close()
			}
			continue
		}
		chargeResp.Body.Close()
		
		// Send message
		provider, err := reg.Route(recipient)
		if err != nil {
			results = append(results, map[string]interface{}{
				"to": recipient,
				"status": "failed",
				"reason": "no_route",
			})
			continue
		}
		
		msgID, err := provider.Send(r.Context(), recipient, bulkReq.Text, "Catalyst")
		if err != nil {
			results = append(results, map[string]interface{}{
				"to": recipient,
				"status": "failed",
				"reason": "send_error",
			})
			continue
		}
		
		results = append(results, map[string]interface{}{
			"to": recipient,
			"status": "sent",
			"id": msgID,
		})
		successCount++
	}
	
	respondJSON(w, map[string]interface{}{
		"total": len(bulkReq.Recipients),
		"success": successCount,
		"failed": len(bulkReq.Recipients) - successCount,
		"results": results,
	})
})
```

---

## File 3: Add DND Management API

```go
// DND Management
apiMux.HandleFunc("/api/v1/dnd", func(w http.ResponseWriter, r *http.Request) {
	// Extract action from path
	action := strings.TrimPrefix(r.URL.Path, "/api/v1/dnd/")
	
	var payload struct {
		MSISDN string `json:"msisdn"`
	}
	
	if r.Method == http.MethodPost {
		json.NewDecoder(r.Body).Decode(&payload)
		
		if payload.MSISDN == "" {
			http.Error(w, "msisdn required", http.StatusBadRequest)
			return
		}
		
		if action == "add" {
			err := rawRedisClient.SAdd(r.Context(), "dnd:registry", payload.MSISDN).Err()
			if err != nil {
				http.Error(w, "Failed to add to DND", http.StatusInternalServerError)
				return
			}
			respondJSON(w, map[string]string{"status": "added", "msisdn": payload.MSISDN})
			return
		}
		
		if action == "remove" {
			err := rawRedisClient.SRem(r.Context(), "dnd:registry", payload.MSISDN).Err()
			if err != nil {
				http.Error(w, "Failed to remove from DND", http.StatusInternalServerError)
				return
			}
			respondJSON(w, map[string]string{"status": "removed", "msisdn": payload.MSISDN})
			return
		}
	}
	
	if r.Method == http.MethodGet && action == "list" {
		numbers, err := rawRedisClient.SMembers(r.Context(), "dnd:registry").Result()
		if err != nil {
			http.Error(w, "Failed to list DND", http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]interface{}{"dnd_numbers": numbers})
		return
	}
	
	http.Error(w, "Invalid DND action", http.StatusBadRequest)
})
```

---

## File 4: services/ocs/main.go - Add Refund Endpoint

```go
// Add after /api/v1/ocs/charge endpoint

mux.HandleFunc("/api/v1/ocs/refund", func(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	
	var req struct {
		SubscriberID string  `json:"subscriber_id"`
		Amount       float64 `json:"amount"`
		Currency     string  `json:"currency"`
		Reason       string  `json:"reason"`
		MessageID    string  `json:"message_id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	
	// Credit the account (reverse charge)
	account, err := state.getAccount(req.SubscriberID)
	if err != nil {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}
	
	// Add refund amount
	account.Balance += req.Amount
	state.updateAccount(account)
	
	// Log refund transaction
	refundLog := map[string]interface{}{
		"subscriber_id": req.SubscriberID,
		"amount":        req.Amount,
		"currency":      req.Currency,
		"reason":        req.Reason,
		"message_id":    req.MessageID,
		"timestamp":     time.Now().Format(time.RFC3339),
		"type":          "refund",
	}
	logData, _ := json.Marshal(refundLog)
	redis.LPush(context.Background(), "ocs:refunds:history", logData)
	
	respondJSON(w, map[string]interface{}{
		"status":      "refunded",
		"amount":      req.Amount,
		"new_balance": account.Balance,
	})
})
```

---

## Deployment Instructions

1. **Backup current files**
2. **Apply patches manually** to each file
3. **Build & deploy:**
   ```powershell
   cd c:\Users\monad\Projects\VAS\project-catalyst
   # Upload modified files
   # Rebuild containers
   ```

4. **Test endpoints:**
   - Promotional SMS: `POST /api/v1/messages` with `message_type: "promotional"`
   - Bulk SMS: `POST /api/v1/messages/bulk`
   - DND Add: `POST /api/v1/dnd/add` with `{" msisdn": "+234..."}`
   - Refund: `POST /api/v1/ocs/refund`

---

## Summary of Changes

| Feature | File | Lines Changed |
|---------|------|---------------|
| Message Types | messaging-hub/main.go | ~50 |
| Bulk SMS | messaging-hub/main.go | ~100 |
| DND Management | messaging-hub/main.go | ~60 |
| OCS Refund | ocs/main.go | ~40 |

**Total:** ~250 lines added/modified across 2 services
