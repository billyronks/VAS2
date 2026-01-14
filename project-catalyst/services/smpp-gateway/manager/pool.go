package manager

import (
	"context"
	"sync"
	"net/http"
	"encoding/json"

	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/services/smpp-gateway/smpp"
	"log/slog"
)

// Config represents the data we get from sdp-core
type SMPPConfig struct {
	Addr       string `json:"addr"`
	SystemID   string `json:"systemId"`
	Password   string `json:"password"`
	SystemType string `json:"systemType"`
}

type Pool struct {
	logger      *slog.Logger
	clients     map[string]*smpp.Client
	mu          sync.RWMutex
	targetURL   string
	redisClient *dragonfly.Client
}

func NewPool(logger *slog.Logger, targetURL string, redisClient *dragonfly.Client) *Pool {
	return &Pool{
		logger:      logger,
		clients:     make(map[string]*smpp.Client),
		targetURL:   targetURL,
		redisClient: redisClient,
	}
}

func (p *Pool) Sync(ctx context.Context, apiURL string) error {
	p.logger.Info("syncing operators", "url", apiURL)
	
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL+"/api/v1/operators", nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		p.logger.Error("failed to fetch operators", "error", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		p.logger.Error("failed to fetch operators", "status", resp.Status)
		return nil
	}

	var operators []struct {
		ID         string      `json:"id"`
		Status     string      `json:"status"`
		Protocol   string      `json:"protocol"`
		SMPPConfig *SMPPConfig `json:"smppConfig"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&operators); err != nil {
		return err
	}

	p.logger.Info("fetched operators", "count", len(operators))

	for _, op := range operators {
		// Only care about SMPP operators with config
		if op.Protocol == "SMPP" && op.SMPPConfig != nil {
			p.AddOrUpdate(op.ID, *op.SMPPConfig)
		}
	}

	return nil
}

func (p *Pool) AddOrUpdate(id string, cfg SMPPConfig) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Check if exists
	if client, exists := p.clients[id]; exists {
		// If config changed, reconnect (simplified: just log for now)
		if client.Addr != cfg.Addr {
			p.logger.Info("config changed, reconnecting client", "id", id)
			// client.Stop()
			// create new
		}
		return
	}

	// New Client
	client := smpp.NewClient(p.logger, id, cfg.Addr, cfg.SystemID, cfg.Password, p.targetURL, p.redisClient)
	p.clients[id] = client
	go client.Start(context.Background())
	p.logger.Info("started new smpp client", "id", id)
}
