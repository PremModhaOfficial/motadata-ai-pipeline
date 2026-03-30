// Package config provides configuration for the SLA service.
// [traces-to: ALL]
package config

import pkgconfig "github.com/motadata/platform/pkg/config"

// Config holds sla-service-specific configuration.
type Config struct {
	Base        *pkgconfig.BaseConfig
	L1CacheSize int
}

// Load reads configuration from environment variables.
func Load() *Config {
	base := pkgconfig.LoadBase()
	if base.ServiceName == "unknown" {
		base.ServiceName = "sla-service"
	}
	return &Config{Base: base, L1CacheSize: 32 * 1024 * 1024}
}
