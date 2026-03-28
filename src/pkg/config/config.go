// Package config provides base configuration loading from environment variables.
// [traces-to: SDK]
package config

import (
	"os"
	"time"
)

// Base holds common configuration shared by all services.
type Base struct {
	ServiceName     string
	ServiceVersion  string
	Environment     string
	NATSURL         string
	DevMode         bool
	ShutdownTimeout time.Duration
}

// LoadBase loads base configuration from environment variables.
func LoadBase() Base {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "development"
	}
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}
	svcName := os.Getenv("SERVICE_NAME")
	if svcName == "" {
		svcName = "unknown-service"
	}
	svcVersion := os.Getenv("SERVICE_VERSION")
	if svcVersion == "" {
		svcVersion = "0.0.0"
	}
	devMode := os.Getenv("DEV_MODE") == "true" || env == "development"

	return Base{
		ServiceName:     svcName,
		ServiceVersion:  svcVersion,
		Environment:     env,
		NATSURL:         natsURL,
		DevMode:         devMode,
		ShutdownTimeout: 15 * time.Second,
	}
}
