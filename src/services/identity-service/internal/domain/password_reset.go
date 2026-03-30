// Package domain provides password reset domain logic for the identity service.
// [traces-to: US-FND-01.2.01, US-FND-01.2.02, US-FND-01.2.03, US-FND-01.2.04]
package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// PasswordResetTokenLen is the length in bytes for password reset tokens.
const PasswordResetTokenLen = 32

// PasswordResetTTL24h is the 24-hour TTL for password reset tokens.
// [traces-to: US-FND-01.2.03]
const PasswordResetTTL24h = 24 * time.Hour

// GenerateResetToken generates a cryptographically random reset token (hex-encoded).
// [traces-to: US-FND-01.2.01]
func GenerateResetToken() (string, error) {
	b := make([]byte, PasswordResetTokenLen)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate reset token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// IsResetTokenExpired checks if a token has expired based on creation time and TTL.
// [traces-to: US-FND-01.2.03]
func IsResetTokenExpired(expiresAt time.Time) bool {
	return time.Now().UTC().After(expiresAt)
}

// IsResetTokenUsed checks if a token has already been used (one-time use).
// [traces-to: US-FND-01.2.02]
func IsResetTokenUsed(usedAt time.Time) bool {
	return !usedAt.IsZero()
}

// ValidateResetToken checks if a password reset token is valid (not expired, not used).
// [traces-to: US-FND-01.2.02, US-FND-01.2.03]
func ValidateResetToken(expiresAt, usedAt time.Time) error {
	if IsResetTokenUsed(usedAt) {
		return ErrResetTokenInvalid
	}
	if IsResetTokenExpired(expiresAt) {
		return ErrResetTokenInvalid
	}
	return nil
}

// ResetTokenToMap converts reset token fields to a map for DAL insert.
// [traces-to: US-FND-01.2.01]
func ResetTokenToMap(id, tenantID, userID, tokenHash string, expiresAt time.Time) map[string]interface{} {
	return map[string]interface{}{
		"id":         id,
		"tenant_id":  tenantID,
		"user_id":    userID,
		"token":      tokenHash,
		"expires_at": expiresAt.Format(time.RFC3339),
		"created_at": time.Now().UTC().Format(time.RFC3339),
	}
}
