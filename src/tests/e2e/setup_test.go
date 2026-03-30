//go:build e2e

// Package e2e provides end-to-end tests that exercise complete user journeys
// through the API Gateway HTTP boundary. All inter-service communication
// happens via NATS — tests verify outcomes through API responses and, where
// needed, NATS event interception.
//
// Prerequisites: docker compose up -d (all services healthy).
// Run: go test -tags e2e -race -v -timeout 10m ./tests/e2e/...
//
// [traces-to: E2E-ALL]
package e2e

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// Environment configuration — no hardcoded URLs.
// ─────────────────────────────────────────────────────────────────────────────

// envConfig holds all environment-driven configuration for E2E tests.
type envConfig struct {
	GatewayURL string
	NatsURL    string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
}

// loadEnvConfig reads environment variables with sensible defaults for local dev.
func loadEnvConfig() envConfig {
	return envConfig{
		GatewayURL: envOrDefault("E2E_GATEWAY_URL", "http://localhost:8080"),
		NatsURL:    envOrDefault("E2E_NATS_URL", "nats://localhost:4222"),
		DBHost:     envOrDefault("E2E_DB_HOST", "localhost"),
		DBPort:     envOrDefault("E2E_DB_PORT", "5432"),
		DBUser:     envOrDefault("E2E_DB_USER", "motadata"),
		DBPassword: envOrDefault("E2E_DB_PASSWORD", "motadata"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// cfg is the global test configuration, initialized in TestMain.
var cfg envConfig

// ─────────────────────────────────────────────────────────────────────────────
// TestMain — suite-level setup and teardown.
// ─────────────────────────────────────────────────────────────────────────────

func TestMain(m *testing.M) {
	cfg = loadEnvConfig()

	// Wait for the API Gateway to become healthy before running tests.
	if err := waitForHealthy(cfg.GatewayURL+"/healthz", 60*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "E2E setup: gateway not healthy at %s: %v\n", cfg.GatewayURL, err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

// waitForHealthy polls the health endpoint until it returns 200 or timeout.
func waitForHealthy(url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 5 * time.Second}
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return nil
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("health check timed out after %s", timeout)
}
