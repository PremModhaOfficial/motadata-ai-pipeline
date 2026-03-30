// Package config provides configuration loading from environment variables
// for all platform services. It supports dev-mode fallbacks and validation.
// [traces-to: ALL]
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// BaseConfig holds configuration common to all services.
type BaseConfig struct {
	ServiceName     string        `msgpack:"service_name"`
	ServiceVersion  string        `msgpack:"service_version"`
	Environment     string        `msgpack:"environment"`
	NATSURL         string        `msgpack:"nats_url"`
	NATSNKeyFile    string        `msgpack:"nats_nkey_file"`
	LogLevel        string        `msgpack:"log_level"`
	OTelEndpoint    string        `msgpack:"otel_endpoint"`
	HealthPort      string        `msgpack:"health_port"`
	DevMode         bool          `msgpack:"dev_mode"`
	ShutdownTimeout time.Duration `msgpack:"shutdown_timeout"`
}

// LoadBase reads BaseConfig from environment variables with sensible defaults.
func LoadBase() *BaseConfig {
	cfg := &BaseConfig{
		ServiceName:     envOrDefault("SERVICE_NAME", "unknown"),
		ServiceVersion:  envOrDefault("SERVICE_VERSION", "0.0.0"),
		Environment:     envOrDefault("ENVIRONMENT", "dev"),
		NATSURL:         envOrDefault("NATS_URL", "nats://nats:4222"),
		NATSNKeyFile:    os.Getenv("NATS_NKEY_FILE"),
		LogLevel:        envOrDefault("LOG_LEVEL", "info"),
		OTelEndpoint:    envOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317"),
		HealthPort:      envOrDefault("HEALTH_PORT", "8081"),
		ShutdownTimeout: parseDurationOrDefault("SHUTDOWN_TIMEOUT", 15*time.Second),
	}
	cfg.DevMode = cfg.Environment == "dev" || os.Getenv("AUTH_MODE") == "dev"
	return cfg
}

// NATSConfig holds NATS-specific configuration.
type NATSConfig struct {
	URL           string        `msgpack:"url"`
	NKeyFile      string        `msgpack:"nkey_file"`
	TLSCertFile   string        `msgpack:"tls_cert_file"`
	TLSKeyFile    string        `msgpack:"tls_key_file"`
	TLSCAFile     string        `msgpack:"tls_ca_file"`
	MaxReconnects int           `msgpack:"max_reconnects"`
	ReconnectWait time.Duration `msgpack:"reconnect_wait"`
}

// LoadNATS reads NATS configuration from environment variables.
func LoadNATS() *NATSConfig {
	return &NATSConfig{
		URL:           envOrDefault("NATS_URL", "nats://nats:4222"),
		NKeyFile:      os.Getenv("NATS_NKEY_FILE"),
		TLSCertFile:   os.Getenv("NATS_TLS_CERT"),
		TLSKeyFile:    os.Getenv("NATS_TLS_KEY"),
		TLSCAFile:     os.Getenv("NATS_TLS_CA"),
		MaxReconnects: parseIntOrDefault("NATS_MAX_RECONNECTS", 60),
		ReconnectWait: parseDurationOrDefault("NATS_RECONNECT_WAIT", 2*time.Second),
	}
}

// Validate checks that required fields are present.
func (c *BaseConfig) Validate() error {
	if c.ServiceName == "" || c.ServiceName == "unknown" {
		return fmt.Errorf("config: SERVICE_NAME is required")
	}
	return nil
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func parseIntOrDefault(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return n
}

func parseDurationOrDefault(key string, defaultVal time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return defaultVal
	}
	return d
}
