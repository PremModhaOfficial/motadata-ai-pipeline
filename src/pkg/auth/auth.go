// Package auth provides JWT validation using AWS Cognito JWKS.
// STUB — sdk-implementor will provide the full implementation.
// [traces-to: all-services]
package auth

import "context"

// Claims holds the validated JWT claim fields.
type Claims struct {
	UserID   string
	Email    string
	TenantID string
	Roles    []string
}

// Option configures the JWTValidator.
type Option func(*JWTValidator)

// JWTValidator validates JWTs against a JWKS endpoint.
type JWTValidator struct {
	jwksURL string
	issuer  string
	devMode bool
}

// WithJWKSURL sets the JWKS URL for token validation.
func WithJWKSURL(url string) Option {
	return func(v *JWTValidator) { v.jwksURL = url }
}

// WithIssuer sets the expected token issuer.
func WithIssuer(issuer string) Option {
	return func(v *JWTValidator) { v.issuer = issuer }
}

// WithDevMode enables dev-mode bypass (accepts unsigned dev tokens).
func WithDevMode(enabled bool) Option {
	return func(v *JWTValidator) { v.devMode = enabled }
}

// NewJWTValidator constructs a configured JWTValidator.
func NewJWTValidator(_ context.Context, opts ...Option) (*JWTValidator, error) {
	v := &JWTValidator{}
	for _, o := range opts {
		o(v)
	}
	return v, nil
}

// Validate validates a JWT token string and returns claims.
func (v *JWTValidator) Validate(_ context.Context, _ string) (*Claims, error) {
	// STUB: full implementation provided by sdk-implementor
	return &Claims{
		UserID:   "00000000-0000-0000-0000-000000000001",
		Email:    "dev@motadata.com",
		TenantID: "00000000-0000-0000-0000-000000000099",
	}, nil
}
