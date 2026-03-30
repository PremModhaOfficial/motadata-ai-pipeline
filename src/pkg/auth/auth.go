// Package auth provides JWT validation and OPA authorization for all services.
// JWT validation supports AWS Cognito JWKS in production and dev-mode bypass.
// OPA client evaluates RBAC/ABAC policies against external OPA server.
// [traces-to: ALL]
package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims holds the parsed JWT claims.
type Claims struct {
	Sub      string   `json:"sub"`
	UserID   string   `json:"user_id"`
	TenantID string   `json:"tenant_id"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
}

// JWTValidator validates JWT tokens against a JWKS endpoint.
type JWTValidator struct {
	jwksURL  string
	issuer   string
	devMode  bool
	mu       sync.RWMutex
	keys     map[string]*rsa.PublicKey
	keysExp  time.Time
	cacheTTL time.Duration
}

// Option is a functional option for NewJWTValidator.
type Option func(*JWTValidator)

// WithJWKSURL sets the JWKS URL for JWT validation.
func WithJWKSURL(url string) Option {
	return func(v *JWTValidator) { v.jwksURL = url }
}

// WithIssuer sets the expected JWT issuer.
func WithIssuer(issuer string) Option {
	return func(v *JWTValidator) { v.issuer = issuer }
}

// WithDevMode enables dev-mode bypass (no real JWT validation).
func WithDevMode(enabled bool) Option {
	return func(v *JWTValidator) { v.devMode = enabled }
}

// NewJWTValidator creates a new JWTValidator.
func NewJWTValidator(_ context.Context, opts ...Option) (*JWTValidator, error) {
	v := &JWTValidator{
		keys:     make(map[string]*rsa.PublicKey),
		cacheTTL: 1 * time.Hour,
	}
	for _, o := range opts {
		o(v)
	}
	if !v.devMode && v.jwksURL == "" {
		return nil, fmt.Errorf("auth: JWKS URL required when dev mode is disabled")
	}
	return v, nil
}

// Validate validates a JWT token string and returns claims.
// In dev mode, returns synthetic claims without verification.
// In production mode, verifies JWT signature against JWKS from Cognito.
func (v *JWTValidator) Validate(ctx context.Context, tokenStr string) (*Claims, error) {
	if v.devMode {
		return v.devModeClaims(tokenStr), nil
	}

	// Parse and VERIFY the token using JWKS key function.
	p := jwt.NewParser(
		jwt.WithIssuer(v.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithValidMethods([]string{"RS256"}),
	)
	token, err := p.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("auth: missing kid in token header")
		}
		return v.getKey(ctx, kid)
	})
	if err != nil {
		return nil, fmt.Errorf("auth: invalid token: %w", err)
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("auth: invalid claims type")
	}

	return mapClaimsToClaims(mapClaims), nil
}

// getKey retrieves the RSA public key for the given kid from the cached JWKS.
func (v *JWTValidator) getKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.RLock()
	if key, ok := v.keys[kid]; ok && time.Now().Before(v.keysExp) {
		v.mu.RUnlock()
		return key, nil
	}
	v.mu.RUnlock()

	// Fetch and cache JWKS
	if err := v.refreshKeys(ctx); err != nil {
		return nil, fmt.Errorf("auth: jwks fetch: %w", err)
	}

	v.mu.RLock()
	defer v.mu.RUnlock()
	key, ok := v.keys[kid]
	if !ok {
		return nil, fmt.Errorf("auth: unknown signing key kid=%s", kid)
	}
	return key, nil
}

// jwksResponse represents the Cognito JWKS endpoint response.
type jwksResponse struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// refreshKeys fetches JWKS from the Cognito endpoint and caches RSA public keys.
func (v *JWTValidator) refreshKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return fmt.Errorf("auth: jwks request: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("auth: jwks fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth: jwks status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1MB max
	if err != nil {
		return fmt.Errorf("auth: jwks read: %w", err)
	}

	// JWKS from Cognito is JSON (external third-party API — JSON permitted per CLAUDE.md)
	var jwks jwksResponse
	if err := json.Unmarshal(body, &jwks); err != nil {
		return fmt.Errorf("auth: jwks decode: %w", err)
	}

	newKeys := make(map[string]*rsa.PublicKey, len(jwks.Keys))
	for _, k := range jwks.Keys {
		if k.Kty != "RSA" || k.Use != "sig" {
			continue
		}
		pub, err := jwkToRSA(k)
		if err != nil {
			continue
		}
		newKeys[k.Kid] = pub
	}

	v.mu.Lock()
	v.keys = newKeys
	v.keysExp = time.Now().Add(v.cacheTTL)
	v.mu.Unlock()
	return nil
}

func jwkToRSA(k jwkKey) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, fmt.Errorf("auth: decode n: %w", err)
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, fmt.Errorf("auth: decode e: %w", err)
	}
	n := new(big.Int).SetBytes(nBytes)
	e := new(big.Int).SetBytes(eBytes)
	return &rsa.PublicKey{N: n, E: int(e.Int64())}, nil
}

func (v *JWTValidator) devModeClaims(tokenStr string) *Claims {
	// In dev mode, try to parse unverified to extract useful info
	parser := jwt.NewParser()
	token, _, err := parser.ParseUnverified(tokenStr, jwt.MapClaims{})
	if err == nil {
		if mc, ok := token.Claims.(jwt.MapClaims); ok {
			c := mapClaimsToClaims(mc)
			if c.TenantID != "" {
				return c
			}
		}
	}
	// Return default dev claims
	return &Claims{
		Sub:      "dev-user-001",
		UserID:   "dev-user-001",
		TenantID: "00000000-0000-0000-0000-000000000099",
		Email:    "dev@motadata.dev",
		Roles:    []string{"admin"},
	}
}

func mapClaimsToClaims(mc jwt.MapClaims) *Claims {
	c := &Claims{}
	if sub, ok := mc["sub"].(string); ok {
		c.Sub = sub
		c.UserID = sub
	}
	if tid, ok := mc["custom:tenant_id"].(string); ok {
		c.TenantID = tid
	} else if tid, ok := mc["tenant_id"].(string); ok {
		c.TenantID = tid
	}
	if email, ok := mc["email"].(string); ok {
		c.Email = email
	}
	if uid, ok := mc["user_id"].(string); ok {
		c.UserID = uid
	}
	if roles, ok := mc["custom:roles"].([]interface{}); ok {
		for _, r := range roles {
			if s, ok := r.(string); ok {
				c.Roles = append(c.Roles, s)
			}
		}
	}
	return c
}
