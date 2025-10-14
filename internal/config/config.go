package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTP     HTTPConfig
	SMPP     SMPPConfig
	SIGTRAN  SIGTRANConfig
	USSD     USSDConfig
	Metrics  MetricsConfig
	Pipeline PipelineConfig
	Storage  StorageConfig
	Firewall FirewallConfig
}

type HTTPConfig struct {
	ListenAddress     string
	ManagementAddress string
	AdminAPIEnabled   bool
}

type SMPPConfig struct {
	ListenAddress       string
	EnquireLinkInterval time.Duration
	MaxSessions         int
}

type SIGTRANConfig struct {
	ListenAddress   string
	RoutingContexts []int
}

type USSDConfig struct {
	ListenAddress  string
	SessionTimeout time.Duration
}

type MetricsConfig struct {
	ListenAddress string
}

type PipelineConfig struct {
	MessageBuffer int
	Workers       int
	MaxTPS        int
}

type StorageConfig struct {
	PostgresDSN string
	RedisAddrs  []string
}

type FirewallConfig struct {
	Enabled             bool
	RuleRefreshInterval time.Duration
}

func Load() *Config {
	cfg := &Config{
		HTTP: HTTPConfig{
			ListenAddress:     getEnv("SMSC_HTTP_ADDR", ":9500"),
			ManagementAddress: getEnv("SMSC_HTTP_MGMT_ADDR", ":9501"),
			AdminAPIEnabled:   getEnvBool("SMSC_HTTP_ADMIN", true),
		},
		SMPP: SMPPConfig{
			ListenAddress:       getEnv("SMSC_SMPP_ADDR", ":2775"),
			EnquireLinkInterval: getEnvDuration("SMSC_SMPP_ENQUIRE_INTERVAL", time.Second*30),
			MaxSessions:         getEnvInt("SMSC_SMPP_MAX_SESSIONS", 1000),
		},
		SIGTRAN: SIGTRANConfig{
			ListenAddress:   getEnv("SMSC_SIGTRAN_ADDR", ":2905"),
			RoutingContexts: getEnvIntSlice("SMSC_SIGTRAN_ROUTING", []int{100}),
		},
		USSD: USSDConfig{
			ListenAddress:  getEnv("SMSC_USSD_ADDR", ":8088"),
			SessionTimeout: getEnvDuration("SMSC_USSD_SESSION_TIMEOUT", time.Minute),
		},
		Metrics: MetricsConfig{
			ListenAddress: getEnv("SMSC_METRICS_ADDR", ":9100"),
		},
		Pipeline: PipelineConfig{
			MessageBuffer: getEnvInt("SMSC_PIPELINE_BUFFER", 500000),
			Workers:       getEnvInt("SMSC_PIPELINE_WORKERS", 4096),
			MaxTPS:        getEnvInt("SMSC_PIPELINE_MAX_TPS", 100000),
		},
		Storage: StorageConfig{
			PostgresDSN: getEnv("SMSC_PG_DSN", "postgres://smsc:smsc@localhost:5432/smsc?sslmode=disable"),
			RedisAddrs:  getEnvSlice("SMSC_REDIS_ADDRS", []string{"localhost:6379"}),
		},
		Firewall: FirewallConfig{
			Enabled:             getEnvBool("SMSC_FIREWALL_ENABLED", true),
			RuleRefreshInterval: getEnvDuration("SMSC_FIREWALL_REFRESH", time.Minute),
		},
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			return b
		}
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		i, err := strconv.Atoi(v)
		if err == nil {
			return i
		}
	}
	return fallback
}

func getEnvSlice(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return fallback
}

func getEnvIntSlice(key string, fallback []int) []int {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, ",")
		ints := make([]int, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				val, err := strconv.Atoi(trimmed)
				if err == nil {
					ints = append(ints, val)
				}
			}
		}
		if len(ints) > 0 {
			return ints
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return fallback
}
