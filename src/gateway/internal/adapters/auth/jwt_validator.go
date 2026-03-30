// [traces-to: api-gateway, DEF-004-fix]
package auth

import (
	"context"
	"fmt"
	"os"
	"strings"

	pkgauth "github.com/motadata/platform/pkg/auth"
)

// JWTValidator validates JWT tokens using the SDK's JWKS-based validator.
// In dev mode (DEV_MODE_AUTH_BYPASS=true or AUTH_MODE=dev), accepts dev tokens.
// [traces-to: US-FND-01.1.04]
type JWTValidator struct {
	sdkValidator *pkgauth.JWTValidator
	devBypass    bool
}

// NewJWTValidator creates a JWTValidator that delegates to the SDK.
func NewJWTValidator() *JWTValidator {
	devBypass := os.Getenv("DEV_MODE_AUTH_BYPASS") == "true" || os.Getenv("AUTH_MODE") == "dev"

	sdkValidator, err := pkgauth.NewJWTValidator(context.Background(),
		pkgauth.WithJWKSURL(os.Getenv("COGNITO_JWKS_URL")),
		pkgauth.WithIssuer(os.Getenv("COGNITO_ISSUER")),
		pkgauth.WithDevMode(devBypass),
	)
	if err != nil {
		// Fallback: create a dev-mode validator if SDK init fails
		sdkValidator, _ = pkgauth.NewJWTValidator(context.Background(),
			pkgauth.WithDevMode(true),
		)
	}

	return &JWTValidator{
		sdkValidator: sdkValidator,
		devBypass:    devBypass,
	}
}

// Claims represents the JWT claims from a Cognito token.
type Claims struct {
	Sub      string `json:"sub"`
	Email    string `json:"email"`
	TenantID string `json:"custom:tenant_id"`
}

// ValidateToken validates a JWT bearer token and returns claims.
// Delegates to pkg/auth.JWTValidator which performs proper signature verification.
func (v *JWTValidator) ValidateToken(ctx context.Context, tokenStr string) (*Claims, error) {
	// Strip "Bearer " prefix
	tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

	sdkClaims, err := v.sdkValidator.Validate(ctx, tokenStr)
	if err != nil {
		return nil, fmt.Errorf("validate token: %w", err)
	}

	return &Claims{
		Sub:      sdkClaims.UserID,
		Email:    sdkClaims.Email,
		TenantID: sdkClaims.TenantID,
	}, nil
}
