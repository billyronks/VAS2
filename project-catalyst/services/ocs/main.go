package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/database/yugabyte"
	"github.com/project-catalyst/pkg/auth"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

var (
	// Version information injected at build time
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

type OCSService struct {
	httpServer     *http.Server
	grpcServer     *grpc.Server
	ratingEngine   *RatingEngine
	balanceManager *BalanceManager
	sessionManager *SessionManager
	fraudDetector  *FraudDetector
	config         *Config
}

type Config struct {
	ServiceName  string
	HTTPPort     string
	GRPCPort     string
	MetricsPort  string
	DatabaseURL  string
	RedisURL     string
	KafkaBrokers string
	LogLevel     string
	Region       string
	Yugabyte     yugabyte.Config
	Dragonfly    dragonfly.Config
	JWTSecret    string
	JWTIssuer    string
}

func main() {
	log.Printf("Starting OCS Service v%s (commit: %s, built: %s)", Version, Commit, BuildTime)

	// Load configuration
	config := loadConfig()

	// Initialize Yugabyte client
	ybClient, err := yugabyte.NewClient(context.Background(), config.Yugabyte)
	if err != nil {
		log.Fatalf("Failed to initialize Yugabyte client: %v", err)
	}
	defer ybClient.Close()

	// Initialize Dragonfly client
	dfClient, err := dragonfly.NewClient(config.Dragonfly)
	if err != nil {
		log.Fatalf("Failed to initialize Dragonfly client: %v", err)
	}
	defer dfClient.Close()

	// Initialize OCS service
	ocs, err := NewOCSService(config, ybClient, dfClient)
	if err != nil {
		log.Fatalf("Failed to initialize OCS service: %v", err)
	}

	// Start service
	if err := ocs.Start(); err != nil {
		log.Fatalf("Failed to start OCS service: %v", err)
	}

	// Wait for shutdown signal
	ocs.WaitForShutdown()
}

func loadConfig() *Config {
	return &Config{
		ServiceName:  getEnv("OCS_SERVICE_NAME", "ocs-service"),
		HTTPPort:     getEnv("OCS_HTTP_PORT", "8086"),
		GRPCPort:     getEnv("OCS_GRPC_PORT", "9096"),
		MetricsPort:  getEnv("OCS_METRICS_PORT", "9197"),
		DatabaseURL:  getEnv("OCS_DATABASE_URL", "postgresql://catalyst:password@postgres-primary:5432/catalyst"),
		RedisURL:     getEnv("OCS_REDIS_URL", "redis://redis-node-1:6379"),
		KafkaBrokers: getEnv("OCS_KAFKA_BROKERS", "kafka:9092"),
		LogLevel:     getEnv("OCS_LOG_LEVEL", "info"),
		Region:       getEnv("REGION", "us-east-1"),
		Yugabyte: yugabyte.Config{
			Hosts:    []string{getEnv("DBAAS_YUGABYTE_HOST", "yugabyte")},
			Port:     5433,
			Username: getEnv("DBAAS_YUGABYTE_USER", "yugabyte"),
			Password: getEnv("DBAAS_YUGABYTE_PASSWORD", "yugabyte"),
			Database: getEnv("DBAAS_YUGABYTE_DB", "ocs"),
			SSLMode: "disable",
			DefaultIsolation: "READ COMMITTED",
			MinConns: 5,
			MaxConns: 20,
			MaxConnLifetime: 30 * time.Minute,
			MaxConnIdleTime: 5 * time.Minute,
			HealthCheckPeriod: 1 * time.Minute,
		},
		Dragonfly: dragonfly.Config{
			Addrs: []string{getEnv("DBAAS_DRAGONFLY_ADDR", "dragonfly:6379")},
		},
		JWTSecret: getEnv("OCS_JWT_SECRET", ""),
		JWTIssuer: getEnv("OCS_JWT_ISSUER", "sdp-core"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func NewOCSService(config *Config, ybClient *yugabyte.Client, dfClient *dragonfly.Client) (*OCSService, error) {
	// Initialize rating engine
	ratingEngine, err := NewRatingEngine(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create rating engine: %w", err)
	}

	// Initialize balance manager
	balanceManager, err := NewBalanceManager(config, ybClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create balance manager: %w", err)
	}

	// Initialize session manager
	sessionManager, err := NewSessionManager(config, dfClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create session manager: %w", err)
	}

	// Initialize fraud detector
	fraudDetector, err := NewFraudDetector(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create fraud detector: %w", err)
	}

	return &OCSService{
		ratingEngine:   ratingEngine,
		balanceManager: balanceManager,
		sessionManager: sessionManager,
		fraudDetector:  fraudDetector,
		config:         config,
	}, nil
}

func (s *OCSService) Start() error {
	// Start HTTP server
	go s.startHTTPServer()

	// Start gRPC server
	go s.startGRPCServer()

	// Start metrics server
	go s.startMetricsServer()

	log.Printf("OCS Service started successfully")
	log.Printf("HTTP API: http://0.0.0.0:%s", s.config.HTTPPort)
	log.Printf("gRPC API: 0.0.0.0:%s", s.config.GRPCPort)
	log.Printf("Metrics: http://0.0.0.0:%s/metrics", s.config.MetricsPort)

	return nil
}

func (s *OCSService) startHTTPServer() {
	router := gin.Default()

	// Health check
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"version": Version,
			"service": s.config.ServiceName,
		})
	})

	// API routes
	v1 := router.Group("/api/v1/ocs")
	
	// Initialize Auth Validator
	if s.config.JWTSecret != "" {
		authVal := auth.Validator{
			Secret: []byte(s.config.JWTSecret),
			Issuer: s.config.JWTIssuer,
		}
		v1.Use(authMiddleware(authVal))
	} else {
		// Log warning if running insecurely
		fmt.Println("WARNING: OCS running without JWT Secret! Endpoints are unsecured.")
	}

	{
		// Charging endpoints
		v1.POST("/charge", s.handleCharge)
		v1.POST("/reserve", s.handleReserve)
		v1.POST("/release", s.handleRelease)

		// Balance endpoints
		v1.POST("/balance/check", s.handleBalanceCheck)
		v1.POST("/balance/topup", s.handleTopUp)
		v1.POST("/balance/transfer", s.handleBalanceTransfer)
		v1.GET("/balance/:subscriberId", s.handleGetBalance)

		// Usage endpoints
		v1.GET("/usage/:subscriberId", s.handleGetUsage)
		v1.GET("/cdrs/:subscriberId", s.handleGetCDRs)

		// Rating endpoints
		v1.POST("/rating/rule", s.handleCreateRatingRule)
		v1.GET("/rating/rules", s.handleListRatingRules) // New endpoint
		v1.GET("/rating/calculate", s.handleCalculateRate)

		// Session endpoints
		v1.POST("/session/start", s.handleSessionStart)
		v1.POST("/session/update", s.handleSessionUpdate)
		v1.POST("/session/terminate", s.handleSessionTerminate)

		// Fraud detection endpoints
		v1.GET("/fraud/check/:subscriberId", s.handleFraudCheck)

		// Prediction endpoints
		v1.GET("/predict/depletion/:subscriberId", s.handlePredictDepletion)

		// Admin/Dashboard endpoints
		v1.GET("/subscribers", s.handleListSubscribers)
		v1.POST("/admin/charge", s.handleAdminCharge)
	}

	// Apply CORS
	handler := enableCORS(router)

	s.httpServer = &http.Server{
		Addr:         ":" + s.config.HTTPPort,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server failed: %v", err)
	}
}

func (s *OCSService) startGRPCServer() {
	// Create gRPC server
	s.grpcServer = grpc.NewServer()

	// Register health check
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s.grpcServer, healthServer)

	// Register OCS service
	// RegisterOCSServiceServer(s.grpcServer, s)

	// Start listening
	listener, err := getListener(":" + s.config.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to create gRPC listener: %v", err)
	}

	if err := s.grpcServer.Serve(listener); err != nil {
		log.Fatalf("gRPC server failed: %v", err)
	}
}

func (s *OCSService) startMetricsServer() {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	metricsServer := &http.Server{
		Addr:    ":" + s.config.MetricsPort,
		Handler: mux,
	}

	if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Metrics server failed: %v", err)
	}
}

func (s *OCSService) WaitForShutdown() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down OCS service...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if s.httpServer != nil {
		s.httpServer.Shutdown(ctx)
	}

	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
	}

	log.Println("OCS service stopped")
}

// Helper to create network listener
func getListener(addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}

func authMiddleware(v auth.Validator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}

		token := ""
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid bearer token format"})
			return
		}

		claims, err := v.ValidateToken(c.Request.Context(), token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set("claims", claims)
		// Also set tenant_id for easy access if needed
		c.Set("tenant_id", claims.TenantID)
		
		c.Next()
	}
}
