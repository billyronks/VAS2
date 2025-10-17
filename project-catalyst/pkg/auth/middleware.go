package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents the JWT claims expected by Catalyst services.
type Claims struct {
	TenantID string   `json:"tenant_id"`
	Scopes   []string `json:"scopes"`
	jwt.RegisteredClaims
}

// Validator validates bearer tokens using a shared secret or JWKS fetcher.
type Validator struct {
	Issuer    string
	Audiences []string
	Secret    []byte
}

// ValidateToken parses and validates a JWT token string.
func (v Validator) ValidateToken(ctx context.Context, token string) (*Claims, error) {
	if v.Secret == nil {
		return nil, errors.New("validator secret not configured")
	}
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return v.Secret, nil
	}, jwt.WithAudience(v.Audiences...), jwt.WithIssuer(v.Issuer))
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

// Middleware returns an http.Handler enforcing bearer token authentication.
func (v Validator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := r.Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			http.Error(w, "missing bearer token", http.StatusUnauthorized)
			return
		}
		token := strings.TrimSpace(authz[len("bearer "):])
		claims, err := v.ValidateToken(r.Context(), token)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), ContextKeyClaims, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Context key for JWT claims.
const ContextKeyClaims contextKey = "claims"

type contextKey string

// ExtractClaims returns Claims from context if present.
func ExtractClaims(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(ContextKeyClaims).(*Claims)
	return claims, ok
}
