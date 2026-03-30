// Package config provides configuration for the tenant service.
// [traces-to: ALL]
package config

import pkgconfig "github.com/motadata/platform/pkg/config"

// Config holds tenant-service-specific configuration.
type Config struct {
	Base *pkgconfig.BaseConfig
}

// Load reads configuration from environment variables.
func Load() *Config {
	base := pkgconfig.LoadBase()
	if base.ServiceName == "unknown" {
		base.ServiceName = "tenant-service"
	}
	return &Config{Base: base}
}
