// Package application provides authentication service for the identity service.
// [traces-to: US-FND-01.1.01, US-FND-01.1.02, US-FND-01.1.03, US-FND-01.1.04, US-FND-01.1.05, US-FND-01.1.06, US-FND-01.1.07]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// AuthService handles authentication and session management.
// [traces-to: US-FND-01.1.01]
type AuthService struct {
	userRepo    ports.UserRepository
	sessionRepo ports.SessionRepository
	resetRepo   ports.PasswordResetRepository
	pub         ports.EventPublisher
}

// NewAuthService creates a new AuthService.
func NewAuthService(
	userRepo ports.UserRepository,
	sessionRepo ports.SessionRepository,
	resetRepo ports.PasswordResetRepository,
	pub ports.EventPublisher,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		resetRepo:   resetRepo,
		pub:         pub,
	}
}

// Login authenticates a user and creates a session.
// [traces-to: US-FND-01.1.01, US-FND-01.1.03]
func (s *AuthService) Login(ctx context.Context, tenantID string, req *domain.LoginRequest) (*domain.LoginResult, error) {
	// Validate request
	if err := domain.ValidateLoginRequest(req); err != nil {
		return nil, err
	}

	email := domain.NormalizeEmail(req.Email)

	// Look up user by email
	userBytes, err := s.userRepo.GetByEmail(ctx, tenantID, email)
	if err != nil {
		// Return generic error to prevent user enumeration
		return nil, domain.ErrInvalidCredentials
	}

	user, err := decodeUser(userBytes)
	if err != nil {
		return nil, fmt.Errorf("login decode user: %w", err)
	}

	// Check if user is active
	// [traces-to: US-FND-01.1.03]
	if !user.IsActive() {
		return nil, domain.ErrUserDeactivated
	}

	// Verify password
	if !domain.VerifyPassword(req.Password, user.PasswordHash) {
		return nil, domain.ErrInvalidCredentials
	}

	// Generate session token
	token, err := domain.GenerateSessionToken()
	if err != nil {
		return nil, fmt.Errorf("login generate token: %w", err)
	}

	// Determine session TTL based on remember-me
	// [traces-to: US-FND-01.1.03]
	ttl := domain.SessionTTL(req.RememberMe)
	expiresAt := time.Now().UTC().Add(ttl)

	sessionID := uuid.New().String()
	tokenHash := domain.HashToken(token)

	// Create session in DB
	sessionData := map[string]interface{}{
		"id":        sessionID,
		"user_id":   user.ID,
		"token":     tokenHash,
		"expires_at": expiresAt.Format(time.RFC3339),
		"created_at": time.Now().UTC().Format(time.RFC3339),
		"is_revoked": false,
	}
	if _, err := s.sessionRepo.Create(ctx, tenantID, sessionData); err != nil {
		return nil, fmt.Errorf("login create session: %w", err)
	}

	// Publish sign-in event
	// [traces-to: US-FND-01.1.01]
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "auth", "signed_in")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "user.signed_in",
		TenantID:  tenantID,
		ActorID:   user.ID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: &domain.UserSignedInEvent{
			UserID:    user.ID,
			TenantID:  tenantID,
			Email:     user.Email,
			SessionID: sessionID,
		},
	})

	return &domain.LoginResult{
		SessionToken: token,
		UserID:       user.ID,
		Email:        user.Email,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		ExpiresAt:    expiresAt.Format(time.RFC3339),
	}, nil
}

// ValidateSession checks if a session token is valid and returns session claims.
// [traces-to: US-FND-01.1.04]
func (s *AuthService) ValidateSession(ctx context.Context, tenantID, token string) (*domain.SessionClaims, error) {
	if token == "" {
		return nil, errors.ErrUnauthorized.WithMessage("session token is required")
	}

	tokenHash := domain.HashToken(token)

	sessionBytes, err := s.sessionRepo.GetByToken(ctx, tenantID, tokenHash)
	if err != nil {
		return nil, errors.ErrUnauthorized.WithMessage("invalid session")
	}

	session, err := decodeSession(sessionBytes)
	if err != nil {
		return nil, fmt.Errorf("validate session decode: %w", err)
	}

	if session.IsRevoked {
		return nil, domain.ErrSessionExpired
	}

	if session.IsExpired() {
		return nil, domain.ErrSessionExpired
	}

	// Look up user for email claim
	userBytes, err := s.userRepo.GetByID(ctx, tenantID, session.UserID)
	if err != nil {
		return nil, errors.ErrUnauthorized.WithMessage("user not found")
	}

	user, err := decodeUser(userBytes)
	if err != nil {
		return nil, fmt.Errorf("validate session decode user: %w", err)
	}

	return &domain.SessionClaims{
		UserID:    session.UserID,
		TenantID:  tenantID,
		Email:     user.Email,
		SessionID: session.ID,
		ExpiresAt: session.ExpiresAt.Format(time.RFC3339),
	}, nil
}

// Logout invalidates a session.
// [traces-to: US-FND-01.1.06]
func (s *AuthService) Logout(ctx context.Context, tenantID, sessionID string) error {
	if sessionID == "" {
		return errors.ErrValidation.WithMessage("session_id is required")
	}

	_, err := s.sessionRepo.Revoke(ctx, tenantID, sessionID)
	if err != nil {
		// Idempotent: if session not found or already revoked, return success
		return nil
	}

	// Publish sign-out event
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "auth", "signed_out")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "user.signed_out",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: &domain.UserSignedOutEvent{
			TenantID:  tenantID,
			SessionID: sessionID,
		},
	})

	return nil
}

// ForceLogout invalidates all sessions for a target user.
// [traces-to: US-FND-01.1.07]
func (s *AuthService) ForceLogout(ctx context.Context, tenantID, actorID, targetUserID string) (int, error) {
	if targetUserID == "" {
		return 0, errors.ErrValidation.WithMessage("target_user_id is required")
	}

	result, err := s.sessionRepo.RevokeAllForUser(ctx, tenantID, targetUserID)
	if err != nil {
		return 0, fmt.Errorf("force logout: %w", err)
	}

	// Decode the result to get count of revoked sessions
	revokedCount := 0
	if result != nil {
		var res struct {
			Count int `msgpack:"count"`
		}
		if decErr := msgpack.Unmarshal(result, &res); decErr == nil {
			revokedCount = res.Count
		}
	}

	// Publish force-logout event
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "auth", "force_logout")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "user.force_logout",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: &domain.UserForceLogoutEvent{
			TargetUserID:    targetUserID,
			TenantID:        tenantID,
			InitiatedBy:     actorID,
			SessionsRevoked: revokedCount,
		},
	})

	return revokedCount, nil
}

// ViewProfile returns the profile of the given user.
// [traces-to: US-FND-01.1.07]
func (s *AuthService) ViewProfile(ctx context.Context, tenantID, userID string) (*domain.UserProfile, error) {
	if userID == "" {
		return nil, errors.ErrValidation.WithMessage("user_id is required")
	}

	userBytes, err := s.userRepo.GetByID(ctx, tenantID, userID)
	if err != nil {
		return nil, domain.ErrUserNotFound
	}

	user, err := decodeUser(userBytes)
	if err != nil {
		return nil, fmt.Errorf("view profile decode: %w", err)
	}

	return &domain.UserProfile{
		ID:            user.ID,
		Email:         user.Email,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		DisplayName:   user.DisplayName,
		Phone:         user.Phone,
		Status:        user.Status,
		Timezone:      user.Timezone,
		Locale:        user.Locale,
		ProfilePicURL: user.ProfilePicURL,
		LastLoginAt:   user.LastLoginAt.Format(time.RFC3339),
		CreatedAt:     user.CreatedAt.Format(time.RFC3339),
	}, nil
}

// RequestPasswordReset initiates a password reset flow.
// Generates a reset token, stores it, and publishes CSC-001 event.
// [traces-to: US-FND-01.2.01, US-FND-01.2.03, US-FND-01.2.04]
func (s *AuthService) RequestPasswordReset(ctx context.Context, tenantID, email string) error {
	if email == "" {
		return errors.ErrValidation.WithMessage("email is required")
	}

	normalizedEmail := domain.NormalizeEmail(email)

	// Look up user by email — do not reveal if user does not exist
	userBytes, err := s.userRepo.GetByEmail(ctx, tenantID, normalizedEmail)
	if err != nil {
		// Silently succeed to prevent user enumeration
		return nil
	}

	user, err := decodeUser(userBytes)
	if err != nil {
		return nil // Silent for security
	}

	if !user.IsActive() {
		return nil // Do not reset deactivated accounts
	}

	// Generate token
	rawToken, err := domain.GenerateResetToken()
	if err != nil {
		return fmt.Errorf("request password reset: %w", err)
	}

	tokenHash := domain.HashToken(rawToken)
	expiresAt := time.Now().UTC().Add(domain.PasswordResetTTL24h)
	tokenID := uuid.New().String()

	tokenData := domain.ResetTokenToMap(tokenID, tenantID, user.ID, tokenHash, expiresAt)
	if _, err := s.resetRepo.Create(ctx, tenantID, tokenData); err != nil {
		return fmt.Errorf("request password reset store: %w", err)
	}

	// Publish CSC-001: password_reset_requested event via JetStream
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "password_reset_requested")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.user.password_reset_requested",
		TenantID:  tenantID,
		ActorID:   user.ID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: &domain.PasswordResetRequestedEventV2{
			UserID:     user.ID,
			TenantID:   tenantID,
			Email:      user.Email,
			ResetToken: rawToken,
			ExpiresAt:  expiresAt.Format(time.RFC3339),
		},
	})

	return nil
}

// ConfirmPasswordReset completes a password reset by validating the token and updating the password.
// [traces-to: US-FND-01.2.02, US-FND-01.2.03]
func (s *AuthService) ConfirmPasswordReset(ctx context.Context, tenantID string, data map[string]interface{}) error {
	token, _ := data["token"].(string)
	newPassword, _ := data["new_password"].(string)

	if token == "" {
		return errors.ErrValidation.WithMessage("token is required")
	}
	if newPassword == "" {
		return errors.ErrValidation.WithMessage("new_password is required")
	}

	// Validate password strength
	if err := domain.ValidatePasswordStrength(newPassword); err != nil {
		return err
	}

	tokenHash := domain.HashToken(token)

	// Look up token
	tokenBytes, err := s.resetRepo.GetByToken(ctx, tenantID, tokenHash)
	if err != nil {
		return domain.ErrResetTokenInvalid
	}

	var storedToken domain.PasswordResetToken
	if err := msgpack.Unmarshal(tokenBytes, &storedToken); err != nil {
		return domain.ErrResetTokenInvalid
	}

	// Validate token (not expired, not used)
	if err := domain.ValidateResetToken(storedToken.ExpiresAt, storedToken.UsedAt); err != nil {
		return err
	}

	// Hash new password
	passwordHash, err := domain.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("confirm reset hash: %w", err)
	}

	// Update user password
	updateData := map[string]interface{}{
		"password_hash": passwordHash,
		"must_reset_pwd": false,
	}

	// Fetch current user for version
	userBytes, err := s.userRepo.GetByID(ctx, tenantID, storedToken.UserID)
	if err != nil {
		return domain.ErrUserNotFound
	}
	version := extractVersionFromColumnar(userBytes)

	if _, err := s.userRepo.Update(ctx, tenantID, storedToken.UserID, updateData, version); err != nil {
		return fmt.Errorf("confirm reset update user: %w", err)
	}

	// Mark token as used
	if _, err := s.resetRepo.MarkUsed(ctx, tenantID, storedToken.ID); err != nil {
		// Non-fatal: password was updated, token marking is secondary
		_ = err
	}

	// Publish password reset completed event
	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "user", "password_reset_completed")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.user.password_reset_completed",
		TenantID:  tenantID,
		ActorID:   storedToken.UserID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: &domain.PasswordResetCompletedEvent{
			UserID:   storedToken.UserID,
			TenantID: tenantID,
		},
	})

	return nil
}

// decodeUser unmarshals DAL columnar result bytes into a User.
func decodeUser(data []byte) (*domain.User, error) {
	if len(data) == 0 {
		return nil, domain.ErrUserNotFound
	}
	var user domain.User
	if err := msgpack.Unmarshal(data, &user); err != nil {
		return nil, fmt.Errorf("decode user: %w", err)
	}
	return &user, nil
}

// decodeSession unmarshals DAL result bytes into a Session.
func decodeSession(data []byte) (*domain.Session, error) {
	if len(data) == 0 {
		return nil, domain.ErrSessionNotFound
	}
	var session domain.Session
	if err := msgpack.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("decode session: %w", err)
	}
	return &session, nil
}
