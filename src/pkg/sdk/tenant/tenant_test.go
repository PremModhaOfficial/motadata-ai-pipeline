// [traces-to: sdk]
package tenant

import (
	"context"
	stderrors "errors"
	"fmt"
	"testing"
	"time"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
)

// mockHeaderGetter implements HeaderGetter for testing.
type mockHeaderGetter struct {
	headers map[string][]string
}

func (m *mockHeaderGetter) Header() map[string][]string {
	return m.headers
}

func TestFromHeaders(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string][]string
		wantTC  TenantContext
		wantErr bool
	}{
		{
			name: "valid headers",
			headers: map[string][]string{
				HeaderTenantID:  {"tenant-123"},
				HeaderUserID:    {"user-456"},
				HeaderUserRoles: {"admin,editor"},
				HeaderRequestID: {"req-789"},
			},
			wantTC: TenantContext{
				TenantID:  "tenant-123",
				UserID:    "user-456",
				Roles:     []string{"admin", "editor"},
				RequestID: "req-789",
			},
			wantErr: false,
		},
		{
			name:    "missing tenant ID",
			headers: map[string][]string{HeaderUserID: {"user-456"}},
			wantErr: true,
		},
		{
			name:    "empty headers",
			headers: map[string][]string{},
			wantErr: true,
		},
		{
			name: "tenant ID only",
			headers: map[string][]string{
				HeaderTenantID: {"tenant-123"},
			},
			wantTC: TenantContext{
				TenantID: "tenant-123",
			},
			wantErr: false,
		},
		{
			name: "roles with whitespace",
			headers: map[string][]string{
				HeaderTenantID:  {"t1"},
				HeaderUserRoles: {" admin , editor , "},
			},
			wantTC: TenantContext{
				TenantID: "t1",
				Roles:    []string{"admin", "editor"},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hg := &mockHeaderGetter{headers: tt.headers}
			got, err := FromHeaders(hg)
			if (err != nil) != tt.wantErr {
				t.Errorf("FromHeaders() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.TenantID != tt.wantTC.TenantID {
					t.Errorf("TenantID = %q, want %q", got.TenantID, tt.wantTC.TenantID)
				}
				if got.UserID != tt.wantTC.UserID {
					t.Errorf("UserID = %q, want %q", got.UserID, tt.wantTC.UserID)
				}
				if got.RequestID != tt.wantTC.RequestID {
					t.Errorf("RequestID = %q, want %q", got.RequestID, tt.wantTC.RequestID)
				}
				if len(got.Roles) != len(tt.wantTC.Roles) {
					t.Errorf("Roles len = %d, want %d", len(got.Roles), len(tt.wantTC.Roles))
				}
			}
		})
	}
}

func TestTenantContext_Validate(t *testing.T) {
	tests := []struct {
		name    string
		tc      TenantContext
		wantErr bool
	}{
		{name: "valid", tc: TenantContext{TenantID: "t1"}, wantErr: false},
		{name: "empty tenant ID", tc: TenantContext{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.tc.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// mockTx implements TxExecutor for testing.
type mockTx struct {
	lastSQL string
	err     error
}

func (m *mockTx) Exec(ctx context.Context, sql string, args ...any) (any, error) {
	m.lastSQL = sql
	return nil, m.err
}

func TestSetSearchPath(t *testing.T) {
	tests := []struct {
		name       string
		schema     string
		txErr      error
		wantErr    bool
		wantSQL    string
	}{
		{
			name:    "valid tenant schema",
			schema:  "t_abcd1234",
			wantErr: false,
			wantSQL: "SET LOCAL search_path = 't_abcd1234'",
		},
		{
			name:    "management schema",
			schema:  "_mgmt",
			wantErr: false,
			wantSQL: "SET LOCAL search_path = '_mgmt'",
		},
		{
			name:    "invalid schema name",
			schema:  "public; DROP TABLE --",
			wantErr: true,
		},
		{
			name:    "too short schema",
			schema:  "t_abc",
			wantErr: true,
		},
		{
			name:    "tx error",
			schema:  "t_abcd1234",
			txErr:   fmt.Errorf("connection lost"),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := &mockTx{err: tt.txErr}
			err := SetSearchPath(context.Background(), tx, tt.schema)
			if (err != nil) != tt.wantErr {
				t.Errorf("SetSearchPath() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tx.lastSQL != tt.wantSQL {
				t.Errorf("SQL = %q, want %q", tx.lastSQL, tt.wantSQL)
			}
		})
	}
}

func TestIsValidSchemaName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid hex", "t_abcdef12", true},
		{"valid all digits", "t_12345678", true},
		{"mgmt", "_mgmt", true},
		{"uppercase hex", "t_ABCDEF12", false},
		{"too short", "t_abc", false},
		{"no prefix", "xabcdef12", false},
		{"sql injection", "'; DROP--", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidSchemaName(tt.input); got != tt.want {
				t.Errorf("isValidSchemaName(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// mockRow implements Row for testing.
type mockRow struct {
	val string
	err error
}

func (m *mockRow) Scan(dest ...any) error {
	if m.err != nil {
		return m.err
	}
	if len(dest) > 0 {
		if p, ok := dest[0].(*string); ok {
			*p = m.val
		}
	}
	return nil
}

// mockPool implements PoolQuerier for testing.
type mockPool struct {
	row *mockRow
}

func (m *mockPool) QueryRow(ctx context.Context, sql string, args ...any) Row {
	return m.row
}

func TestSchemaResolver_Resolve(t *testing.T) {
	t.Run("cache miss then hit", func(t *testing.T) {
		pool := &mockPool{row: &mockRow{val: "t_aabb1122"}}
		r := NewSchemaResolver()

		// First call should query.
		got, err := r.Resolve(context.Background(), pool, "tenant-1")
		if err != nil {
			t.Fatalf("Resolve() error = %v", err)
		}
		if got != "t_aabb1122" {
			t.Errorf("Resolve() = %q, want %q", got, "t_aabb1122")
		}

		// Second call should use cache.
		pool.row = &mockRow{err: fmt.Errorf("should not be called")}
		got, err = r.Resolve(context.Background(), pool, "tenant-1")
		if err != nil {
			t.Fatalf("Resolve() cached error = %v", err)
		}
		if got != "t_aabb1122" {
			t.Errorf("Resolve() cached = %q, want %q", got, "t_aabb1122")
		}
	})

	t.Run("empty tenant ID", func(t *testing.T) {
		r := NewSchemaResolver()
		_, err := r.Resolve(context.Background(), nil, "")
		if err == nil {
			t.Error("Resolve() expected error for empty tenant ID")
		}
		// The error wraps ErrValidation with code "EMPTY_TENANT_ID".
		var appErr *sdkerrors.AppError
		if !stderrors.As(err, &appErr) {
			t.Error("expected AppError")
		} else if appErr.Status != 400 {
			t.Errorf("expected status 400, got %d", appErr.Status)
		}
	})

	t.Run("tenant not found", func(t *testing.T) {
		pool := &mockPool{row: &mockRow{err: fmt.Errorf("no rows")}}
		r := NewSchemaResolver()
		_, err := r.Resolve(context.Background(), pool, "missing-tenant")
		if err == nil {
			t.Error("Resolve() expected error for missing tenant")
		}
	})

	t.Run("invalidate clears cache", func(t *testing.T) {
		pool := &mockPool{row: &mockRow{val: "t_aabb1122"}}
		r := NewSchemaResolver()

		_, _ = r.Resolve(context.Background(), pool, "tenant-1")
		r.Invalidate("tenant-1")

		// Should be gone from cache.
		r.mu.RLock()
		_, exists := r.cache["tenant-1"]
		r.mu.RUnlock()
		if exists {
			t.Error("Invalidate() did not remove from cache")
		}
	})
}

func TestSchemaResolver_CacheExpiry(t *testing.T) {
	r := NewSchemaResolver()
	r.mu.Lock()
	r.cache["expired"] = cacheEntry{schema: "t_old00000", expiresAt: time.Now().Add(-1 * time.Minute)}
	r.mu.Unlock()

	pool := &mockPool{row: &mockRow{val: "t_new11111"}}
	got, err := r.Resolve(context.Background(), pool, "expired")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got != "t_new11111" {
		t.Errorf("Resolve() = %q, want refreshed value", got)
	}
}
