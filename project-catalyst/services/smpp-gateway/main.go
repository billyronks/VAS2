package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"net/http"

	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/logging"
	"github.com/project-catalyst/services/smpp-gateway/manager"
)

func main() {
	// 1. Load Config
	cfg, err := config.FromEnv("SMPP_")
	if err != nil {
		panic(err)
	}

	logger := logging.NewLogger(cfg.ServiceName)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("starting smpp-gateway", "service", cfg.ServiceName)

	// 2. Initialize Redis
	redisCfg := dragonfly.Config{
		Addrs:      cfg.DBaaSRedisAddrs,
		KeyPrefix:  "vas",
		DefaultTTL: 24 * time.Hour,
	}

	if len(redisCfg.Addrs) == 0 {
		// Fallback for dev if not set
		redisCfg.Addrs = []string{"dragonfly:6379"}
	}

	redisClient, err := dragonfly.NewClient(redisCfg)
	if err != nil {
		logger.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// 3. Initialize Client Pool
	// Target URL for USSD Ingress
	proxyURL := os.Getenv("INTERACTIVE_GATEWAY_URL")
	if proxyURL == "" {
		proxyURL = "http://interactive-gateway:8084"
	}

	pool := manager.NewPool(logger, proxyURL, redisClient)
	
	// 4. Start Sync Loop (Fetch Operators from SDP Core)
	sdpURL := os.Getenv("SDP_CORE_URL")
	if sdpURL == "" {
		sdpURL = "http://sdp-core:8080"
	}

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		// Initial Sync
		if err := pool.Sync(ctx, sdpURL); err != nil {
			logger.Error("initial sync failed", "error", err)
		}

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := pool.Sync(ctx, sdpURL); err != nil {
					logger.Error("sync failed", "error", err)
				}
			}
		}
	}()

	// 5. Start HTTP Server (for health/metrics/webhooks)
	// Placeholder for now
	go func() {
		http.ListenAndServe(":2775", nil) // Port for health checks
	}()

	logger.Info("smpp-gateway running", "sync_url", sdpURL)

	<-ctx.Done()
	logger.Info("shutting down smpp-gateway")
	time.Sleep(1 * time.Second)
}
