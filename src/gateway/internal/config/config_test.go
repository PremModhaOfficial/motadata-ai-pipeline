// Package config provides tests for api-gateway configuration.
// [traces-to: api-gateway]
package config

import (
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name     string
		got      interface{}
		expected interface{}
	}{
		{"ServiceName", cfg.ServiceName, "api-gateway"},
		{"HTTPPort", cfg.HTTPPort, 8080},
		{"NATSUrl", cfg.NATSUrl, "nats://localhost:4222"},
		{"StreamName", cfg.StreamName, "API_GATEWAY"},
		{"OTelEndpoint", cfg.OTelEndpoint, "localhost:4317"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("got %v, want %v", tt.got, tt.expected)
			}
		})
	}
}
