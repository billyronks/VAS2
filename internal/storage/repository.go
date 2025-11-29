package storage

import (
	"context"

	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/tenant"
)

// Repository defines the persistence contract used by the application layer.
type Repository interface {
	StoreTenant(ctx context.Context, t tenant.Tenant) error
	GetTenant(ctx context.Context, id string) (tenant.Tenant, error)
	ListTenants(ctx context.Context) ([]tenant.Tenant, error)

	StoreService(ctx context.Context, s tenant.Service) error
	ListServices(ctx context.Context, tenantID string) ([]tenant.Service, error)

	StoreMessage(ctx context.Context, msg messaging.Message) error
	UpdateMessageStatus(ctx context.Context, id string, status messaging.Status) error

	StoreDLR(ctx context.Context, dlr messaging.DLR) error
}
