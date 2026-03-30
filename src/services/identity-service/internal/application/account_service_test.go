// Package application tests account service logic.
// [traces-to: US-FND-07.1.01, US-FND-07.1.03, US-FND-07.2.01, US-FND-07.2.02, US-FND-07.2.03]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/services/identity-service/internal/domain"
)

const acctTestTenantID = "t-acct-001"

// --- Mock for account repo ---

type mockAccountRepo struct {
	getFn    func(ctx context.Context, tenantID string) ([]byte, error)
	updateFn func(ctx context.Context, tenantID string, data map[string]interface{}, version int) ([]byte, error)
}

func (m *mockAccountRepo) Get(ctx context.Context, tenantID string) ([]byte, error) {
	if m.getFn != nil {
		return m.getFn(ctx, tenantID)
	}
	return nil, domain.ErrAccountSettingsNotFound
}
func (m *mockAccountRepo) Update(ctx context.Context, tenantID string, data map[string]interface{}, version int) ([]byte, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, tenantID, data, version)
	}
	return []byte{}, nil
}

func makeAccountSettingsBytes(t *testing.T) []byte {
	t.Helper()
	settings := domain.AccountSettings{
		ID:           "acc-1",
		TenantID:     acctTestTenantID,
		AccountName:  "Test Corp",
		Timezone:     "UTC",
		DateFormat:   "MM/DD/YYYY",
		Language:     "en",
		PrimaryColor: "#000000",
		Version:      1,
	}
	data, err := msgpack.Marshal(&settings)
	require.NoError(t, err)
	return data
}

// TestUpdateBranding_SetAccountName sets account name.
// [traces-to: US-FND-07.1.01/TS-01]
func TestUpdateBranding_SetAccountName(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewAccountService(
		&mockAccountRepo{
			getFn: func(_ context.Context, _ string) ([]byte, error) {
				return makeAccountSettingsBytes(t), nil
			},
		},
		pub,
	)

	data := map[string]interface{}{"account_name": "New Corp Name"}
	_, err := svc.UpdateBranding(context.Background(), acctTestTenantID, data)
	assert.NoError(t, err)

	found := false
	for _, e := range pub.publishedEvents {
		if e.Event.EventType == "identity.account.branding_updated" {
			found = true
		}
	}
	assert.True(t, found)
}

// TestUpdateBranding_EmptyName fails validation.
// [traces-to: US-FND-07.1.01/TS-02]
func TestUpdateBranding_EmptyName(t *testing.T) {
	svc := NewAccountService(
		&mockAccountRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"account_name": ""}
	_, err := svc.UpdateBranding(context.Background(), acctTestTenantID, data)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrAccountNameEmpty)
}

// TestUpdateBranding_InvalidColor fails with invalid hex color.
// [traces-to: US-FND-07.1.03/TS-01]
func TestUpdateBranding_InvalidColor(t *testing.T) {
	svc := NewAccountService(
		&mockAccountRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"primary_color": "not-hex"}
	_, err := svc.UpdateBranding(context.Background(), acctTestTenantID, data)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidColor)
}

// TestUpdateBranding_ValidColor succeeds with valid hex color.
// [traces-to: US-FND-07.1.03/TS-02]
func TestUpdateBranding_ValidColor(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewAccountService(
		&mockAccountRepo{
			getFn: func(_ context.Context, _ string) ([]byte, error) {
				return makeAccountSettingsBytes(t), nil
			},
		},
		pub,
	)

	data := map[string]interface{}{"primary_color": "#FF5733"}
	_, err := svc.UpdateBranding(context.Background(), acctTestTenantID, data)
	assert.NoError(t, err)
}

// TestUpdateLocale_SetTimezone validates and sets timezone.
// [traces-to: US-FND-07.2.01/TS-01]
func TestUpdateLocale_SetTimezone(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewAccountService(
		&mockAccountRepo{
			getFn: func(_ context.Context, _ string) ([]byte, error) {
				return makeAccountSettingsBytes(t), nil
			},
		},
		pub,
	)

	data := map[string]interface{}{"timezone": "Asia/Kolkata"}
	_, err := svc.UpdateLocale(context.Background(), acctTestTenantID, data)
	assert.NoError(t, err)
}

// TestUpdateLocale_InvalidTimezone fails with invalid timezone.
// [traces-to: US-FND-07.2.01/TS-02]
func TestUpdateLocale_InvalidTimezone(t *testing.T) {
	svc := NewAccountService(
		&mockAccountRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"timezone": "Not/A/Timezone"}
	_, err := svc.UpdateLocale(context.Background(), acctTestTenantID, data)
	assert.Error(t, err)
}

// TestUpdateLocale_SetDateFormat validates and sets date format.
// [traces-to: US-FND-07.2.02/TS-01]
func TestUpdateLocale_SetDateFormat(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewAccountService(
		&mockAccountRepo{
			getFn: func(_ context.Context, _ string) ([]byte, error) {
				return makeAccountSettingsBytes(t), nil
			},
		},
		pub,
	)

	data := map[string]interface{}{"date_format": "DD/MM/YYYY"}
	_, err := svc.UpdateLocale(context.Background(), acctTestTenantID, data)
	assert.NoError(t, err)
}

// TestUpdateLocale_InvalidDateFormat fails.
// [traces-to: US-FND-07.2.02/TS-02]
func TestUpdateLocale_InvalidDateFormat(t *testing.T) {
	svc := NewAccountService(
		&mockAccountRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"date_format": "INVALID"}
	_, err := svc.UpdateLocale(context.Background(), acctTestTenantID, data)
	assert.Error(t, err)
}

// TestUpdateLocale_SetLanguage validates and sets language.
// [traces-to: US-FND-07.2.03/TS-01]
func TestUpdateLocale_SetLanguage(t *testing.T) {
	pub := &mockEventPublisherShared{}
	svc := NewAccountService(
		&mockAccountRepo{
			getFn: func(_ context.Context, _ string) ([]byte, error) {
				return makeAccountSettingsBytes(t), nil
			},
		},
		pub,
	)

	data := map[string]interface{}{"language": "hi"}
	_, err := svc.UpdateLocale(context.Background(), acctTestTenantID, data)
	assert.NoError(t, err)
}

// TestUpdateLocale_InvalidLanguage fails.
// [traces-to: US-FND-07.2.03/TS-02]
func TestUpdateLocale_InvalidLanguage(t *testing.T) {
	svc := NewAccountService(
		&mockAccountRepo{},
		&mockEventPublisherShared{},
	)

	data := map[string]interface{}{"language": "xx"}
	_, err := svc.UpdateLocale(context.Background(), acctTestTenantID, data)
	assert.Error(t, err)
}

// TestGetSettings_Success retrieves account settings.
// [traces-to: US-FND-07.1.04/TS-01, US-FND-07.2.04/TS-01]
func TestGetSettings_Success(t *testing.T) {
	svc := NewAccountService(
		&mockAccountRepo{
			getFn: func(_ context.Context, _ string) ([]byte, error) {
				return makeAccountSettingsBytes(t), nil
			},
		},
		&mockEventPublisherShared{},
	)

	result, err := svc.GetSettings(context.Background(), acctTestTenantID)
	assert.NoError(t, err)
	assert.NotEmpty(t, result)
}
