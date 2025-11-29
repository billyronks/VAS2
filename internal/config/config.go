package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// ProtocolConfig groups transport specific options.
type ProtocolConfig struct {
	BindAddress string `json:"bind_address"`
	Port        int    `json:"port"`
	TLSCert     string `json:"tls_cert"`
	TLSKey      string `json:"tls_key"`
	MaxSessions int    `json:"max_sessions"`
}

// TenantConfig defines throughput and feature constraints for a partner account.
type TenantConfig struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	MaxTPS           int      `json:"max_tps"`
	AllowedProtocols []string `json:"allowed_protocols"`
	WebhookURL       string   `json:"webhook_url"`
}

// QueueConfig drives the asynchronous processing pipelines.
type QueueConfig struct {
	Size                  int `json:"size"`
	DispatcherConcurrency int `json:"dispatcher_concurrency"`
	MaxBatchSize          int `json:"max_batch_size"`
}

// FirewallConfig toggles the SMSC firewall runtime features.
type FirewallConfig struct {
	Enabled             bool          `json:"enabled"`
	DefaultAction       string        `json:"default_action"`
	CacheWindow         time.Duration `json:"cache_window"`
	RateLimitWindow     time.Duration `json:"rate_limit_window"`
	RateLimitPerSecond  int           `json:"rate_limit_per_second"`
	AllowInternational  bool          `json:"allow_international"`
	BlockedCountries    []string      `json:"blocked_countries"`
	BlockedMSISDNSuffix []string      `json:"blocked_msisdn_suffix"`
}

// Config encapsulates the runtime configuration for the SMSC core.
type Config struct {
	Name               string                    `json:"name"`
	Environment        string                    `json:"environment"`
	MaxSystemTPS       int                       `json:"max_system_tps"`
	Protocols          map[string]ProtocolConfig `json:"protocols"`
	Queue              QueueConfig               `json:"queue"`
	Tenants            []TenantConfig            `json:"tenants"`
	Firewall           FirewallConfig            `json:"firewall"`
	EnableSDP          bool                      `json:"enable_sdp"`
	EnableSCE          bool                      `json:"enable_sce"`
	EnableUSSDGateway  bool                      `json:"enable_ussd_gateway"`
	MetricsBindAddress string                    `json:"metrics_bind_address"`
	Storage            StorageConfig             `json:"storage"`
}

// StorageConfig groups database and cache connections.
type StorageConfig struct {
	PrimaryDSN      string `json:"primary_dsn"`
	ReplicaDSN      string `json:"replica_dsn"`
	RedisClusterDSN string `json:"redis_cluster_dsn"`
}

// Load reads a JSON configuration file from disk and materialises Config.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("config: open file: %w", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("config: read file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: parse json: %w", err)
	}

	if cfg.MaxSystemTPS <= 0 {
		return nil, errors.New("config: MaxSystemTPS must be greater than zero")
	}

	if cfg.Queue.DispatcherConcurrency <= 0 {
		return nil, errors.New("config: dispatcher concurrency must be positive")
	}

	return &cfg, nil
}
