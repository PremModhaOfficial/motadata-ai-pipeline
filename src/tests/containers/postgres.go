//go:build integration

// Package containers provides testcontainer helpers for integration tests.
// [traces-to: ALL]
package containers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// PostgresContainer wraps a testcontainers PostgreSQL instance.
type PostgresContainer struct {
	Container testcontainers.Container
	DSN       string
	Host      string
	Port      string
}

// SetupPostgres starts a PostgreSQL 18 container using duckdb/duckdb:latest
// (includes PG18 + pg_duckdb). Returns a connected *pgxpool.Pool.
// Registers t.Cleanup() for container teardown.
func SetupPostgres(t *testing.T) *PostgresContainer {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "duckdb/duckdb:latest",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpass",
			"POSTGRES_DB":       "motadata_app_db",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("SetupPostgres: start container: %v", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("SetupPostgres: get host: %v", err)
	}
	mappedPort, err := container.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatalf("SetupPostgres: get port: %v", err)
	}

	dsn := fmt.Sprintf("postgres://testuser:testpass@%s:%s/motadata_app_db?sslmode=disable",
		host, mappedPort.Port())

	pc := &PostgresContainer{
		Container: container,
		DSN:       dsn,
		Host:      host,
		Port:      mappedPort.Port(),
	}

	t.Cleanup(func() {
		if termErr := container.Terminate(context.Background()); termErr != nil {
			t.Logf("SetupPostgres: terminate: %v", termErr)
		}
	})

	return pc
}

// Pool creates a pgxpool.Pool connected to the container.
func (pc *PostgresContainer) Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, pc.DSN)
	if err != nil {
		t.Fatalf("PostgresContainer.Pool: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool
}

// CreateDatabase creates a new database in the container and returns its DSN.
func (pc *PostgresContainer) CreateDatabase(t *testing.T, dbName string) string {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, pc.DSN)
	if err != nil {
		t.Fatalf("CreateDatabase: connect: %v", err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, fmt.Sprintf(`CREATE DATABASE "%s"`, dbName))
	if err != nil {
		t.Fatalf("CreateDatabase: create %s: %v", dbName, err)
	}

	return fmt.Sprintf("postgres://testuser:testpass@%s:%s/%s?sslmode=disable",
		pc.Host, pc.Port, dbName)
}

// CreateTenantSchema creates a schema in the given database for a tenant.
func (pc *PostgresContainer) CreateTenantSchema(t *testing.T, dsn, schemaName string) {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("CreateTenantSchema: connect: %v", err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS "%s"`, schemaName))
	if err != nil {
		t.Fatalf("CreateTenantSchema: create %s: %v", schemaName, err)
	}
}

// ExecSQL executes raw SQL against the given DSN.
func ExecSQL(t *testing.T, dsn, sql string) {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("ExecSQL: connect: %v", err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, sql)
	if err != nil {
		t.Fatalf("ExecSQL: exec: %v", err)
	}
}

// PoolForDSN creates a pgxpool.Pool for an arbitrary DSN.
func PoolForDSN(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("PoolForDSN: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool
}
