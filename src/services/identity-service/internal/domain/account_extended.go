// Package domain provides account settings domain logic for the identity service.
// [traces-to: US-FND-07.1.01, US-FND-07.1.02, US-FND-07.1.03, US-FND-07.1.04]
// [traces-to: US-FND-07.2.01, US-FND-07.2.02, US-FND-07.2.03, US-FND-07.2.04]
package domain

import (
	"regexp"
	"strings"
	"time"

	"github.com/motadata/platform/pkg/errors"
)

// Account validation errors.
var (
	ErrInvalidTimezone   = errors.New("INVALID_TIMEZONE", "timezone must be a valid IANA timezone")
	ErrInvalidDateFormat = errors.New("INVALID_DATE_FORMAT", "date format is not supported")
	ErrInvalidColor      = errors.New("INVALID_COLOR", "color must be a valid hex color code")
	ErrInvalidLanguage   = errors.New("INVALID_LANGUAGE", "language is not supported")
	ErrAccountNameEmpty  = errors.New("ACCOUNT_NAME_EMPTY", "account name cannot be empty")
)

// ValidDateFormats is the set of supported date display formats.
// [traces-to: US-FND-07.2.02]
var ValidDateFormats = map[string]bool{
	"MM/DD/YYYY": true,
	"DD/MM/YYYY": true,
	"YYYY-MM-DD": true,
	"DD-MM-YYYY": true,
	"DD.MM.YYYY": true,
}

// ValidLanguages is the set of supported languages.
// [traces-to: US-FND-07.2.03]
var ValidLanguages = map[string]bool{
	"en": true,
	"hi": true,
	"es": true,
	"fr": true,
	"de": true,
	"ja": true,
	"zh": true,
	"pt": true,
}

// hexColorRegex validates hex color codes (#RRGGBB or #RGB).
var hexColorRegex = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// commonTimezones is a subset of valid IANA timezone identifiers for fast validation.
var commonTimezones = map[string]bool{
	"UTC": true, "GMT": true,
	"US/Eastern": true, "US/Central": true, "US/Mountain": true, "US/Pacific": true,
	"America/New_York": true, "America/Chicago": true, "America/Denver": true,
	"America/Los_Angeles": true, "America/Toronto": true, "America/Sao_Paulo": true,
	"Europe/London": true, "Europe/Paris": true, "Europe/Berlin": true,
	"Europe/Moscow": true, "Europe/Istanbul": true,
	"Asia/Kolkata": true, "Asia/Tokyo": true, "Asia/Shanghai": true,
	"Asia/Singapore": true, "Asia/Dubai": true, "Asia/Seoul": true,
	"Australia/Sydney": true, "Australia/Melbourne": true,
	"Pacific/Auckland": true,
	"Africa/Lagos": true, "Africa/Johannesburg": true, "Africa/Cairo": true,
}

// ValidateTimezone checks if a timezone string is a known IANA timezone.
// [traces-to: US-FND-07.2.01]
func ValidateTimezone(tz string) error {
	if tz == "" {
		return ErrInvalidTimezone
	}
	if commonTimezones[tz] {
		return nil
	}
	// Accept any string that starts with a continent prefix
	for _, prefix := range []string{"Africa/", "America/", "Antarctica/", "Asia/", "Atlantic/", "Australia/", "Europe/", "Indian/", "Pacific/", "US/", "Etc/"} {
		if strings.HasPrefix(tz, prefix) {
			return nil
		}
	}
	return ErrInvalidTimezone
}

// ValidateDateFormat checks if a date format string is supported.
// [traces-to: US-FND-07.2.02]
func ValidateDateFormat(format string) error {
	if !ValidDateFormats[format] {
		return ErrInvalidDateFormat
	}
	return nil
}

// ValidateHexColor checks if a color string is a valid hex code.
// [traces-to: US-FND-07.1.03]
func ValidateHexColor(color string) error {
	if color == "" {
		return nil // Empty means no change
	}
	if !hexColorRegex.MatchString(color) {
		return ErrInvalidColor
	}
	return nil
}

// ValidateLanguage checks if a language code is supported.
// [traces-to: US-FND-07.2.03]
func ValidateLanguage(lang string) error {
	if !ValidLanguages[lang] {
		return ErrInvalidLanguage
	}
	return nil
}

// ValidateAccountName checks that the account name is not empty.
// [traces-to: US-FND-07.1.01]
func ValidateAccountName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrAccountNameEmpty
	}
	return nil
}

// AccountSettingsToMap converts account settings to a DAL-compatible map.
// [traces-to: US-FND-07.1.01]
func AccountSettingsToMap(s *AccountSettings) map[string]interface{} {
	return map[string]interface{}{
		"id":            s.ID,
		"tenant_id":     s.TenantID,
		"account_name":  s.AccountName,
		"timezone":      s.Timezone,
		"date_format":   s.DateFormat,
		"language":      s.Language,
		"primary_color": s.PrimaryColor,
		"logo_url":      s.LogoURL,
		"version":       s.Version,
		"updated_at":    s.UpdatedAt.Format(time.RFC3339),
		"updated_by":    s.UpdatedBy,
	}
}
