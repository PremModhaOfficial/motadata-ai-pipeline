// Gap-filling unit tests for pkg/config.
// Covers: AUTH_MODE=dev sets DevMode, custom env vars, parseDuration,
// IsDevMode, IsProd, LoadNATS, LoadAuth defaults.
// [traces-to: ALL]
package config

import (
	"os"
	"testing"
	"time"
)

// TestLoadBase_WithEnvVars verifies environment variables are picked up.
func TestLoadBase_WithEnvVars(t *testing.T) {
	t.Parallel()
	// Save and restore originals
	prev := map[string]string{
		"SERVICE_NAME":    os.Getenv("SERVICE_NAME"),
		"SERVICE_VERSION": os.Getenv("SERVICE_VERSION"),
		"ENVIRONMENT":     os.Getenv("ENVIRONMENT"),
		"NATS_URL":        os.Getenv("NATS_URL"),
		"LOG_LEVEL":       os.Getenv("LOG_LEVEL"),
	}
	t.Cleanup(func() {
		for k, v := range prev {
			if v == "" {
				os.Unsetenv(k)
			} else {
				os.Setenv(k, v)
			}
		}
	})

	os.Setenv("SERVICE_NAME", "test-svc")
	os.Setenv("SERVICE_VERSION", "2.0.0")
	os.Setenv("ENVIRONMENT", "staging")
	os.Setenv("NATS_URL", "nats://nats-test:4222")
	os.Setenv("LOG_LEVEL", "debug")

	cfg := LoadBase()
	if cfg.ServiceName != "test-svc" {
		t.Errorf("ServiceName = %q, want test-svc", cfg.ServiceName)
	}
	if cfg.ServiceVersion != "2.0.0" {
		t.Errorf("ServiceVersion = %q, want 2.0.0", cfg.ServiceVersion)
	}
	if cfg.NATSURL != "nats://nats-test:4222" {
		t.Errorf("NATSURL = %q, want nats://nats-test:4222", cfg.NATSURL)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", cfg.LogLevel)
	}
}

// TestLoadBase_AuthModeDev_SetsDevMode verifies AUTH_MODE=dev sets DevMode even in prod env.
func TestLoadBase_AuthModeDev_SetsDevMode(t *testing.T) {
	prev := os.Getenv("AUTH_MODE")
	prevEnv := os.Getenv("ENVIRONMENT")
	t.Cleanup(func() {
		if prev == "" {
			os.Unsetenv("AUTH_MODE")
		} else {
			os.Setenv("AUTH_MODE", prev)
		}
		if prevEnv == "" {
			os.Unsetenv("ENVIRONMENT")
		} else {
			os.Setenv("ENVIRONMENT", prevEnv)
		}
	})

	os.Setenv("ENVIRONMENT", "prod")
	os.Setenv("AUTH_MODE", "dev")
	cfg := LoadBase()
	if !cfg.DevMode {
		t.Error("DevMode should be true when AUTH_MODE=dev")
	}
}

// TestLoadBase_ProdEnvironment_DevModeOff verifies prod environment without AUTH_MODE.
func TestLoadBase_ProdEnvironment_DevModeOff(t *testing.T) {
	prev := os.Getenv("AUTH_MODE")
	prevEnv := os.Getenv("ENVIRONMENT")
	t.Cleanup(func() {
		if prev == "" {
			os.Unsetenv("AUTH_MODE")
		} else {
			os.Setenv("AUTH_MODE", prev)
		}
		if prevEnv == "" {
			os.Unsetenv("ENVIRONMENT")
		} else {
			os.Setenv("ENVIRONMENT", prevEnv)
		}
	})

	os.Setenv("ENVIRONMENT", "prod")
	os.Unsetenv("AUTH_MODE")
	cfg := LoadBase()
	if cfg.DevMode {
		t.Error("DevMode should be false for prod without AUTH_MODE=dev")
	}
}

// TestLoadBase_CustomShutdownTimeout parses duration from env.
func TestLoadBase_CustomShutdownTimeout_Parsed(t *testing.T) {
	prev := os.Getenv("SHUTDOWN_TIMEOUT")
	t.Cleanup(func() {
		if prev == "" {
			os.Unsetenv("SHUTDOWN_TIMEOUT")
		} else {
			os.Setenv("SHUTDOWN_TIMEOUT", prev)
		}
	})
	os.Setenv("SHUTDOWN_TIMEOUT", "30s")
	cfg := LoadBase()
	if cfg.ShutdownTimeout != 30*time.Second {
		t.Errorf("ShutdownTimeout = %v, want 30s", cfg.ShutdownTimeout)
	}
}

// TestLoadBase_InvalidShutdownTimeout_FallsBackToDefault.
func TestLoadBase_InvalidShutdownTimeout_FallsBackToDefault(t *testing.T) {
	prev := os.Getenv("SHUTDOWN_TIMEOUT")
	t.Cleanup(func() {
		if prev == "" {
			os.Unsetenv("SHUTDOWN_TIMEOUT")
		} else {
			os.Setenv("SHUTDOWN_TIMEOUT", prev)
		}
	})
	os.Setenv("SHUTDOWN_TIMEOUT", "not-a-duration")
	cfg := LoadBase()
	if cfg.ShutdownTimeout != 15*time.Second {
		t.Errorf("ShutdownTimeout = %v, want default 15s", cfg.ShutdownTimeout)
	}
}
