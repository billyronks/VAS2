package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// ServiceConfig captures runtime configuration shared by Catalyst microservices.
type ServiceConfig struct {
	ServiceName      string
	HTTPPort         int
	GRPCPort         int
	KafkaBrokers     []string
	PostgresURL      string
	MetricsPort      int
	ShutdownGrace    time.Duration
	TLSCertPath      string
	TLSKeyPath       string
	JWTIssuer        string
	JWTSecret        string
	AllowedAudiences []string
	DBaaSMongoDBURI  string
	DBaaSRedisAddrs  []string
}

// FromEnv loads configuration values using the provided prefix (e.g., SDP_, UMH_).
func FromEnv(prefix string) (ServiceConfig, error) {
	get := func(key string) string {
		return os.Getenv(prefix + key)
	}

	toInt := func(value, name string, fallback int) (int, error) {
		if value == "" {
			return fallback, nil
		}
		i, err := strconv.Atoi(value)
		if err != nil {
			return 0, fmt.Errorf("invalid %s: %w", name, err)
		}
		return i, nil
	}

	httpPort, err := toInt(get("HTTP_PORT"), "HTTP_PORT", 8080)
	if err != nil {
		return ServiceConfig{}, err
	}

	grpcPort, err := toInt(get("GRPC_PORT"), "GRPC_PORT", 9090)
	if err != nil {
		return ServiceConfig{}, err
	}

	metricsPort, err := toInt(get("METRICS_PORT"), "METRICS_PORT", 9100)
	if err != nil {
		return ServiceConfig{}, err
	}

	grace := 15 * time.Second
	if v := get("SHUTDOWN_GRACE_SECONDS"); v != "" {
		s, err := strconv.Atoi(v)
		if err != nil {
			return ServiceConfig{}, fmt.Errorf("invalid SHUTDOWN_GRACE_SECONDS: %w", err)
		}
		grace = time.Duration(s) * time.Second
	}

	brokers := []string{}
	for _, b := range splitAndTrim(get("KAFKA_BROKERS")) {
		if b != "" {
			brokers = append(brokers, b)
		}
	}

	audiences := splitAndTrim(get("ALLOWED_AUDIENCES"))
	redisAddrs := splitAndTrim(get("DBAAS_REDIS_ADDRS"))

	cfg := ServiceConfig{
		ServiceName:      firstNonEmpty(get("SERVICE_NAME"), prefix+"SERVICE"),
		HTTPPort:         httpPort,
		GRPCPort:         grpcPort,
		KafkaBrokers:     brokers,
		PostgresURL:      get("POSTGRES_URL"),
		MetricsPort:      metricsPort,
		ShutdownGrace:    grace,
		TLSCertPath:      get("TLS_CERT"),
		TLSKeyPath:       get("TLS_KEY"),
		JWTIssuer:        get("JWT_ISSUER"),
		JWTSecret:        get("JWT_SECRET"),
		AllowedAudiences: audiences,
		DBaaSMongoDBURI:  get("DBAAS_MONGODB_URI"),
		DBaaSRedisAddrs:  redisAddrs,
	}

	if cfg.ServiceName == "" {
		return ServiceConfig{}, fmt.Errorf("%sSERVICE_NAME is required", prefix)
	}

	return cfg, nil
}

func splitAndTrim(value string) []string {
	if value == "" {
		return nil
	}
	parts := []string{}
	start := 0
	for i := 0; i <= len(value); i++ {
		if i == len(value) || value[i] == ',' {
			segment := value[start:i]
			parts = append(parts, trim(segment))
			start = i + 1
		}
	}
	return parts
}

func trim(v string) string {
	for len(v) > 0 && (v[0] == ' ' || v[0] == '\t') {
		v = v[1:]
	}
	for len(v) > 0 && (v[len(v)-1] == ' ' || v[len(v)-1] == '\t') {
		v = v[:len(v)-1]
	}
	return v
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
