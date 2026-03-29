// Package application provides account settings management for the identity service.
// [traces-to: US-FND-07.1.01, US-FND-07.1.02, US-FND-07.1.03, US-FND-07.1.04]
// [traces-to: US-FND-07.2.01, US-FND-07.2.02, US-FND-07.2.03, US-FND-07.2.04]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/identity-service/internal/domain"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// AccountService handles tenant account settings operations.
type AccountService struct {
	accountRepo ports.AccountSettingsRepository
	pub         ports.EventPublisher
}

// NewAccountService creates a new AccountService.
func NewAccountService(accountRepo ports.AccountSettingsRepository, pub ports.EventPublisher) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
		pub:         pub,
	}
}

// GetSettings retrieves account settings for a tenant.
// [traces-to: US-FND-07.1.04, US-FND-07.2.04]
func (s *AccountService) GetSettings(ctx context.Context, tenantID string) ([]byte, error) {
	result, err := s.accountRepo.Get(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("get account settings: %w", err)
	}
	return result, nil
}

// UpdateBranding updates account branding fields (name, logo, color).
// [traces-to: US-FND-07.1.01, US-FND-07.1.02, US-FND-07.1.03]
func (s *AccountService) UpdateBranding(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	// Validate account name if provided
	if name, ok := data["account_name"].(string); ok {
		if err := domain.ValidateAccountName(name); err != nil {
			return nil, err
		}
	}

	// Validate color if provided
	if color, ok := data["primary_color"].(string); ok {
		if err := domain.ValidateHexColor(color); err != nil {
			return nil, err
		}
	}

	// Fetch current settings for version
	currentBytes, err := s.accountRepo.Get(ctx, tenantID)
	if err != nil {
		return nil, domain.ErrAccountSettingsNotFound
	}
	version := extractVersionFromColumnar(currentBytes)

	result, err := s.accountRepo.Update(ctx, tenantID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update branding: %w", err)
	}

	// Determine which field changed for the event
	field := "branding"
	if _, ok := data["account_name"]; ok {
		field = "name"
	} else if _, ok := data["logo_url"]; ok {
		field = "logo"
	} else if _, ok := data["primary_color"]; ok {
		field = "color"
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "account", "branding_updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.account.branding_updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.AccountBrandingUpdatedEvent{
			TenantID: tenantID,
			Field:    field,
		},
	})

	return result, nil
}

// UpdateLocale updates account locale fields (timezone, date format, language).
// [traces-to: US-FND-07.2.01, US-FND-07.2.02, US-FND-07.2.03]
func (s *AccountService) UpdateLocale(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	// Validate timezone if provided
	if tz, ok := data["timezone"].(string); ok {
		if err := domain.ValidateTimezone(tz); err != nil {
			return nil, err
		}
	}

	// Validate date format if provided
	if df, ok := data["date_format"].(string); ok {
		if err := domain.ValidateDateFormat(df); err != nil {
			return nil, err
		}
	}

	// Validate language if provided
	if lang, ok := data["language"].(string); ok {
		if err := domain.ValidateLanguage(lang); err != nil {
			return nil, err
		}
	}

	// Fetch current settings for version
	currentBytes, err := s.accountRepo.Get(ctx, tenantID)
	if err != nil {
		return nil, domain.ErrAccountSettingsNotFound
	}
	version := extractVersionFromColumnar(currentBytes)

	result, err := s.accountRepo.Update(ctx, tenantID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update locale: %w", err)
	}

	field := "locale"
	if _, ok := data["timezone"]; ok {
		field = "timezone"
	} else if _, ok := data["date_format"]; ok {
		field = "date_format"
	} else if _, ok := data["language"]; ok {
		field = "language"
	}

	eventSubject := natspkg.BuildEventSubject(tenantID, "identity", "account", "locale_updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "identity.account.locale_updated",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload: domain.AccountLocaleUpdatedEvent{
			TenantID: tenantID,
			Field:    field,
		},
	})

	return result, nil
}

// UpdateSettings updates account settings fields (combined branding + locale).
// Delegates to UpdateBranding or UpdateLocale based on the fields present.
// [traces-to: US-FND-07.1.01, US-FND-07.2.01]
func (s *AccountService) UpdateSettings(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	// Check if this is a branding update or locale update
	hasBranding := false
	hasLocale := false
	for key := range data {
		switch key {
		case "account_name", "logo_url", "primary_color":
			hasBranding = true
		case "timezone", "date_format", "language":
			hasLocale = true
		}
	}

	if hasBranding {
		return s.UpdateBranding(ctx, tenantID, data)
	}
	if hasLocale {
		return s.UpdateLocale(ctx, tenantID, data)
	}

	// Generic update
	currentBytes, err := s.accountRepo.Get(ctx, tenantID)
	if err != nil {
		return nil, domain.ErrAccountSettingsNotFound
	}
	version := extractVersionFromColumnar(currentBytes)
	return s.accountRepo.Update(ctx, tenantID, data, version)
}
