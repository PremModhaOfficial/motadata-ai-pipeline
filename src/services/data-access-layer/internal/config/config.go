// Package config provides configuration for the data-access-layer.
// [traces-to: ALL]
package config

import (
	"os"

	pkgconfig "github.com/motadata/platform/pkg/config"
)

// Config holds DAL-specific configuration.
type Config struct {
	Base           *pkgconfig.BaseConfig
	DatabaseDSN    string
	DragonflyAddr  string
	MaxCrossJoinWorkers int
}

// Load reads configuration from environment variables.
func Load() *Config {
	base := pkgconfig.LoadBase()
	if base.ServiceName == "unknown" {
		base.ServiceName = "data-access-layer"
	}
	return &Config{
		Base:                base,
		DatabaseDSN:         envOrDefault("DATABASE_DSN", "postgres://postgres:postgres@postgres:5432/motadata_control?sslmode=disable"),
		DragonflyAddr:       envOrDefault("DRAGONFLY_ADDR", "dragonfly:6379"),
		MaxCrossJoinWorkers: 4,
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
