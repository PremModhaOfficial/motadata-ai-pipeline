// Package config provides configuration for the notification service.
// [traces-to: ALL]
package config

import pkgconfig "github.com/motadata/platform/pkg/config"

// Config holds notification-service-specific configuration.
type Config struct {
	Base *pkgconfig.BaseConfig
}

// Load reads configuration from environment variables.
func Load() *Config {
	base := pkgconfig.LoadBase()
	if base.ServiceName == "unknown" {
		base.ServiceName = "notification-service"
	}
	return &Config{Base: base}
}
