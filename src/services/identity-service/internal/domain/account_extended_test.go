// Package domain tests account settings domain logic.
// [traces-to: US-FND-07.1.01, US-FND-07.1.03, US-FND-07.2.01, US-FND-07.2.02, US-FND-07.2.03]
package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestValidateTimezone verifies IANA timezone validation.
// [traces-to: US-FND-07.2.01/TS-01]
func TestValidateTimezone(t *testing.T) {
	tests := []struct {
		name    string
		tz      string
		wantErr bool
	}{
		{"UTC", "UTC", false},
		{"Asia/Kolkata", "Asia/Kolkata", false},
		{"America/New_York", "America/New_York", false},
		{"Europe/London", "Europe/London", false},
		{"unknown timezone", "Mars/Olympus", true},
		{"empty", "", true},
		{"just a word", "foobar", true},
		{"US/Eastern", "US/Eastern", false},
		{"Etc/GMT+5", "Etc/GMT+5", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTimezone(tt.tz)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestValidateDateFormat verifies date format validation.
// [traces-to: US-FND-07.2.02/TS-01]
func TestValidateDateFormat(t *testing.T) {
	tests := []struct {
		format  string
		wantErr bool
	}{
		{"MM/DD/YYYY", false},
		{"DD/MM/YYYY", false},
		{"YYYY-MM-DD", false},
		{"DD-MM-YYYY", false},
		{"DD.MM.YYYY", false},
		{"YYYY/MM/DD", true},
		{"invalid", true},
		{"", true},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			err := ValidateDateFormat(tt.format)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestValidateHexColor verifies hex color code validation.
// [traces-to: US-FND-07.1.03/TS-01]
func TestValidateHexColor(t *testing.T) {
	tests := []struct {
		color   string
		wantErr bool
	}{
		{"#FF5733", false},
		{"#fff", false},
		{"#000000", false},
		{"#ABC", false},
		{"", false}, // empty means no change
		{"FF5733", true},
		{"#GGGGGG", true},
		{"#12345", true},
		{"not-a-color", true},
	}

	for _, tt := range tests {
		t.Run(tt.color, func(t *testing.T) {
			err := ValidateHexColor(tt.color)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestValidateLanguage verifies language code validation.
// [traces-to: US-FND-07.2.03/TS-01]
func TestValidateLanguage(t *testing.T) {
	tests := []struct {
		lang    string
		wantErr bool
	}{
		{"en", false},
		{"hi", false},
		{"es", false},
		{"fr", false},
		{"xx", true},
		{"", true},
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			err := ValidateLanguage(tt.lang)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestValidateAccountName verifies account name validation.
// [traces-to: US-FND-07.1.01/TS-01]
func TestValidateAccountName(t *testing.T) {
	assert.NoError(t, ValidateAccountName("Acme Corp"))
	assert.Error(t, ValidateAccountName(""))
	assert.Error(t, ValidateAccountName("   "))
}

// TestAccountSettingsToMap verifies map conversion.
// [traces-to: US-FND-07.1.01/TS-02]
func TestAccountSettingsToMap(t *testing.T) {
	settings := NewAccountSettings("acc-1", "t-001")
	settings.AccountName = "Test Corp"
	settings.PrimaryColor = "#FF0000"
	m := AccountSettingsToMap(settings)

	assert.Equal(t, "acc-1", m["id"])
	assert.Equal(t, "t-001", m["tenant_id"])
	assert.Equal(t, "Test Corp", m["account_name"])
	assert.Equal(t, "UTC", m["timezone"])
	assert.Equal(t, "MM/DD/YYYY", m["date_format"])
	assert.Equal(t, "en", m["language"])
	assert.Equal(t, "#FF0000", m["primary_color"])
}
