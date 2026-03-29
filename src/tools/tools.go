//go:build tools

// Package tools anchors tool and test infrastructure dependencies in go.mod.
// These packages are used by service code (pgx, redis) and tests (testify, testcontainers)
// but may not be imported by pkg/ files that exist during the early foundation wave.
// The //go:build tools constraint keeps this file out of production builds.
package tools

import (
	// Data access — DAL service uses pgx for PostgreSQL connections
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/pgxpool"

	// Caching — DAL service uses go-redis for Dragonfly L2 cache
	_ "github.com/redis/go-redis/v9"

	// Testing infrastructure
	_ "github.com/stretchr/testify/assert"
	_ "github.com/stretchr/testify/require"

	// Mock generation
	_ "go.uber.org/mock/mockgen"

	// Embedded NATS for integration tests
	_ "github.com/nats-io/nats-server/v2/server"

	// Testcontainers for PostgreSQL integration tests
	_ "github.com/testcontainers/testcontainers-go"
)
