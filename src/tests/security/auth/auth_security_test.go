//go:build security

// Package auth_test verifies JWT validation, token manipulation resistance,
// algorithm confusion attacks, and authentication bypass prevention.
// [traces-to: ALL]
// OWASP: A07:Identification and Authentication Failures
package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/motadata/platform/pkg/auth"
)

// --- test key helpers ---

func generateTestRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return key
}

func startJWKSServer(t *testing.T, kid string, pub *rsa.PublicKey) *httptest.Server {
	t.Helper()
	n := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes())

	jwks := map[string]interface{}{
		"keys": []map[string]string{
			{
				"kid": kid,
				"kty": "RSA",
				"alg": "RS256",
				"use": "sig",
				"n":   n,
				"e":   e,
			},
		},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(jwks)
	}))
	t.Cleanup(ts.Close)
	return ts
}

func signToken(t *testing.T, key *rsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = kid
	s, err := token.SignedString(key)
	require.NoError(t, err)
	return s
}

func validClaims(issuer string) jwt.MapClaims {
	return jwt.MapClaims{
		"sub":              "user-001",
		"user_id":          "user-001",
		"custom:tenant_id": "tenant-aaa",
		"email":            "test@example.com",
		"custom:roles":     []interface{}{"admin"},
		"iss":              issuer,
		"exp":              float64(time.Now().Add(time.Hour).Unix()),
		"iat":              float64(time.Now().Unix()),
	}
}

// --- JWT manipulation tests ---

func TestJWT_ExpiredToken_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	kid := "test-kid-1"
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, kid, &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	claims := validClaims(issuer)
	claims["exp"] = float64(time.Now().Add(-1 * time.Hour).Unix()) // expired
	token := signToken(t, key, kid, claims)

	_, err = v.Validate(context.Background(), token)
	require.Error(t, err, "expired token must be rejected")
	assert.Contains(t, err.Error(), "token")
}

func TestJWT_WrongIssuer_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	kid := "test-kid-2"
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, kid, &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	claims := validClaims("https://evil-issuer.com")
	token := signToken(t, key, kid, claims)

	_, err = v.Validate(context.Background(), token)
	require.Error(t, err, "wrong issuer must be rejected")
}

func TestJWT_TamperedSignature_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	kid := "test-kid-3"
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, kid, &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	token := signToken(t, key, kid, validClaims(issuer))

	// Tamper with the signature
	parts := strings.Split(token, ".")
	require.Len(t, parts, 3)
	tampered := parts[0] + "." + parts[1] + ".INVALID_SIGNATURE"

	_, err = v.Validate(context.Background(), tampered)
	require.Error(t, err, "tampered signature must be rejected")
}

func TestJWT_WrongSigningKey_Rejected(t *testing.T) {
	t.Parallel()
	legitimateKey := generateTestRSAKey(t)
	attackerKey := generateTestRSAKey(t)
	kid := "test-kid-4"
	issuer := "https://cognito.example.com"

	// JWKS server has the legitimate key
	jwksServer := startJWKSServer(t, kid, &legitimateKey.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	// Token signed with attacker's key
	token := signToken(t, attackerKey, kid, validClaims(issuer))

	_, err = v.Validate(context.Background(), token)
	require.Error(t, err, "token signed with wrong key must be rejected")
}

func TestJWT_UnknownKID_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, "legitimate-kid", &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	token := signToken(t, key, "unknown-kid", validClaims(issuer))

	_, err = v.Validate(context.Background(), token)
	require.Error(t, err, "unknown kid must be rejected")
}

func TestJWT_MissingKID_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, "test-kid-6", &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	// Create token WITHOUT kid in header
	claims := validClaims(issuer)
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	// deliberately NOT setting token.Header["kid"]
	tokenStr, err := token.SignedString(key)
	require.NoError(t, err)

	_, err = v.Validate(context.Background(), tokenStr)
	require.Error(t, err, "missing kid must be rejected")
	assert.Contains(t, err.Error(), "kid")
}

func TestJWT_EmptyToken_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, "test-kid-7", &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	_, err = v.Validate(context.Background(), "")
	require.Error(t, err, "empty token must be rejected")
}

func TestJWT_GarbageToken_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, "test-kid-8", &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	garbageTokens := []string{
		"not-a-jwt",
		"aaa.bbb.ccc",
		strings.Repeat("A", 10000),
		"eyJ.eyJ.sig",
		"null",
		"\x00\x01\x02",
	}
	for _, tok := range garbageTokens {
		_, err = v.Validate(context.Background(), tok)
		assert.Error(t, err, "garbage token %q must be rejected", tok)
	}
}

func TestJWT_ValidToken_Accepted(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	kid := "test-kid-valid"
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, kid, &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	token := signToken(t, key, kid, validClaims(issuer))

	claims, err := v.Validate(context.Background(), token)
	require.NoError(t, err, "valid token must be accepted")
	assert.Equal(t, "user-001", claims.UserID)
	assert.Equal(t, "tenant-aaa", claims.TenantID)
	assert.Equal(t, "test@example.com", claims.Email)
}

func TestJWT_MissingExpClaim_Rejected(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	kid := "test-kid-noexp"
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, kid, &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	claims := jwt.MapClaims{
		"sub": "user-001",
		"iss": issuer,
		// deliberately no "exp"
	}
	token := signToken(t, key, kid, claims)

	_, err = v.Validate(context.Background(), token)
	require.Error(t, err, "token without exp claim must be rejected")
}

// --- Dev mode tests ---

func TestJWT_DevMode_AcceptsAnyToken(t *testing.T) {
	t.Parallel()
	v, err := auth.NewJWTValidator(context.Background(), auth.WithDevMode(true))
	require.NoError(t, err)

	claims, err := v.Validate(context.Background(), "any-random-string")
	require.NoError(t, err)
	assert.NotEmpty(t, claims.TenantID, "dev mode must return default tenant")
}

func TestJWT_DevMode_ParsesUnverifiedClaims(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	v, err := auth.NewJWTValidator(context.Background(), auth.WithDevMode(true))
	require.NoError(t, err)

	claims := jwt.MapClaims{
		"sub":       "dev-user",
		"tenant_id": "dev-tenant-123",
		"exp":       float64(time.Now().Add(time.Hour).Unix()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "dev-kid"
	tokenStr, signErr := token.SignedString(key)
	require.NoError(t, signErr)

	parsed, err := v.Validate(context.Background(), tokenStr)
	require.NoError(t, err)
	assert.Equal(t, "dev-tenant-123", parsed.TenantID)
}

// --- Constructor validation ---

func TestNewJWTValidator_NoJWKSURL_NonDevMode_Error(t *testing.T) {
	t.Parallel()
	_, err := auth.NewJWTValidator(context.Background())
	require.Error(t, err, "non-dev mode without JWKS URL must fail")
	assert.Contains(t, err.Error(), "JWKS URL required")
}

// --- Validator enforces RS256 only ---

func TestJWT_ValidatorRequiresRS256(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	kid := "test-kid-alg"
	issuer := "https://cognito.example.com"
	jwksServer := startJWKSServer(t, kid, &key.PublicKey)

	v, err := auth.NewJWTValidator(context.Background(),
		auth.WithJWKSURL(jwksServer.URL),
		auth.WithIssuer(issuer),
	)
	require.NoError(t, err)

	// The parser is configured with WithValidMethods(["RS256"]).
	// We verify by sending a legitimately signed RS256 token (should pass).
	token := signToken(t, key, kid, validClaims(issuer))
	_, err = v.Validate(context.Background(), token)
	require.NoError(t, err, "RS256 tokens must be accepted")

	// Manually craft an alg:none token header
	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	claimsJSON, _ := json.Marshal(validClaims(issuer))
	nonePayload := base64.RawURLEncoding.EncodeToString(claimsJSON)
	noneToken := fmt.Sprintf("%s.%s.", noneHeader, nonePayload)

	_, err = v.Validate(context.Background(), noneToken)
	require.Error(t, err, "alg:none token must be rejected")
}
