package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ProtocolConfig defines tuning knobs for each supported protocol stack.
type ProtocolConfig struct {
	ListenAddr  string        `json:"listen_addr"`
	WindowSize  int           `json:"window_size"`
	EnquireLink time.Duration `json:"enquire_link"`
	TLS         bool          `json:"tls"`
}

// RedisConfig models the caching layer configuration.
type RedisConfig struct {
	Hosts          []string      `json:"hosts"`
	ClusterMode    bool          `json:"cluster_mode"`
	DialTimeout    time.Duration `json:"dial_timeout"`
	ReadTimeout    time.Duration `json:"read_timeout"`
	WriteTimeout   time.Duration `json:"write_timeout"`
	MaxConnections int           `json:"max_connections"`
}

// DatabaseConfig holds SQL database connectivity parameters.
type DatabaseConfig struct {
	DSN             string        `json:"dsn"`
	MaxIdle         int           `json:"max_idle"`
	MaxOpen         int           `json:"max_open"`
	ConnMaxIdle     time.Duration `json:"conn_max_idle"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`
}

// MultiTenantConfig captures partner provisioning options.
type MultiTenantConfig struct {
	Enabled           bool          `json:"enabled"`
	MaxTenants        int           `json:"max_tenants"`
	DefaultTPSLimit   int           `json:"default_tps_limit"`
	DefaultQueueDepth int           `json:"default_queue_depth"`
	APIKeyTTL         time.Duration `json:"api_key_ttl"`
}

// FirewallConfig toggles the firewall pipeline stages.
type FirewallConfig struct {
	Enabled       bool          `json:"enabled"`
	ContentFilter bool          `json:"content_filter"`
	RateLimit     bool          `json:"rate_limit"`
	GeoIP         bool          `json:"geo_ip"`
	AnomalyDetect bool          `json:"anomaly_detect"`
	CacheTTL      time.Duration `json:"cache_ttl"`
}

// PipelineConfig controls the concurrency pipeline.
type PipelineConfig struct {
	TargetTPS     int           `json:"target_tps"`
	Workers       int           `json:"workers"`
	QueueCapacity int           `json:"queue_capacity"`
	MaxInFlight   int           `json:"max_in_flight"`
	BatchSize     int           `json:"batch_size"`
	FlushInterval time.Duration `json:"flush_interval"`
}

// ObservabilityConfig configures metrics and tracing endpoints.
type ObservabilityConfig struct {
	PrometheusAddr string `json:"prometheus_addr"`
	JaegerAddr     string `json:"jaeger_addr"`
	LogLevel       string `json:"log_level"`
}

// Config describes the entire runtime configuration.
type Config struct {
	HTTP     ProtocolConfig            `json:"http"`
	HTTPS    ProtocolConfig            `json:"https"`
	SMPP     ProtocolConfig            `json:"smpp"`
	SIGTRAN  ProtocolConfig            `json:"sigtran"`
	XMPP     ProtocolConfig            `json:"xmpp"`
	OTT      map[string]ProtocolConfig `json:"ott"`
	Voice    ProtocolConfig            `json:"voice"`
	Database DatabaseConfig            `json:"database"`
	Redis    RedisConfig               `json:"redis"`
	Multi    MultiTenantConfig         `json:"multi_tenant"`
	Firewall FirewallConfig            `json:"firewall"`
	Pipeline PipelineConfig            `json:"pipeline"`
	Observ   ObservabilityConfig       `json:"observability"`
	SCE      ServiceCreationConfig     `json:"sce"`
	SDP      SDPConfig                 `json:"sdp"`
	Flex     FlexConfig                `json:"flex"`
}

// ServiceCreationConfig controls the service creation environment.
type ServiceCreationConfig struct {
	Enabled      bool          `json:"enabled"`
	TemplatePath string        `json:"template_path"`
	SandboxTTL   time.Duration `json:"sandbox_ttl"`
}

// SDPConfig models hooks for the service delivery platform.
type SDPConfig struct {
	Enabled       bool          `json:"enabled"`
	WorkflowQueue int           `json:"workflow_queue"`
	CallbackURL   string        `json:"callback_url"`
	Timeout       time.Duration `json:"timeout"`
}

// FlexConfig captures the "Acrobatic Flexibility" deployment options.
type FlexConfig struct {
	DeploymentModes []string `json:"deployment_modes"`
	PaymentOptions  []string `json:"payment_options"`
	ServiceTiers    []string `json:"service_tiers"`
}

// Load reads configuration from disk.
func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("config: open file: %w", err)
	}
	defer file.Close()

	var cfg Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("config: decode: %w", err)
	}
	return &cfg, nil
}

// MustLoad loads configuration or panics.
func MustLoad(path string) *Config {
	cfg, err := Load(path)
	if err != nil {
		panic(err)
	}
	return cfg
}
