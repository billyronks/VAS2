package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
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
	var opts []jwt.ParserOption
	if len(v.Audiences) > 0 {
		opts = append(opts, jwt.WithAudience(v.Audiences...))
	}
	if v.Issuer != "" {
		opts = append(opts, jwt.WithIssuer(v.Issuer))
	}
	// Note: We intentionally omit jwt.WithIssuer if v.Issuer is empty, 
    // which allows tokens without an 'iss' claim (or mismatched 'iss') to pass 
    // as long as signature and expiry are valid.

	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return v.Secret, nil
	}, opts...)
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
// Supports both HTTP-only cookies (new secure method) and Authorization headers (backward compatibility).
func (v Validator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var token string
		source := "none"
		
		// 1. Try to get token from HTTP-only cookie (preferred secure method)
		if cookie, err := r.Cookie("auth_token"); err == nil {
			token = cookie.Value
			source = "cookie"
		}
		
		// 2. Fallback to Authorization header (backward compatibility)
		if token == "" {
			authz := r.Header.Get("Authorization")
			if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
				token = strings.TrimSpace(authz[len("bearer "):])
				source = "header"
			}
		}

		fmt.Fprintf(os.Stderr, "DEBUG: Auth Middleware - Source: %s, Path: %s\n", source, r.URL.Path)
		
		// No token found in either cookie or header
		if token == "" {
			fmt.Fprintf(os.Stderr, "DEBUG: Auth Failed - Missing Token\n")
			http.Error(w, "missing authentication", http.StatusUnauthorized)
			return
		}
		
		claims, err := v.ValidateToken(r.Context(), token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "DEBUG: Auth Failed - Validate Error: %v\n", err)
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
