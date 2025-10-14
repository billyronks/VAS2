package sdp

import "vas/smsc/internal/storage"

// Platform exposes hooks that partners can use to build value-added services.
type Platform struct {
	stores *storage.Stores
}

func New(stores *storage.Stores) *Platform {
	return &Platform{stores: stores}
}

func (p *Platform) RegisterService(partnerID string, svc ServiceDescriptor) {
	// Persist service descriptors once a durable backend is wired in.
}

type ServiceDescriptor struct {
	ID          string
	Name        string
	Description string
	Channel     string
}
