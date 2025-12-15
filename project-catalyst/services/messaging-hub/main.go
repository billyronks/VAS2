package main

import (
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
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/server"
)

var (
	version   = "dev"
	commit    = "none"
	buildTime = "unknown"
)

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
	cfg := whatsapp.Config{
		APIURL:        os.Getenv("WHATSAPP_API_URL"),
		AccessToken:   os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		PhoneNumberID: os.Getenv("WHATSAPP_PHONE_NUMBER_ID"),
		VerifyToken:   os.Getenv("WHATSAPP_VERIFY_TOKEN"),
		Timeout:       10 * time.Second,
		RedisClient:   dragonflyClient, // Use wrapper for WhatsApp
	}

	waClient := whatsapp.New(cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("OK")); err != nil {
			logger.Error("failed to write health response", "error", err)
		}
	})

	// Security Middleware (JWT)
	// secret := os.Getenv("MESSAGING_HUB_JWT_SECRET") // Assuming shared secret
    // authValidator := auth.Validator{Issuer: "sdp-core", Audiences: []string{"messaging-hub"}, Secret: []byte(secret)}

	mux.HandleFunc("/api/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		// Mock Auth for simplicity if token is present (Proper implementation requires shared secret env var)
		// if r.Header.Get("Authorization") == "" {
		// 	http.Error(w, "Unauthorized", http.StatusUnauthorized)
		// 	return
		// }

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

		var req struct {
			To   string `json:"to"`
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// 1. FIREWALL CHECK
		fwURL := os.Getenv("FIREWALL_API_URL")
		if fwURL == "" { fwURL = "http://firewall-service:8082" }
		
		fwPayload := map[string]interface{}{
			"id": "msg-" + time.Now().Format("20060102150405"),
			"sender": "system",
			"recipient": req.To,
			"content": req.Text,
			"protocol": "whatsapp",
		}
		if fwBody, err := json.Marshal(fwPayload); err == nil {
			fwResp, err := http.Post(fwURL+"/api/v1/check", "application/json", bytes.NewBuffer(fwBody))
			if err == nil {
				defer fwResp.Body.Close()
				var fwRes struct { Verdict string `json:"verdict"` }
				if json.NewDecoder(fwResp.Body).Decode(&fwRes) == nil && fwRes.Verdict == "block" {
					logger.Warn("message blocked by firewall", "to", req.To, "content", req.Text)
					http.Error(w, "Message blocked by security policy", http.StatusForbidden)
					return
				}
			} else {
				logger.Error("failed to call firewall", "error", err)
				// Fail open or close? Let's fail open for demo but log error
			}
		}

		// 2. OCS CHARGING
		ocsURL := os.Getenv("OCS_API_URL")
		if ocsURL == "" { ocsURL = "http://ocs:8086" }
		
		// Determine subscriber ID (Assuming 'To' is the subscriber for MT, or system is paying)
		// For A2P, usually the enterprise pays. Let's charge a default "enterprise_account" or the recipient?
		// For this verified flow, we charge the RECIPIENT (Mobile Terminated billing simulation)
		chargePayload := map[string]interface{}{
			"subscriber_id": req.To,
			"amount": 4.00, // Fixed 4.00 NGN per SMS
			"service_type": "sms", // CORRECTED KEY from service_id to service_type for OCS compatibility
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

		// 3. SEND MESSAGE
		resp, err := waClient.SendTextMessage(r.Context(), req.To, req.Text, false)
		if err != nil {
			logger.Error("failed to send message", "error", err)
			http.Error(w, "Failed to send message", http.StatusInternalServerError)
			return
		}

		// Store in Redis History using raw list commands
		msgID := ""
		if len(resp.Messages) > 0 {
			msgID = resp.Messages[0].ID
		}
		
		msgData := map[string]string{
			"to":        req.To,
			"text":      req.Text,
			"status":    "sent",
			"timestamp": time.Now().Format(time.RFC3339),
			"id":        msgID,
		}
		if data, err := json.Marshal(msgData); err == nil {
			rawRedisClient.LPush(context.Background(), "messages:history", data)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			logger.Error("failed to encode response", "error", err)
		}
	})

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
