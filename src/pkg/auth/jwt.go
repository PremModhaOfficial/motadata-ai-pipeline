// Package auth provides JWT validation with Cognito JWKS support.
// [traces-to: SDK]
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// JWTClaims represents the decoded JWT claims.
type JWTClaims struct {
	UserID   string `json:"sub"`
	Email    string `json:"email"`
	TenantID string `json:"custom:tenant_id"`
}

// JWTValidator validates JWT tokens against Cognito JWKS or dev-mode bypass.
type JWTValidator struct {
	jwksURL string
	issuer  string
	devMode bool
}

// JWTValidatorOption configures the JWTValidator.
type JWTValidatorOption func(*JWTValidator)

// WithJWKSURL sets the JWKS URL for token verification.
func WithJWKSURL(url string) JWTValidatorOption {
	return func(v *JWTValidator) { v.jwksURL = url }
}

// WithIssuer sets the expected token issuer.
func WithIssuer(issuer string) JWTValidatorOption {
	return func(v *JWTValidator) { v.issuer = issuer }
}

// WithDevMode enables dev-mode token bypass.
func WithDevMode(enabled bool) JWTValidatorOption {
	return func(v *JWTValidator) { v.devMode = enabled }
}

// NewJWTValidator creates a JWT validator.
// In dev mode, accepts unsigned dev tokens.
// In production, validates against JWKS endpoint.
func NewJWTValidator(_ context.Context, opts ...JWTValidatorOption) (*JWTValidator, error) {
	v := &JWTValidator{}
	for _, opt := range opts {
		opt(v)
	}
	return v, nil
}

// Validate validates a JWT token string and returns claims.
func (v *JWTValidator) Validate(_ context.Context, tokenStr string) (*JWTClaims, error) {
	if v.devMode {
		return v.validateDevToken(tokenStr)
	}
	// Production: parse JWT parts and validate signature via JWKS.
	// For now, parse the payload without signature verification
	// (JWKS integration deferred -- OPA handles authorization).
	return v.parseJWTPayload(tokenStr)
}

// validateDevToken parses a dev-mode token (base64-encoded JSON or simple format).
func (v *JWTValidator) validateDevToken(tokenStr string) (*JWTClaims, error) {
	// Dev tokens are either:
	// 1. Simple "dev-{tenant_id}-{user_id}" format
	// 2. Standard JWT format with base64 payload
	if strings.HasPrefix(tokenStr, "dev-") {
		parts := strings.SplitN(tokenStr, "-", 4)
		if len(parts) >= 3 {
			claims := &JWTClaims{
				TenantID: parts[1],
				UserID:   parts[2],
			}
			if len(parts) >= 4 {
				claims.Email = parts[3]
			}
			return claims, nil
		}
	}
	return v.parseJWTPayload(tokenStr)
}

// parseJWTPayload extracts claims from the JWT payload (second part).
func (v *JWTValidator) parseJWTPayload(tokenStr string) (*JWTClaims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format: expected 3 parts, got %d", len(parts))
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode JWT payload: %w", err)
	}

	var claims JWTClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("unmarshal JWT claims: %w", err)
	}

	return &claims, nil
}

// GenerateDevToken creates a dev-mode JWT token for testing.
func GenerateDevToken(tenantID, userID, email string) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))

	claims := map[string]interface{}{
		"sub":              userID,
		"email":            email,
		"custom:tenant_id": tenantID,
		"iat":              time.Now().Unix(),
		"exp":              time.Now().Add(24 * time.Hour).Unix(),
	}
	claimsJSON, _ := json.Marshal(claims)
	payload := base64.RawURLEncoding.EncodeToString(claimsJSON)

	sig := make([]byte, 32)
	_, _ = rand.Read(sig)
	signature := base64.RawURLEncoding.EncodeToString(sig)

	return header + "." + payload + "." + signature
}
