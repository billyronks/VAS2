package storage

import (
	"context"
	"errors"
	"sync"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/model"
)

type Stores struct {
	MessageStore *MessageRepository
	PartnerStore *PartnerRepository
	once         sync.Once
}

func NewStores(cfg config.StorageConfig, logger *logging.Logger) (*Stores, error) {
	// In a full implementation we would initialise Postgres, Redis and other backends here.
	// For this blueprint we provide in-memory stores so that the rest of the application
	// can be exercised and tested without external dependencies.
	_ = logger
	msgRepo := NewMessageRepository()
	partnerRepo := NewPartnerRepository()

	return &Stores{
		MessageStore: msgRepo,
		PartnerStore: partnerRepo,
	}, nil
}

func (s *Stores) Close() {
	// Placeholder for closing external resources when they are added.
}

// MessageRepository stores messages in memory.
type MessageRepository struct {
	mu       sync.RWMutex
	messages map[string]model.Message
}

func NewMessageRepository() *MessageRepository {
	return &MessageRepository{messages: make(map[string]model.Message)}
}

func (r *MessageRepository) Store(msg model.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages[msg.ID] = msg
	return nil
}

func (r *MessageRepository) Get(id string) (model.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if msg, ok := r.messages[id]; ok {
		return msg, nil
	}
	return model.Message{}, errors.New("not found")
}

// PartnerRepository maintains multitenant partner data to enforce quotas and authentication.
type PartnerRepository struct {
	mu       sync.RWMutex
	partners map[string]Partner
}

type Partner struct {
	ID        string
	Name      string
	Protocols []string
	TPSLimit  int
	APIKey    string
	CreatedAt time.Time
}

func NewPartnerRepository() *PartnerRepository {
	return &PartnerRepository{partners: make(map[string]Partner)}
}

func (r *PartnerRepository) Upsert(p Partner) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.partners[p.ID] = p
}

func (r *PartnerRepository) Get(id string) (Partner, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.partners[id]
	return p, ok
}

func (r *PartnerRepository) All() []Partner {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Partner, 0, len(r.partners))
	for _, p := range r.partners {
		out = append(out, p)
	}
	return out
}

func (r *PartnerRepository) ValidateAPIKey(apiKey string) (Partner, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.partners {
		if p.APIKey == apiKey {
			return p, true
		}
	}
	return Partner{}, false
}

// ReserveTPS decreases the available TPS for a partner in memory.
func (r *PartnerRepository) ReserveTPS(partnerID string, amount int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	partner, ok := r.partners[partnerID]
	if !ok {
		return false
	}
	if amount > partner.TPSLimit {
		return false
	}
	partner.TPSLimit -= amount
	r.partners[partnerID] = partner
	return true
}

func (r *PartnerRepository) ReleaseTPS(partnerID string, amount int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	partner, ok := r.partners[partnerID]
	if !ok {
		return
	}
	partner.TPSLimit += amount
	r.partners[partnerID] = partner
}

// HealthCheck demonstrates how persistent stores would be health checked.
func (s *Stores) HealthCheck(ctx context.Context) error {
	// With real dependencies we would check their health here.
	return nil
}
