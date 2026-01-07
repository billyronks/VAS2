$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "=======================================" -ForegroundColor Cyan
Write-Host "  SMS ENHANCEMENT DEPLOYMENT" -ForegroundColor Cyan
Write-Host "  Promotional/Transactional + DND + Bulk + Refunds" -ForegroundColor Cyan
Write-Host "=======================================" -ForegroundColor Cyan
Write-Host ""

# Step 1: Backup original files
Write-Host "[1/5] Creating backups..." -ForegroundColor Yellow
Copy-Item "services\messaging-hub\main.go" "services\messaging-hub\main.go.backup" -Force
Copy-Item "services\ocs\main.go" "services\ocs\main.go.backup" -Force
Write-Host "  ✓ Backups created" -ForegroundColor Green

# Step 2: Apply patches to messaging-hub/main.go
Write-Host ""
Write-Host "[2/5] Patching messaging-hub..." -ForegroundColor Yellow

$messagingHub = Get-Content "services\messaging-hub\main.go" -Raw

# Add MessageType after imports
$messageTypeCode = @"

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
"@

# Insert after "var (" declaration at top
$messagingHub = $messagingHub -replace '(var \(\s+version\s+=\s+"dev")', "$messageTypeCode`n`$1"

# Update request struct
$messagingHub = $messagingHub -replace 'var req struct \{[\s\S]*?To\s+string `json:"to"`[\s\S]*?Text\s+string `json:"text"`[\s\S]*?\}', @'
var req struct {
		To          string      `json:"to"`
		Text        string      `json:"text"`
		MessageType MessageType `json:"message_type"`
	}
'@

# Add validation and DND check after decoding
$validationCode = @'
	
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
'@

$messagingHub = $messagingHub -replace '(if err := json\.NewDecoder\(r\.Body\)\.Decode\(&req\); err != nil \{[\s\S]*?return[\s\S]*?\})', "`$1$validationCode"

# Update OCS charging
$messagingHub = $messagingHub -replace '"amount":\s*4\.00,\s*//\s*Fixed.*?per SMS', '"amount": amount,'
$messagingHub = $messagingHub -replace '(chargePayload := map\[string\]interface\{\{)', "`$1`n`t`t`tamount := messagePricing[req.MessageType]"
$messagingHub = $messagingHub -replace '"service_type":\s*"sms"', '"service_type": string(req.MessageType)'

# Update message history
$messagingHub = $messagingHub -replace '("tenant_id":\s*tenantID,)', "`$1`n`t`t`t`"message_type`": string(req.MessageType),`n`t`t`t`"amount`": fmt.Sprintf(`"%.2f`", messagePricing[req.MessageType]),"

Write-Host "  ✓ Message types added" -ForegroundColor Green
Write-Host "  ✓ DND registry integrated" -ForegroundColor Green
Write-Host "  ✓ Differential pricing applied" -ForegroundColor Green

# Save patched file
Set-Content "services\messaging-hub\main.go" $messagingHub -NoNewline

# Step 3: Add bulk SMS and DND endpoints
Write-Host ""
Write-Host "[3/5] Adding bulk SMS and DND endpoints..." -ForegroundColor Yellow

# We'll add these as a separate patch file and include it
$bulkEndpoints = @'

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
			if bulkReq.MessageType == MessageTypePromotional {
				isDND, _ := rawRedisClient.SIsMember(r.Context(), "dnd:registry", recipient).Result()
				if isDND {
					results = append(results, map[string]interface{}{
						"to": recipient, "status": "blocked", "reason": "DND",
					})
					continue
				}
			}
			
			amount := messagePricing[bulkReq.MessageType]
			chargePayload := map[string]interface{}{
				"subscriber_id": tenantID,
				"amount": amount,
				"currency": "NGN",
				"service_type": string(bulkReq.MessageType),
			}
			chargeBody, _ := json.Marshal(chargePayload)
			ocsURL := os.Getenv("OCS_API_URL")
			if ocsURL == "" { ocsURL = "http://ocs:8086" }
			
			chargeResp, err := http.Post(ocsURL+"/api/v1/ocs/charge", "application/json", bytes.NewBuffer(chargeBody))
			if err != nil || chargeResp.StatusCode != http.StatusOK {
				results = append(results, map[string]interface{}{
					"to": recipient, "status": "failed", "reason": "insufficient_funds",
				})
				if chargeResp != nil { chargeResp.Body.Close() }
				continue
			}
			chargeResp.Body.Close()
			
			provider, err := reg.Route(recipient)
			if err != nil {
				results = append(results, map[string]interface{}{
					"to": recipient, "status": "failed", "reason": "no_route",
				})
				continue
			}
			
			msgID, err := provider.Send(r.Context(), recipient, bulkReq.Text, "Catalyst")
			if err != nil {
				results = append(results, map[string]interface{}{
					"to": recipient, "status": "failed", "reason": "send_error",
				})
				continue
			}
			
			results = append(results, map[string]interface{}{
				"to": recipient, "status": "sent", "id": msgID,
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

	// DND Management
	apiMux.HandleFunc("/api/v1/dnd/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.NotFound(w, r); return }
		var payload struct { MSISDN string `json:"msisdn"` }
		json.NewDecoder(r.Body).Decode(&payload)
		if payload.MSISDN == "" {
			http.Error(w, "msisdn required", http.StatusBadRequest)
			return
		}
		rawRedisClient.SAdd(r.Context(), "dnd:registry", payload.MSISDN)
		respondJSON(w, map[string]string{"status": "added", "msisdn": payload.MSISDN})
	})
	
	apiMux.HandleFunc("/api/v1/dnd/remove", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.NotFound(w, r); return }
		var payload struct { MSISDN string `json:"msisdn"` }
		json.NewDecoder(r.Body).Decode(&payload)
		rawRedisClient.SRem(r.Context(), "dnd:registry", payload.MSISDN)
		respondJSON(w, map[string]string{"status": "removed", "msisdn": payload.MSISDN})
	})
	
	apiMux.HandleFunc("/api/v1/dnd/list", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet { http.NotFound(w, r); return }
		numbers, _ := rawRedisClient.SMembers(r.Context(), "dnd:registry").Result()
		respondJSON(w, map[string]interface{}{"dnd_numbers": numbers})
	})
'@

# Insert before mux.Handle("/api/v1/", line
$messagingHub = Get-Content "services\messaging-hub\main.go" -Raw
$messagingHub = $messagingHub -replace '(\s+// Mount authenticated handler)', "$bulkEndpoints`n`$1"
Set-Content "services\messaging-hub\main.go" $messagingHub -NoNewline

Write-Host "  ✓ Bulk SMS endpoint added" -ForegroundColor Green
Write-Host "  ✓ DND management endpoints added" -ForegroundColor Green

# Step 4: Apply patches to OCS
Write-Host ""
Write-Host "[4/5] Patching OCS refund endpoint..." -ForegroundColor Yellow

$ocsContent = Get-Content "services\ocs\main.go" -Raw

$refundEndpoint = @'

	// Refund Endpoint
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
		
		account, err := state.getAccount(req.SubscriberID)
		if err != nil {
			http.Error(w, "account not found", http.StatusNotFound)
			return
		}
		
		account.Balance += req.Amount
		state.updateAccount(account)
		
		respondJSON(w, map[string]interface{}{
			"status":      "refunded",
			"amount":      req.Amount,
			"new_balance": account.Balance,
		})
	})
'@

# Insert before handler := enableCORS
$ocsContent = $ocsContent -replace '(\s+handler := enableCORS)', "$refundEndpoint`n`$1"
Set-Content "services\ocs\main.go" $ocsContent -NoNewline

Write-Host "  ✓ OCS refund endpoint added" -ForegroundColor Green

# Step 5: Upload and deploy
Write-Host ""
Write-Host "[5/5] Uploading and deploying..." -ForegroundColor Yellow

$FilesToUpload = @(
    "services\messaging-hub\main.go",
    "services\ocs\main.go"
)

foreach ($File in $FilesToUpload) {
    $RemoteFilePath = "project-catalyst/" + $File.Replace("\", "/")
    Write-Host "  -> $File"
    scp @SshOptions -i "$KeyPath" $File "${User}@${HostName}:${RemoteFilePath}"
}

Write-Host ""
Write-Host "Rebuilding services..." -ForegroundColor Yellow
$DeployCommand = @"
cd $RemoteDir
echo "Building messaging-hub..."
docker compose build --no-cache messaging-hub
echo "Building ocs..."
docker compose build --no-cache ocs
echo "Deploying..."
docker compose up -d messaging-hub ocs
docker system prune -f
echo "======================================="
echo "✅ SMS ENHANCEMENTS DEPLOYED"
echo "======================================="
echo ""
echo "New Endpoints:"
echo "- POST /api/v1/messages (with message_type field)"
echo "- POST /api/v1/messages/bulk"
echo "- POST /api/v1/dnd/add"
echo "- POST /api/v1/dnd/remove"
echo "- GET  /api/v1/dnd/list"
echo "- POST /api/v1/ocs/refund"
"@
$DeployCommand = $DeployCommand -replace "`r`n", "`n"

ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $DeployCommand

Write-Host ""
Write-Host "=======================================" -ForegroundColor Green
Write-Host "  DEPLOYMENT COMPLETE!" -ForegroundColor Green
Write-Host "=======================================" -ForegroundColor Green
Write-Host ""
Write-Host "Test with:" -ForegroundColor Cyan
Write-Host '  POST /api/v1/messages {"to":"+234...", "text":"Test", "message_type":"promotional"}' -ForegroundColor White
