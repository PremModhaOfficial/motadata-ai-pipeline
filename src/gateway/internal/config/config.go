// Package config defines the configuration for api-gateway.
// [traces-to: api-gateway]
package config

// Config holds all configuration for the api-gateway.
type Config struct {
	ServiceName  string `json:"service_name"`
	HTTPPort     int    `json:"http_port"`
	NATSUrl      string `json:"nats_url"`
	StreamName   string `json:"stream_name"`
	OTelEndpoint string `json:"otel_endpoint"`
}

// DefaultConfig returns the default configuration for api-gateway.
func DefaultConfig() *Config {
	return &Config{
		ServiceName:  "api-gateway",
		HTTPPort:     8080,
		NATSUrl:      "nats://localhost:4222",
		StreamName:   "API_GATEWAY",
		OTelEndpoint: "localhost:4317",
	}
}
