package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	redisClient, err := dragonfly.NewClient(dragonfly.Config{
		Addrs:    redisAddrs,
		Password: os.Getenv("MESSAGING_HUB_REDIS_PASSWORD"), // Or from DBaaS secret
		DB:       0,
		PoolSize: 10,
	})
	if err != nil {
		logger.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Configuration (should be loaded from env/config file)
	cfg := whatsapp.Config{
		APIURL:        os.Getenv("WHATSAPP_API_URL"),
		AccessToken:   os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		PhoneNumberID: os.Getenv("WHATSAPP_PHONE_NUMBER_ID"),
		VerifyToken:   os.Getenv("WHATSAPP_VERIFY_TOKEN"),
		Timeout:       10 * time.Second,
		RedisClient:   redisClient,
	}

	waClient := whatsapp.New(cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("OK")); err != nil {
			logger.Error("failed to write health response", "error", err)
		}
	})

	mux.HandleFunc("/api/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// List messages from Redis
			ctx := r.Context()
			messages, err := redisClient.LRange(ctx, "messages:history", 0, 99).Result()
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

		resp, err := waClient.SendTextMessage(r.Context(), req.To, req.Text, false)
		if err != nil {
			logger.Error("failed to send message", "error", err)
			http.Error(w, "Failed to send message", http.StatusInternalServerError)
			return
		}

		// Store in Redis History
		msgData := map[string]string{
			"to":        req.To,
			"text":      req.Text,
			"status":    "sent",
			"timestamp": time.Now().Format(time.RFC3339),
			"id":        resp.MessageID,
		}
		if data, err := json.Marshal(msgData); err == nil {
			redisClient.LPush(context.Background(), "messages:history", data)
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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8085/health", nil)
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
