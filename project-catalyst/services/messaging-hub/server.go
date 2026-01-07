package main

import (
	"strings"
	"context"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/catalyst/vas/services/messaging-hub/internal/channels/whatsapp"
	"github.com/catalyst/vas/services/messaging-hub/internal/providers"
	httpprov "github.com/catalyst/vas/services/messaging-hub/internal/providers/http"
	"github.com/catalyst/vas/services/messaging-hub/internal/providers/smpp"
	"github.com/catalyst/vas/services/messaging-hub/internal/models"
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/server"
	"github.com/project-catalyst/pkg/auth"
)

// Message Type Classification
type MessageType string

const (
	MessageTypeTransactional MessageType = "transactional"
	MessageTypePromotional   MessageType = "promotional"
)

var (
	version   = "dev"
	commit    = "none"
	buildTime = "unknown"

	globalReg *providers.Registry
)


// Telco detection from Nigerian phone prefixes
func detectTelco(phone string) string {
	prefixes := map[string][]string{
		"MTN":     {"0803", "0806", "0810", "0813", "0814", "0816", "0903", "0906"},
		"Airtel":  {"0802", "0808", "0812", "0901", "0902", "0907", "0912"},
		"Glo":     {"0805", "0807", "0811", "0815", "0905"},
		"9mobile": {"0809", "0817", "0818", "0908", "0909"},
	}
	
	// Clean phone number
	cleanPhone := strings.TrimPrefix(phone, "+234")
	if !strings.HasPrefix(cleanPhone, "0") {
		cleanPhone = "0" + cleanPhone
	}
	
	// Match prefix
	for telco, prefixList := range prefixes {
		for _, prefix := range prefixList {
			if strings.HasPrefix(cleanPhone, prefix) {
				return telco
			}
		}
	}
	return "default"
}

func main() {
	fmt.Println("DEBUG: Check 1 - Main Start")
	healthCheck := flag.Bool("health-check", false, "Run health check")
	flag.Parse()

	if *healthCheck {
		if err := runHealthCheck(); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting messaging-hub", "version", version, "commit", commit, "build_time", buildTime)
	fmt.Println("DEBUG: Check 2 - Logger Init")

	// Load configuration
	cfgService, err := config.FromEnv("MESSAGING_HUB_")
	if err != nil {
		fmt.Println("DEBUG: Config Load Failed")
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}
	fmt.Println("DEBUG: Check 3 - Config Loaded")

	// Redis Configuration
	redisAddrs := cfgService.DBaaSRedisAddrs
	if len(redisAddrs) == 0 {
		redisAddrs = []string{"localhost:6379"}
	}
	redisPassword := os.Getenv("MESSAGING_HUB_REDIS_PASSWORD")

	fmt.Println("DEBUG: Check 4 - Connecting Dragonfly")
	// Dragonfly Client (for WhatsApp Service - implements specific interface)
	dragonflyClient, err := dragonfly.NewClient(dragonfly.Config{
		Addrs:    redisAddrs,
		Password: redisPassword,
		DB:       0,
		PoolSize: 10,
	})
	if err != nil {
		fmt.Println("DEBUG: Dragonfly Failed")
		logger.Error("failed to connect to dragonfly", "error", err)
		os.Exit(1)
	}
	fmt.Println("DEBUG: Check 5 - Dragonfly Connected")
	defer dragonflyClient.Close()

	// Raw Redis Client (for History Lists logic - LPush/LRange)
	rawRedisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddrs[0],
		Password: redisPassword,
		DB:       0,
	})
	defer rawRedisClient.Close()
	
	// Configuration (should be loaded from env/config file)
	// --- PROVIDER REGISTRY SETUP ---
	globalReg = providers.NewRegistry()


	// 1. Initialize HTTP Provider (WhatsApp) - HARDCODED BACKUP
	waCfg := whatsapp.Config{
		APIURL:        os.Getenv("WHATSAPP_API_URL"),
		AccessToken:   os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		PhoneNumberID: os.Getenv("WHATSAPP_PHONE_NUMBER_ID"),
		VerifyToken:   os.Getenv("WHATSAPP_VERIFY_TOKEN"),
		Timeout:       10 * time.Second,
		RedisClient:   dragonflyClient,
	}
	waClient := whatsapp.New(waCfg)
	httpProvider := httpprov.New("whatsapp-1", waClient)
	globalReg.Register(httpProvider)

	// SEED DATA: MTN SMPP Provider
	/*
	mtnSmppCfg := smpp.Config{
		ID:         "mtn-smpp-1",
		Addr:       "197.210.3.229:10000",
		User:       "BILL1348980Bulk",
		Password:   "cde3#$%^",
		SystemType: "Bulk", 
		SourceAddr: "Catalyst",
	}
	*/
	/*
	mtnSmpp, err := smpp.New(logger, mtnSmppCfg)
	if err != nil {
		logger.Error("failed to init seed smpp provider", "error", err)
	} else {
		globalReg.Register(mtnSmpp)
		logger.Info("globalRegistered seed smpp provider", "id", "mtn-smpp-1")
	}
	*/

	// HELPER: Re-load providers from Redis
	loadProviders := func() {
		ctx := context.Background()
		// Scan for all provider configs: "config:provider:*"
		// Simpler: Use a Set "providers:list" containing IDs, then get "config:provider:{ID}"
		// For MVP: We will use a Hash "providers:configs" where Key=ID, Value=JSON
		configs, err := rawRedisClient.HGetAll(ctx, "providers:configs").Result()
		if err != nil {
			logger.Error("failed to load dynamic providers", "error", err)
			return
		}
		
		logger.Info("loading dynamic providers", "count", len(configs))
		
		for _, data := range configs {
			var cfg models.ProviderConfig
			if err := json.Unmarshal([]byte(data), &cfg); err != nil {
				logger.Error("invalid provider config json", "error", err)
				continue
			}
			
			if !cfg.Validate() {
				logger.Warn("skipping invalid provider config", "id", cfg.ID)
				continue
			}

			// Instantiate based on type
			switch cfg.Type {
			case models.ProviderTypeSMPP:
				smppCfg := smpp.Config{
					ID:         cfg.ID,
					Addr:       cfg.Config["addr"],
					User:       cfg.Config["user"],
					Password:   cfg.Config["password"],
					SystemType: cfg.Config["systemType"],
					SourceAddr: cfg.Config["sourceAddr"], // Optional
				}
				if smppCfg.SourceAddr == "" { smppCfg.SourceAddr = "Catalyst" }
				
				p, err := smpp.New(logger, smppCfg)
				if err != nil {
					logger.Error("failed to init dynamic smpp provider", "id", cfg.ID, "error", err)
					continue
				}
				globalReg.Register(p)
				if cfg.IsDefault {
					globalReg.SetDefault(p.ID())
				}
				logger.Info("globalRegistered dynamic smpp provider", "id", p.ID())

			case models.ProviderTypeHTTP:
				// Generic HTTP not fully implemented in models yet, assuming it matches WA or Generic
				// For now, skipping generic HTTP dynamic loading unless we refactor HTTP provider
				logger.Info("dynamic http provider loading not fully implemented yet", "id", cfg.ID)
			}
		}
	}
	
	// Initial Load
	_ = loadProviders // Suppress unused error but do not call
	// loadProviders()

	// 2. Initialize SMPP Provider (Legacy Env Var Support)
	smppAddr := os.Getenv("MESSAGING_SMPP_ADDR") 
	if smppAddr != "" {
		// ... existing env var logic ...
		// We keep this for backward compatibility for now
	}

	defer globalReg.CloseAll()

	// --- AUTHENTICATION SETUP ---
	authValidator := auth.Validator{
		Issuer:    cfgService.JWTIssuer,
		Audiences: cfgService.AllowedAudiences,
		Secret:    []byte(cfgService.JWTSecret),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Wrap api handler with auth middleware
	apiMux := http.NewServeMux()
	
	// --- PROVIDER MANAGEMENT API ---
	apiMux.HandleFunc("/api/v1/providers", func(w http.ResponseWriter, r *http.Request) {
		// Verify Admin (later) - for now relies on valid Token
		
		if r.Method == http.MethodGet {
			// List all configs with status
			configs, err := rawRedisClient.HGetAll(r.Context(), "providers:configs").Result()
			if err != nil {
				http.Error(w, "failed to fetch providers", http.StatusInternalServerError)
				return
			}
			
			// Build response with status
			type ProviderResponse struct {
				models.ProviderConfig
				Status string `json:"status"`
			}
			
			var list []ProviderResponse
			for _, data := range configs {
				var p models.ProviderConfig
				if json.Unmarshal([]byte(data), &p) == nil {
					// Get status from registry
					status := "inactive"
					if provider, err := globalReg.Get(p.ID); err == nil {
						status = provider.Status()
					}
					list = append(list, ProviderResponse{
						ProviderConfig: p,
						Status:         status,
					})
				}
			}
			respondJSON(w, list)
			return
		}

		if r.Method == http.MethodPost {
			var payload models.ProviderConfig
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			if !payload.Validate() {
				http.Error(w, "invalid provider config fields", http.StatusBadRequest)
				return
			}
			
			// Save to Redis
			payload.UpdatedAt = time.Now()
			if payload.CreatedAt.IsZero() { payload.CreatedAt = time.Now() }
			
			data, _ := json.Marshal(payload)
			if err := rawRedisClient.HSet(r.Context(), "providers:configs", payload.ID, data).Err(); err != nil {
				http.Error(w, "failed to save provider", http.StatusInternalServerError)
				return
			}
			
			// TODO: Hot Reload - instantiate and register provider
			respondWithStatus(w, payload, http.StatusCreated)
			return
		}
		
		// PUT /api/v1/providers?id=xxx or /api/v1/providers/xxx
		if r.Method == http.MethodPut {
			providerID := r.URL.Query().Get("id")
			if providerID == "" {
				http.Error(w, "provider id required", http.StatusBadRequest)
				return
			}
			
			var payload models.ProviderConfig
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			
			// Ensure ID matches
			if payload.ID != providerID {
				http.Error(w, "id mismatch", http.StatusBadRequest)
				return
			}
			
			if !payload.Validate() {
				http.Error(w, "invalid provider config fields", http.StatusBadRequest)
				return
			}
			
			// Update timestamps
			payload.UpdatedAt = time.Now()
			
			// Save to Redis
			data, _ := json.Marshal(payload)
			if err := rawRedisClient.HSet(r.Context(), "providers:configs", payload.ID, data).Err(); err != nil {
				http.Error(w, "failed to update provider", http.StatusInternalServerError)
				return
			}
			
			// TODO: Hot reload - remove old instance, create new one
			logger.Info("provider updated (hot reload not yet implemented)", "id", payload.ID)
			
			respondJSON(w, payload)
			return
		}
		
		// DELETE /api/v1/providers?id=xxx
		if r.Method == http.MethodDelete {
			providerID := r.URL.Query().Get("id")
			if providerID == "" {
				http.Error(w, "provider id required", http.StatusBadRequest)
				return
			}
			
			// Remove from Redis
			if err := rawRedisClient.HDel(r.Context(), "providers:configs", providerID).Err(); err != nil {
				http.Error(w, "failed to delete provider", http.StatusInternalServerError)
				return
			}
			
			// Unregister from runtime registry
			if err := globalReg.Unregister(providerID); err != nil {
				logger.Warn("failed to unregister provider", "id", providerID, "error", err)
			}
			
			w.WriteHeader(http.StatusNoContent)
			return
		}
		
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	// POST /api/v1/providers/restart?id=xxx - Restart/reconnect a provider
	apiMux.HandleFunc("/api/v1/providers/restart", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		providerID := r.URL.Query().Get("id")
		if providerID == "" {
			http.Error(w, "provider id required", http.StatusBadRequest)
			return
		}
		
		// Fetch config from Redis
		data, err := rawRedisClient.HGet(r.Context(), "providers:configs", providerID).Result()
		if err != nil {
			http.Error(w, "provider not found", http.StatusNotFound)
			return
		}
		
		var cfg models.ProviderConfig
		if err := json.Unmarshal([]byte(data), &cfg); err != nil {
			http.Error(w, "invalid provider config", http.StatusInternalServerError)
			return
		}
		
		// Unregister old instance (if exists)
		_ = globalReg.Unregister(providerID)
		
		// Reinitialize based on type
		switch cfg.Type {
		case models.ProviderTypeSMPP:
			smppCfg := smpp.Config{
				ID:         cfg.ID,
				Addr:       cfg.Config["addr"],
				User:       cfg.Config["user"],
				Password:   cfg.Config["password"],
				SystemType: cfg.Config["systemType"],
				SourceAddr: cfg.Config["sourceAddr"],
			}
			if smppCfg.SourceAddr == "" {
				smppCfg.SourceAddr = "Catalyst"
			}
			
			p, err := smpp.New(logger, smppCfg)
			if err != nil {
				logger.Error("failed to restart smpp provider", "id", cfg.ID, "error", err)
				http.Error(w, fmt.Sprintf("failed to restart: %v", err), http.StatusInternalServerError)
				return
			}
			
			globalReg.Register(p)
			if cfg.IsDefault {
				globalReg.SetDefault(p.ID())
			}
			logger.Info("provider restarted successfully", "id", p.ID())
			
		case models.ProviderTypeHTTP:
			// HTTP providers don't need reconnection
			respondJSON(w, map[string]string{"message": "HTTP providers don't require restart"})
			return
			
		default:
			http.Error(w, "unsupported provider type", http.StatusBadRequest)
			return
		}
		
		respondJSON(w, map[string]string{"status": "restarted", "id": providerID})
	})

	apiMux.HandleFunc("/api/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		// Extract Claims
		claims, ok := auth.ExtractClaims(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		tenantID := claims.TenantID
		if tenantID == "" {
			http.Error(w, "Invalid Token: missing tenant_id", http.StatusForbidden)
			return
		}


		fmt.Println("DEBUG: Handler Start")
		defer func() {
			if err := recover(); err != nil {
				fmt.Printf("DEBUG: PANIC RECOVERED: %v\n", err)
				logger.Error("PANIC in message handler", "error", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		if r.Method == http.MethodGet {
			// List messages from Redis
			ctx := r.Context()
			messages, err := rawRedisClient.LRange(ctx, "messages:history", 0, 99).Result()
			if err != nil {
				logger.Error("failed to list messages", "error", err)
				http.Error(w, "Failed to list messages", http.StatusInternalServerError)
				return
			}

			var history []map[string]string
			for _, msg := range messages {
				var m map[string]string
				if err := json.Unmarshal([]byte(msg), &m); err == nil {
					history = append(history, m)
				}
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{"messages": history})
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Unified Request Payload
		var req struct {
			Sender      string      `json:"sender"` // Sender ID override
			To          []string    `json:"to"`     // Array of recipients
			Text        string      `json:"text"`
			MessageType MessageType `json:"messageType"`
		}
		
		fmt.Println("DEBUG: Decoding Body")
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Validation
		if len(req.To) == 0 {
			http.Error(w, "Recipients list (to) is empty", http.StatusBadRequest)
			return
		}
		if req.MessageType == "" {
			req.MessageType = MessageTypeTransactional
		}
		if req.Sender == "" {
			req.Sender = "Catalyst" // Default
		}

		fmt.Printf("DEBUG: Payload: %+v\n", req)
        
        // ... (skipping unchanged validation lines for brevity in replacing, actually need to match target)

		// Process Results
		results := []map[string]interface{}{}
		
		// Common Config
		fwURL := os.Getenv("FIREWALL_API_URL")
		if fwURL == "" { fwURL = "http://firewall-service:8082" }
		ocsURL := os.Getenv("OCS_API_URL")
		if ocsURL == "" { ocsURL = "http://ocs:8086" }

		for i, recipient := range req.To {
			fmt.Printf("DEBUG: Processing #%d: %s\n", i, recipient)
			// Normalize Status
			status := "pending"
			
			// 1. DND Check (Promotional Only)
			if req.MessageType == MessageTypePromotional {
                fmt.Println("DEBUG: Checking DND")
				isDND, _ := rawRedisClient.SIsMember(r.Context(), "dnd:globalRegistry", recipient).Result()
				if isDND {
					results = append(results, map[string]interface{}{"to": recipient, "status": "blocked", "reason": "dnd"})
					continue
				}
			}
			
			// 2. FIREWALL CHECK
            fmt.Println("DEBUG: Checking Firewall")
			// Use TenantID as sender identity for Firewall
			fwPayload := map[string]interface{}{
				"id": "msg-" + time.Now().Format("20060102150405"),
				"sender": tenantID, 
				"recipient": recipient,
				"content": req.Text,
				"protocol": "whatsapp", // TODO: Determine protocol dynamically?
			}
			blocked := false
			if fwBody, err := json.Marshal(fwPayload); err == nil {
				fwResp, err := http.Post(fwURL+"/api/v1/check", "application/json", bytes.NewBuffer(fwBody))
				if err == nil {
					defer fwResp.Body.Close()
					var fwRes struct { Verdict string `json:"verdict"` }
					if json.NewDecoder(fwResp.Body).Decode(&fwRes) == nil && fwRes.Verdict == "block" {
						logger.Warn("message blocked by firewall", "to", recipient, "content", req.Text, "tenant_id", tenantID)
						results = append(results, map[string]interface{}{"to": recipient, "status": "blocked", "reason": "firewall"})
						blocked = true
					}
				}
			}
			if blocked { continue }

			// 3. OCS CHARGING (Per Message)
            fmt.Println("DEBUG: Charging OCS")
			// Deduct 4.00 NGN per recipient
			chargePayload := map[string]interface{}{
				"subscriber_id": tenantID, 
				"amount": 4.00, 
				"currency": "NGN",
				"service_type": "sms", 
			}
			paid := false
			if chargeBody, err := json.Marshal(chargePayload); err == nil {
				chargeResp, err := http.Post(ocsURL+"/api/v1/ocs/charge", "application/json", bytes.NewBuffer(chargeBody))
				if err != nil || chargeResp.StatusCode != http.StatusOK {
					logger.Error("payment failed", "error", err, "status", chargeResp.StatusCode)
					results = append(results, map[string]interface{}{"to": recipient, "status": "failed", "reason": "payment_required"})
					paid = false
				} else {
					chargeResp.Body.Close()
					paid = true
				}
			}
			if !paid { continue }

			// 4. SEND MESSAGE (via Registry)
            fmt.Println("DEBUG: Routing")
			provider, err := globalReg.Route(recipient) 
			if err != nil {
                fmt.Printf("DEBUG: Route Failed: %v\n", err)
				logger.Error("no provider available", "error", err)
				results = append(results, map[string]interface{}{"to": recipient, "status": "failed", "reason": "no_route"})
				continue
			}
            fmt.Printf("DEBUG: Provider Found: %s\n", provider.ID())

			// Use custom From/SenderID
            fmt.Println("DEBUG: Calling Send")
			msgID, err := provider.Send(r.Context(), recipient, req.Text, req.Sender)
            fmt.Println("DEBUG: Send Returned")
			
			if err != nil {
				logger.Error("failed to send message", "provider", provider.ID(), "error", err)
				results = append(results, map[string]interface{}{"to": recipient, "status": "failed", "reason": "provider_error"})
				continue
			}

			// Success
			status = "sent"
			results = append(results, map[string]interface{}{"to": recipient, "status": status, "id": msgID, "provider": provider.ID()})

			// Store in Redis History
			msgData := map[string]string{
				"to":        recipient,
				"text":      req.Text,
				"status":    status,
				"timestamp": time.Now().Format(time.RFC3339),
				"id":        msgID,
				"provider":  provider.ID(),
				"tenant_id": tenantID,
				"from":      req.Sender,
				"type":      string(req.MessageType),
			}
			if data, err := json.Marshal(msgData); err == nil {
				rawRedisClient.LPush(context.Background(), "messages:history", data)
			}
		}

        fmt.Println("DEBUG: Responding")
		respondJSON(w, map[string]interface{}{"total": len(req.To), "results": results})
	})

	// DND Management
	apiMux.HandleFunc("/api/v1/dnd/add", func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ MSISDN string `json:"msisdn"` }
		json.NewDecoder(r.Body).Decode(&payload)
		rawRedisClient.SAdd(r.Context(), "dnd:globalRegistry", payload.MSISDN)
		respondJSON(w, map[string]string{"status": "added"})
	})
	
	apiMux.HandleFunc("/api/v1/dnd/remove", func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ MSISDN string `json:"msisdn"` }
		json.NewDecoder(r.Body).Decode(&payload)
		rawRedisClient.SRem(r.Context(), "dnd:globalRegistry", payload.MSISDN)
		respondJSON(w, map[string]string{"status": "removed"})
	})

	
	// Pricing Configuration API
	apiMux.HandleFunc("/api/v1/pricing/sms", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Get all pricing
			keys, _ := rawRedisClient.Keys(r.Context(), "pricing:sms:*").Result()
			pricing := make(map[string]map[string]float64)
			for _, key := range keys {
				parts := strings.Split(key, ":")
				if len(parts) == 4 {
					telco := parts[2]
					msgType := parts[3]
					priceStr, _ := rawRedisClient.Get(r.Context(), key).Result()
					var price float64
					fmt.Sscanf(priceStr, "%f", &price)
					if pricing[telco] == nil {
						pricing[telco] = make(map[string]float64)
					}
					pricing[telco][msgType] = price
				}
			}
			respondJSON(w, pricing)
			return
		}
		
		if r.Method == http.MethodPost {
			var req struct {
				Telco       string  `json:"telco"`
				MessageType string  `json:"message_type"`
				Price       float64 `json:"price"`
				Currency    string  `json:"currency"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			
			// Validate
			if req.Telco == "" || req.MessageType == "" || req.Price <= 0 {
				http.Error(w, "Invalid pricing config", http.StatusBadRequest)
				return
			}
			
			// Store in Redis
			key := fmt.Sprintf("pricing:sms:%s:%s", req.Telco, req.MessageType)
			rawRedisClient.Set(r.Context(), key, fmt.Sprintf("%.2f", req.Price), 0)
			
			respondJSON(w, map[string]string{
				"status": "updated",
				"key":    key,
			})
			return
		}
	})

	// Mount authenticated handler at root (middleware will handle routing down)
	// Actually, we want to mount apiMux under /api/v1 prefix, but handled by auth middleware
	// Better pattern:
	// mux.Handle("/api/v1/", authValidator.Middleware(apiMux))
	// Because apiMux handles /api/v1/messages, we need to strip prefix or just handle full path
	// Let's rely on full path match in apiMux
	mux.Handle("/api/v1/", authValidator.Middleware(apiMux))

	// Apply CORS
	handler := enableCORS(mux)

	srv := server.NewHTTPServer(handler, ":8085", &server.Config{
		ReadHeaderTimeout: 5 * time.Second,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := srv.Start(ctx, logger); err != nil {
			logger.Error("server failed", "error", err)
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		logger.Info("shutting down")
	case <-ctx.Done():
		logger.Info("context cancelled")
	}
}

func runHealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8085/healthz", nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status code %d", resp.StatusCode)
	}

	return nil
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

func respondWithStatus(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}
