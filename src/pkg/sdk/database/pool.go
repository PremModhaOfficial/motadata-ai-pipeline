// Package database provides PostgreSQL connection pool management
// and tenant-scoped transaction helpers.
// [traces-to: sdk]
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PoolOption configures the database connection pool.
type PoolOption func(*poolConfig)

type poolConfig struct {
	maxConns          int32
	minConns          int32
	maxConnLifetime   time.Duration
	maxConnIdleTime   time.Duration
	healthCheckPeriod time.Duration
}

func defaultPoolConfig() *poolConfig {
	return &poolConfig{
		maxConns:          20,
		minConns:          2,
		maxConnLifetime:   30 * time.Minute,
		maxConnIdleTime:   5 * time.Minute,
		healthCheckPeriod: 30 * time.Second,
	}
}

// WithMaxConns sets the maximum number of connections in the pool.
func WithMaxConns(n int32) PoolOption {
	return func(c *poolConfig) {
		c.maxConns = n
	}
}

// WithMinConns sets the minimum number of idle connections maintained.
func WithMinConns(n int32) PoolOption {
	return func(c *poolConfig) {
		c.minConns = n
	}
}

// WithMaxConnLifetime sets the maximum lifetime of a connection.
func WithMaxConnLifetime(d time.Duration) PoolOption {
	return func(c *poolConfig) {
		c.maxConnLifetime = d
	}
}

// NewPool creates a pgxpool.Pool for an application database.
// DSN from environment/secret. One pool per app-database, NOT per tenant.
func NewPool(ctx context.Context, dsn string, opts ...PoolOption) (*pgxpool.Pool, error) {
	cfg := defaultPoolConfig()
	for _, o := range opts {
		o(cfg)
	}

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse pool config: %w", err)
	}

	poolCfg.MaxConns = cfg.maxConns
	poolCfg.MinConns = cfg.minConns
	poolCfg.MaxConnLifetime = cfg.maxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.maxConnIdleTime
	poolCfg.HealthCheckPeriod = cfg.healthCheckPeriod

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// Verify connectivity.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}
