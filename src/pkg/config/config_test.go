// [traces-to: ALL]
package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadBase_Defaults(t *testing.T) {
	// Clear env to test defaults
	os.Unsetenv("SERVICE_NAME")
	os.Unsetenv("SERVICE_VERSION")
	os.Unsetenv("ENVIRONMENT")
	os.Unsetenv("NATS_URL")
	os.Unsetenv("AUTH_MODE")

	cfg := LoadBase()
	if cfg.ServiceName != "unknown" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "unknown")
	}
	if cfg.ServiceVersion != "0.0.0" {
		t.Errorf("ServiceVersion = %q, want %q", cfg.ServiceVersion, "0.0.0")
	}
	if cfg.Environment != "dev" {
		t.Errorf("Environment = %q, want %q", cfg.Environment, "dev")
	}
	if cfg.NATSURL != "nats://nats:4222" {
		t.Errorf("NATSURL = %q, want %q", cfg.NATSURL, "nats://nats:4222")
	}
	if !cfg.DevMode {
		t.Error("DevMode should be true when Environment=dev")
	}
	if cfg.ShutdownTimeout != 15*time.Second {
		t.Errorf("ShutdownTimeout = %v, want %v", cfg.ShutdownTimeout, 15*time.Second)
	}
}

func TestLoadBase_CustomEnv(t *testing.T) {
	t.Setenv("SERVICE_NAME", "test-svc")
	t.Setenv("SERVICE_VERSION", "1.2.3")
	t.Setenv("ENVIRONMENT", "production")
	t.Setenv("NATS_URL", "nats://custom:4222")
	t.Setenv("AUTH_MODE", "")

	cfg := LoadBase()
	if cfg.ServiceName != "test-svc" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "test-svc")
	}
	if cfg.DevMode {
		t.Error("DevMode should be false in production")
	}
}

func TestLoadBase_AuthModeDevOverride(t *testing.T) {
	t.Setenv("ENVIRONMENT", "production")
	t.Setenv("AUTH_MODE", "dev")

	cfg := LoadBase()
	if !cfg.DevMode {
		t.Error("DevMode should be true when AUTH_MODE=dev")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *BaseConfig
		wantErr bool
	}{
		{
			name:    "valid config",
			cfg:     &BaseConfig{ServiceName: "my-service"},
			wantErr: false,
		},
		{
			name:    "empty service name",
			cfg:     &BaseConfig{ServiceName: ""},
			wantErr: true,
		},
		{
			name:    "unknown service name",
			cfg:     &BaseConfig{ServiceName: "unknown"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadNATS_Defaults(t *testing.T) {
	os.Unsetenv("NATS_URL")
	os.Unsetenv("NATS_MAX_RECONNECTS")
	os.Unsetenv("NATS_RECONNECT_WAIT")

	cfg := LoadNATS()
	if cfg.URL != "nats://nats:4222" {
		t.Errorf("URL = %q, want default", cfg.URL)
	}
	if cfg.MaxReconnects != 60 {
		t.Errorf("MaxReconnects = %d, want 60", cfg.MaxReconnects)
	}
	if cfg.ReconnectWait != 2*time.Second {
		t.Errorf("ReconnectWait = %v, want 2s", cfg.ReconnectWait)
	}
}
