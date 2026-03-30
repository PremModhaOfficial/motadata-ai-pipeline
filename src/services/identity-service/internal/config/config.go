// Package config provides configuration for the identity service.
// [traces-to: ALL]
package config

import (
	"os"

	pkgconfig "github.com/motadata/platform/pkg/config"
)

// Config holds identity-service-specific configuration.
type Config struct {
	Base            *pkgconfig.BaseConfig
	CognitoJWKSURL string
	CognitoIssuer  string
	OPAEndpoint    string
	L1CacheSize    int
}

// Load reads configuration from environment variables.
func Load() *Config {
	base := pkgconfig.LoadBase()
	if base.ServiceName == "unknown" {
		base.ServiceName = "identity-service"
	}

	return &Config{
		Base:            base,
		CognitoJWKSURL: os.Getenv("COGNITO_JWKS_URL"),
		CognitoIssuer:  os.Getenv("COGNITO_ISSUER"),
		OPAEndpoint:    envOrDefault("OPA_ENDPOINT", "http://opa:8181"),
		L1CacheSize:    64 * 1024 * 1024, // 64 MB
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
