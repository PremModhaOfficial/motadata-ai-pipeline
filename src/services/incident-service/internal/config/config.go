// Package config provides configuration for the incident service.
// [traces-to: ALL]
package config

import pkgconfig "github.com/motadata/platform/pkg/config"

// Config holds incident-service-specific configuration.
type Config struct {
	Base        *pkgconfig.BaseConfig
	L1CacheSize int
}

// Load reads configuration from environment variables.
func Load() *Config {
	base := pkgconfig.LoadBase()
	if base.ServiceName == "unknown" {
		base.ServiceName = "incident-service"
	}
	return &Config{
		Base:        base,
		L1CacheSize: 64 * 1024 * 1024,
	}
}
