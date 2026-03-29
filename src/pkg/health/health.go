// Package health provides liveness and readiness HTTP probe endpoints
// for Kubernetes health checks. Runs on a separate port from the main service.
// [traces-to: ALL]
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// CheckFunc is a health check function that returns nil if healthy.
type CheckFunc func(ctx context.Context) error

// Server provides liveness and readiness HTTP endpoints.
type Server struct {
	port   string
	checks map[string]CheckFunc
	mu     sync.RWMutex
	server *http.Server
}

// NewServer creates a new health check server on the given port.
func NewServer(port string) *Server {
	return &Server{
		port:   port,
		checks: make(map[string]CheckFunc),
	}
}

// AddCheck registers a named health check.
func (s *Server) AddCheck(name string, check CheckFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks[name] = check
}

// Start begins serving /healthz (liveness) and /readyz (readiness) endpoints.
// Blocks until ctx is cancelled, then gracefully shuts down.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleLiveness)
	mux.HandleFunc("GET /readyz", s.handleReadiness)

	s.server = &http.Server{
		Addr:         fmt.Sprintf(":%s", s.port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.server.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

// handleLiveness returns 200 if the process is alive.
func (s *Server) handleLiveness(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
}

// handleReadiness runs all registered checks and returns 200 if all pass.
func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	results := make(map[string]string, len(s.checks))
	allOK := true

	for name, check := range s.checks {
		if err := check(r.Context()); err != nil {
			results[name] = err.Error()
			allOK = false
		} else {
			results[name] = "ok"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if allOK {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": boolToStatus(allOK),
		"checks": results,
	})
}

func boolToStatus(ok bool) string {
	if ok {
		return "ready"
	}
	return "not_ready"
}
