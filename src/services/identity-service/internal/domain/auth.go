// Package domain provides authentication domain logic for the identity service.
// [traces-to: US-FND-01.1.01, US-FND-01.1.02, US-FND-01.1.03, US-FND-01.1.04, US-FND-01.1.05, US-FND-01.1.06, US-FND-01.1.07]
package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters per design spec.
const (
	Argon2Time    = 1
	Argon2Memory  = 64 * 1024 // 64 MB
	Argon2Threads = 4
	Argon2KeyLen  = 32
	Argon2SaltLen = 16

	// SessionDefaultTTL is the default session TTL (8 hours).
	SessionDefaultTTL = 8 * time.Hour
	// SessionRememberMeTTL is the extended session TTL (30 days).
	SessionRememberMeTTL = 30 * 24 * time.Hour

	// PasswordResetTokenTTL is the TTL for password reset tokens.
	PasswordResetTokenTTL = 1 * time.Hour

	// SessionTokenLen is the number of random bytes for session tokens.
	SessionTokenLen = 32
)

// emailRegex is a basic email format validation pattern.
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// LoginRequest represents a sign-in request.
// [traces-to: US-FND-01.1.01]
type LoginRequest struct {
	Email      string `msgpack:"email"`
	Password   string `msgpack:"password"`
	RememberMe bool   `msgpack:"remember_me"`
}

// LoginResult is returned on successful authentication.
// [traces-to: US-FND-01.1.01]
type LoginResult struct {
	SessionToken string `msgpack:"session_token"`
	UserID       string `msgpack:"user_id"`
	Email        string `msgpack:"email"`
	FirstName    string `msgpack:"first_name"`
	LastName     string `msgpack:"last_name"`
	ExpiresAt    string `msgpack:"expires_at"`
}

// SessionClaims represents validated session data.
// [traces-to: US-FND-01.1.04]
type SessionClaims struct {
	UserID    string `msgpack:"user_id"`
	TenantID  string `msgpack:"tenant_id"`
	Email     string `msgpack:"email"`
	SessionID string `msgpack:"session_id"`
	ExpiresAt string `msgpack:"expires_at"`
}

// UserProfile represents the current user's profile data.
// [traces-to: US-FND-01.1.07]
type UserProfile struct {
	ID            string `msgpack:"id"`
	Email         string `msgpack:"email"`
	FirstName     string `msgpack:"first_name"`
	LastName      string `msgpack:"last_name"`
	DisplayName   string `msgpack:"display_name"`
	Phone         string `msgpack:"phone"`
	Status        string `msgpack:"status"`
	Timezone      string `msgpack:"timezone"`
	Locale        string `msgpack:"locale"`
	ProfilePicURL string `msgpack:"profile_pic_url"`
	LastLoginAt   string `msgpack:"last_login_at"`
	CreatedAt     string `msgpack:"created_at"`
}

// ValidateLoginRequest validates login request fields.
// [traces-to: US-FND-01.1.01]
func ValidateLoginRequest(req *LoginRequest) error {
	if req == nil {
		return ErrInvalidCredentials
	}
	email := NormalizeEmail(req.Email)
	if email == "" {
		return ErrInvalidCredentials.WithMessage("email is required")
	}
	if !emailRegex.MatchString(email) {
		return ErrInvalidCredentials.WithMessage("invalid email format")
	}
	if req.Password == "" {
		return ErrInvalidCredentials.WithMessage("password is required")
	}
	return nil
}

// NormalizeEmail trims whitespace and lowercases an email address.
// [traces-to: US-FND-01.1.01]
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// IsActive returns true if the user status is "active".
// [traces-to: US-FND-01.1.03]
func (u *User) IsActive() bool {
	return strings.EqualFold(u.Status, "active")
}

// IsExpired returns true if the session has passed its expiry time.
// [traces-to: US-FND-01.1.05]
func (s *Session) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

// IsExpiredAt checks if the session is expired at the given time.
// [traces-to: US-FND-01.1.05]
func (s *Session) IsExpiredAt(now time.Time) bool {
	return now.After(s.ExpiresAt)
}

// ExtendExpiry extends the session expiry by the given duration from now.
// [traces-to: US-FND-01.1.05]
func (s *Session) ExtendExpiry(d time.Duration) {
	s.ExpiresAt = time.Now().UTC().Add(d)
}

// IsValid returns true if a password reset token is not expired and not used.
// [traces-to: US-FND-01.1.04]
func (t *PasswordResetToken) IsValid() bool {
	return t.UsedAt.IsZero() && time.Now().UTC().Before(t.ExpiresAt)
}

// HashPassword hashes a password using argon2id with recommended parameters.
// Returns "$argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>" format.
// [traces-to: US-FND-01.1.01]
func HashPassword(password string) (string, error) {
	salt := make([]byte, Argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("hash password: generate salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, Argon2Time, Argon2Memory, Argon2Threads, Argon2KeyLen)
	saltHex := hex.EncodeToString(salt)
	hashHex := hex.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		Argon2Memory, Argon2Time, Argon2Threads, saltHex, hashHex), nil
}

// VerifyPassword checks a password against an argon2id hash.
// [traces-to: US-FND-01.1.01]
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	// Expected: ["", "argon2id", "v=19", "m=65536,t=1,p=4", "<salt>", "<hash>"]
	if len(parts) != 6 {
		return false
	}
	if parts[1] != "argon2id" {
		return false
	}

	var memory uint32
	var time uint32
	var threads uint8
	n, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err != nil || n != 3 {
		return false
	}

	salt, err := hex.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expectedHash, err := hex.DecodeString(parts[5])
	if err != nil {
		return false
	}

	hash := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(hash, expectedHash) == 1
}

// GenerateSessionToken generates a cryptographically random session token (hex-encoded).
// [traces-to: US-FND-01.1.01]
func GenerateSessionToken() (string, error) {
	b := make([]byte, SessionTokenLen)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// HashToken creates a SHA-256 hash of a token for storage.
// [traces-to: US-FND-01.1.01]
func HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// SessionTTL returns the appropriate session TTL based on remember-me flag.
// [traces-to: US-FND-01.1.03]
func SessionTTL(rememberMe bool) time.Duration {
	if rememberMe {
		return SessionRememberMeTTL
	}
	return SessionDefaultTTL
}
