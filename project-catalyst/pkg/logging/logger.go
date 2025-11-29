package logging

import (
	"context"
	"log/slog"
	"os"
)

// NewLogger returns a slog.Logger configured for JSON output and request-scoped attributes.
func NewLogger(service string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: true})
	return slog.New(handler).With("service", service)
}

// WithContext attaches request-scoped attributes derived from context values.
func WithContext(ctx context.Context, logger *slog.Logger) *slog.Logger {
	if logger == nil {
		return slog.Default()
	}
	var args []any
	if rid, ok := ctx.Value(ContextKeyRequestID).(string); ok && rid != "" {
		args = append(args, "request_id", rid)
	}
	if tenant, ok := ctx.Value(ContextKeyTenant).(string); ok && tenant != "" {
		args = append(args, "tenant", tenant)
	}
	return logger.With(args...)
}

// Context keys shared across services.
const (
	ContextKeyRequestID = contextKey("request_id")
	ContextKeyTenant    = contextKey("tenant")
)

type contextKey string
