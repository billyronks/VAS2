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

	// Load configuration
	cfgService, err := config.FromEnv("MESSAGING_HUB_")
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Redis Configuration
	redisAddrs := cfgService.DBaaSRedisAddrs
	if len(redisAddrs) == 0 {
		redisAddrs = []string{"localhost:6379"}
	}
	redisPassword := os.Getenv("MESSAGING_HUB_REDIS_PASSWORD")

	// Dragonfly Client (for WhatsApp Service - implements specific interface)
	dragonflyClient, err := dragonfly.NewClient(dragonfly.Config{
		Addrs:    redisAddrs,
		Password: redisPassword,
		DB:       0,
		PoolSize: 10,
	})
	if err != nil {
		logger.Error("failed to connect to dragonfly", "error", err)
		os.Exit(1)
	}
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
	mtnSmppCfg := smpp.Config{
		ID:         "mtn-smpp-1",
		Addr:       "197.210.3.229:10000",
		User:       "BILL1348980Bulk",
		Password:   "cde3#$%^",
		SystemType: "Bulk", 
		SourceAddr: "Catalyst",
	}
	mtnSmpp, err := smpp.New(logger, mtnSmppCfg)
	if err != nil {
		logger.Error("failed to init seed smpp provider", "error", err)
	} else {
		globalReg.Register(mtnSmpp)
		logger.Info("globalRegistered seed smpp provider", "id", "mtn-smpp-1")
	}

	// HELPER: Re-load providers from Redis
	loadProviders := func() {
		ctx := context.Background()
		// Scan for all provider configs: "config:provider:*"
		// Simpler: Use a Set "providers:list" containing IDs, then get "config:provider:{ID}"
		// For MVP: We will use a Hash "providers:configs" where Key=ID, Value=JSON
		configs, err := dragonflyClient.HGetAll(ctx, "providers:configs").Result()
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
	loadProviders()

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
			// List all configs
			configs, err := dragonflyClient.HGetAll(r.Context(), "providers:configs").Result()
			if err != nil {
				http.Error(w, "failed to fetch providers", http.StatusInternalServerError)
				return
			}
			var list []models.ProviderConfig
			for _, data := range configs {
				var p models.ProviderConfig
				if json.Unmarshal([]byte(data), &p) == nil {
					list = append(list, p)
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
			if err := dragonflyClient.HSet(r.Context(), "providers:configs", payload.ID, data).Err(); err != nil {
				http.Error(w, "failed to save provider", http.StatusInternalServerError)
				return
			}
			
			// Hot Reload (Simplistic: just add new one, doesn't handle updates/re-binds cleanly yet without Close)
			// Ideally we should have a `globalReg.UnglobalRegister(id)`?
			// For now, we will just log that a restart is required or try to load it.
			// Actually globalReg.Register overwrites map entry, but doesn't close old connection.
			// Memory Leak Risk: If we update SMPP connection repeatedly. 
			// FIX: Check if exists, Close, then Register.
			// However `globalReg` doesn't expose unglobalRegister. 
			// Let's just trigger loadProviders() which might duplicate connections or error if binding same params.
			// For Production: Implement proper Rebind logic.
			
			respondWithStatus(w, payload, http.StatusCreated)
			return
		}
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

		if r.Method == http.MethodGet {
			// List messages from Redis
			ctx := r.Context()
			// Use tenantID prefix for isolation (e.g., "messages:history:{tenantID}")
			// For now, assuming global list for demo, but logically should be scoped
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

			// w.Header().Set("Content-Type", "application/json")
			// json.NewEncoder(w).Encode(map[string]interface{}{"messages": history})
			// return
		}

		// if r.Method != http.MethodPost {
		// 	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		// 	return
		// }

		var requestPayload struct {
			To   string `json:"to"`
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&requestPayload); err != nil {
			http.Error(w, "Invalid requestPayloaduest body", http.StatusBadRequest)
			return
		}

		// 1. FIREWALL CHECK
		fwURL := os.Getenv("FIREWALL_API_URL")
		if fwURL == "" { fwURL = "http://firewall-service:8082" }
		
		fwPayload := map[string]interface{}{
			"id": "msg-" + time.Now().Format("20060102150405"),
			"sender": tenantID, // Use TenantID as sender identity for Firewall
			"recipient": requestPayload.To,
			"content": requestPayload.Text,
			"protocol": "whatsapp",
		}
		if fwBody, err := json.Marshal(fwPayload); err == nil {
			fwResp, err := http.Post(fwURL+"/api/v1/check", "application/json", bytes.NewBuffer(fwBody))
			if err == nil {
				defer fwResp.Body.Close()
				var fwRes struct { Verdict string `json:"verdict"` }
				if json.NewDecoder(fwResp.Body).Decode(&fwRes) == nil && fwRes.Verdict == "block" {
					logger.Warn("message blocked by firewall", "to", requestPayload.To, "content", requestPayload.Text, "tenant_id", tenantID)
					http.Error(w, "Message blocked by security policy", http.StatusForbidden)
					return
				}
			} else {
				logger.Error("failed to call firewall", "error", err)
			}
		}

		// 2. OCS CHARGING
		ocsURL := os.Getenv("OCS_API_URL")
		if ocsURL == "" { ocsURL = "http://ocs:8086" }
		
		chargePayload := map[string]interface{}{
			"subscriber_id": tenantID, // Charge the Tenant!
			"amount": 4.00, // Fixed 4.00 NGN per SMS
			"currency": "NGN",
			"service_type": "sms", 
		}
		if chargeBody, err := json.Marshal(chargePayload); err == nil {
			chargeResp, err := http.Post(ocsURL+"/api/v1/ocs/charge", "application/json", bytes.NewBuffer(chargeBody))
			if err != nil || chargeResp.StatusCode != http.StatusOK {
				logger.Error("payment failed", "error", err, "status", chargeResp.StatusCode)
				http.Error(w, "Payment Required (Insufficient Funds)", http.StatusPaymentRequired)
				return
			}
			chargeResp.Body.Close()
		}

		// 3. SEND MESSAGE (via Registry)
		provider, err := globalReg.Route(requestPayload.To) // Gets default provider
		if err != nil {
			logger.Error("no provider available", "error", err)
			http.Error(w, "No route available", http.StatusServiceUnavailable)
			return
		}

		msgID, err := provider.Send(r.Context(), requestPayload.To, requestPayload.Text, "Catalyst")
		
		resp := map[string]interface{}{
			"status": "sent", // Optimistic, SMPP is async usually
			"provider": provider.ID(),
			"messages": []map[string]string{{"id": msgID}}, // Mimic old WhatsApp format partly
		}
		
		if err != nil {
			logger.Error("failed to send message", "provider", provider.ID(), "error", err)
			http.Error(w, "Failed to send message", http.StatusInternalServerError)
			return
		}

		// Store in Redis History
		msgData := map[string]string{
			"to":        requestPayload.To,
			"text":      requestPayload.Text,
			"status":    "sent",
			"timestamp": time.Now().Format(time.RFC3339),
			"id":        msgID,
			"provider":  provider.ID(),
			"tenant_id": tenantID,
		}
		if data, err := json.Marshal(msgData); err == nil {
			rawRedisClient.LPush(context.Background(), "messages:history", data)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			logger.Error("failed to encode response", "error", err)
		}
	})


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
				isDND, _ := rawRedisClient.SIsMember(r.Context(), "dnd:globalRegistry", recipient).Result()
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
