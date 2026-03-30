// [traces-to: ALL]
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewServer(t *testing.T) {
	s := NewServer("8081")
	if s == nil {
		t.Fatal("NewServer returned nil")
	}
	if s.port != "8081" {
		t.Errorf("port = %q, want 8081", s.port)
	}
}

func TestAddCheck(t *testing.T) {
	s := NewServer("8081")
	s.AddCheck("test", func(_ context.Context) error { return nil })
	if len(s.checks) != 1 {
		t.Errorf("checks count = %d, want 1", len(s.checks))
	}
}

func TestHandleLiveness(t *testing.T) {
	s := NewServer("8081")
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	s.handleLiveness(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "alive" {
		t.Errorf("status = %q, want alive", resp["status"])
	}
}

func TestHandleReadiness_AllOK(t *testing.T) {
	s := NewServer("8081")
	s.AddCheck("nats", func(_ context.Context) error { return nil })
	s.AddCheck("cache", func(_ context.Context) error { return nil })

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	s.handleReadiness(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "ready" {
		t.Errorf("status = %v, want ready", resp["status"])
	}
}

func TestHandleReadiness_WithFailure(t *testing.T) {
	s := NewServer("8081")
	s.AddCheck("nats", func(_ context.Context) error { return fmt.Errorf("connection lost") })
	s.AddCheck("cache", func(_ context.Context) error { return nil })

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	s.handleReadiness(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "not_ready" {
		t.Errorf("status = %v, want not_ready", resp["status"])
	}
}

func TestHandleReadiness_NoChecks(t *testing.T) {
	s := NewServer("8081")
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	s.handleReadiness(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 (no checks means ready)", w.Code)
	}
}
