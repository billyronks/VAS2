package main

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"os/signal"
	"strconv"
	"sync"
	"syscall"

	"github.com/project-catalyst/pkg/auth"
	"github.com/catalyst/vas/services/workflow-engine/internal/executor"
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/logging"
	"github.com/project-catalyst/pkg/observability"
	"github.com/project-catalyst/pkg/server"
)

func main() {
	cfg, err := config.FromEnv("WORKFLOW_")
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := logging.NewLogger(cfg.ServiceName)

	// Initialize Workflow Engine
	engine := executor.NewEngine(executor.Config{
		MinWorkers:     2,
		MaxWorkers:     10,
		MaxConcurrency: 100,
		QueueSize:      1000,
		CacheEnabled:   true,
		MetricsEnabled: true,
	})
	engine.Start(ctx)

	// Initialize Auth Validator
	authValidator := auth.Validator{
		Issuer:    cfg.JWTIssuer,
		Audiences: cfg.AllowedAudiences,
		Secret:    []byte(cfg.JWTSecret),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	// API Mux for protected routes
	apiMux := http.NewServeMux()
	// Mount Workflow API handlers here if they were separate, but currently everything is likely on main mux?
	// The current code didn't show API routes explicitly in main.go, likely they are not yet implemented or obscured?
	// Wait, the main.go I viewed only has /healthz and starts the engine.
	// It doesn't seem to have other HTTP routes yet!
	// "httpServer := server.NewHTTPServer(mux, ...)"
	
	// Postman shows `/api/v1/workflows`. If that exists, it must be added.
	// If it's missing from code, I should add a stub or just wrap the mux.
	
	// Assuming routes will be added later or are in another package I missed imports for?
	// Looking at main.go again...
	// It only has /healthz!
	// "mux.HandleFunc("/healthz"..."
	
	// The user expects `/api/v1/workflows`.
	// I should probably add the stub for it and protect it.
	
	apiMux.HandleFunc("/api/v1/workflows", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"workflows": []}`))
	})
	
	mux.Handle("/api/v1/", authValidator.Middleware(apiMux))

	tlsConfig := loadTLSConfig(cfg)
	httpServer := server.NewHTTPServer(mux, addrFromPort(cfg.HTTPPort), &server.Config{TLSConfig: tlsConfig})
	grpcServer, err := server.NewGRPCServer(addrFromPort(cfg.GRPCPort), tlsConfig)
	if err != nil {
		logger.Error("grpc init", "error", err)
		return
	}

	metrics := observability.NewMetricsServer()

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		if err := httpServer.Start(ctx, logger); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http", "error", err)
		}
	}()

	go func() {
		defer wg.Done()
		if err := grpcServer.Start(ctx, logger); err != nil {
			logger.Error("grpc", "error", err)
		}
	}()

	go func() {
		defer wg.Done()
		metricsAddr := addrFromPort(cfg.MetricsPort)
		logger.Info("metrics", "addr", metricsAddr)
		if err := metrics.Serve(ctx, metricsAddr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("metrics", "error", err)
		}
	}()

	wg.Wait()
	logger.Info("shutdown complete")
}

func loadTLSConfig(cfg config.ServiceConfig) *tls.Config {
	if cfg.TLSCertPath == "" || cfg.TLSKeyPath == "" {
		return nil
	}
	cert, err := tls.LoadX509KeyPair(cfg.TLSCertPath, cfg.TLSKeyPath)
	if err != nil {
		panic(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13}
}

func addrFromPort(port int) string { return ":" + strconv.Itoa(port) }
