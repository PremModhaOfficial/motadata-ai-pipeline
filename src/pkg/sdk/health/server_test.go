// [traces-to: sdk]
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleLiveness(t *testing.T) {
	hs := &HealthServer{}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	hs.handleLiveness(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body["status"] != "alive" {
		t.Errorf("status = %q, want alive", body["status"])
	}
}

func TestHandleReadiness_NoConnections(t *testing.T) {
	hs := &HealthServer{ready: true}

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	hs.handleReadiness(rec, req)

	// NATS is nil so should be unavailable.
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestHandleReadiness_NotReady(t *testing.T) {
	hs := &HealthServer{ready: false}

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	hs.handleReadiness(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

func TestSetReady(t *testing.T) {
	hs := &HealthServer{}
	hs.SetReady(true)
	if !hs.ready {
		t.Error("expected ready=true")
	}
	hs.SetReady(false)
	if hs.ready {
		t.Error("expected ready=false")
	}
}

func TestHealthServer_Shutdown(t *testing.T) {
	hs := &HealthServer{}
	if err := hs.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}
}

func TestMetricsServer_Shutdown(t *testing.T) {
	ms := &MetricsServer{}
	if err := ms.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}
}

func TestDefaultHealthConfig(t *testing.T) {
	cfg := defaultHealthConfig()
	if cfg.port != 8080 {
		t.Errorf("port = %d, want 8080", cfg.port)
	}
}

func TestWithPort(t *testing.T) {
	cfg := defaultHealthConfig()
	WithPort(9090)(cfg)
	if cfg.port != 9090 {
		t.Errorf("port = %d, want 9090", cfg.port)
	}
}
