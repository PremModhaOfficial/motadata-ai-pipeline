// [traces-to: ALL]
package observability

import (
	"context"
	"log/slog"
	"testing"
)

func TestInit_DevMode(t *testing.T) {
	// Dev mode should succeed even without OTel collector
	p, err := Init(context.Background(),
		WithServiceName("test-service"),
		WithServiceVersion("1.0.0"),
		WithEnvironment("dev"),
		WithDevMode(true),
	)
	if err != nil {
		t.Fatalf("Init() error: %v", err)
	}
	if p.Logger == nil {
		t.Error("Logger should not be nil")
	}
	if p.Tracer == nil {
		t.Error("Tracer should not be nil")
	}
	if p.Meter == nil {
		t.Error("Meter should not be nil")
	}

	// Shutdown should not error
	if err := p.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown() error: %v", err)
	}
}

func TestWithOptions(t *testing.T) {
	cfg := &initConfig{}
	WithServiceName("svc")(cfg)
	WithServiceVersion("2.0.0")(cfg)
	WithEnvironment("staging")(cfg)
	WithOTLPEndpoint("collector:4318")(cfg)
	WithLogLevel(slog.LevelDebug)(cfg)

	if cfg.serviceName != "svc" {
		t.Errorf("serviceName = %q, want %q", cfg.serviceName, "svc")
	}
	if cfg.serviceVersion != "2.0.0" {
		t.Errorf("serviceVersion = %q, want %q", cfg.serviceVersion, "2.0.0")
	}
	if cfg.environment != "staging" {
		t.Errorf("environment = %q, want %q", cfg.environment, "staging")
	}
	if cfg.otlpEndpoint != "collector:4318" {
		t.Errorf("otlpEndpoint = %q, want %q", cfg.otlpEndpoint, "collector:4318")
	}
	if cfg.logLevel != slog.LevelDebug {
		t.Errorf("logLevel = %v, want %v", cfg.logLevel, slog.LevelDebug)
	}
}

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name    string
		devMode bool
	}{
		{name: "dev mode", devMode: true},
		{name: "prod mode", devMode: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := newLogger(&initConfig{
				serviceName:    "test",
				serviceVersion: "1.0.0",
				devMode:        tt.devMode,
			})
			if logger == nil {
				t.Error("logger should not be nil")
			}
		})
	}
}

func TestProvider_ShutdownNil(t *testing.T) {
	p := &Provider{}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown() on empty provider should not error: %v", err)
	}
}
