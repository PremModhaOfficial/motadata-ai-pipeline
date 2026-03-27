// [traces-to: sdk]
package database

import (
	"testing"
	"time"
)

func TestDefaultPoolConfig(t *testing.T) {
	cfg := defaultPoolConfig()
	if cfg.maxConns != 20 {
		t.Errorf("maxConns = %d, want 20", cfg.maxConns)
	}
	if cfg.minConns != 2 {
		t.Errorf("minConns = %d, want 2", cfg.minConns)
	}
}

func TestPoolOptions(t *testing.T) {
	cfg := defaultPoolConfig()

	WithMaxConns(50)(cfg)
	if cfg.maxConns != 50 {
		t.Errorf("WithMaxConns: maxConns = %d, want 50", cfg.maxConns)
	}

	WithMinConns(5)(cfg)
	if cfg.minConns != 5 {
		t.Errorf("WithMinConns: minConns = %d, want 5", cfg.minConns)
	}

	WithMaxConnLifetime(1 * time.Hour)(cfg)
	if cfg.maxConnLifetime != 1*time.Hour {
		t.Errorf("WithMaxConnLifetime: = %v, want 1h", cfg.maxConnLifetime)
	}
}

// Note: NewPool, WithTenant, and MigrateAllTenants require a real PostgreSQL
// connection and are tested via integration tests with testcontainers.
// Unit tests here cover configuration and options only.
