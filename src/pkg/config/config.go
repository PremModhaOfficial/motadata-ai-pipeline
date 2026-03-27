// Package config provides base configuration loading from environment variables.
// STUB — sdk-implementor will provide the full implementation.
// [traces-to: all-services]
package config

import (
	"os"
	"time"
)

// BaseConfig holds common configuration shared across all services.
type BaseConfig struct {
	ServiceName     string
	ServiceVersion  string
	Environment     string
	NATSURL         string
	DevMode         bool
	ShutdownTimeout time.Duration
}

// LoadBase reads base configuration from environment variables.
func LoadBase() *BaseConfig {
	devMode := os.Getenv("DEV_MODE") == "true" || os.Getenv("AUTH_MODE") == "dev"
	return &BaseConfig{
		ServiceName:     getEnv("SERVICE_NAME", "motadata-service"),
		ServiceVersion:  getEnv("SERVICE_VERSION", "dev"),
		Environment:     getEnv("ENVIRONMENT", "development"),
		NATSURL:         getEnv("NATS_URL", "nats://localhost:4222"),
		DevMode:         devMode,
		ShutdownTimeout: 15 * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
