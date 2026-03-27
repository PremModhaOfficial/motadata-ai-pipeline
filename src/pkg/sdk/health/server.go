// Package health provides HTTP health check and metrics servers
// for Kubernetes liveness/readiness probes and Prometheus scraping.
// This is the ONLY HTTP server in a service -- used for k8s probes only.
// [traces-to: sdk]
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
)

// HealthServer exposes /healthz and /readyz on the specified port.
// /healthz: always 200 (liveness). /readyz: checks NATS + PG connectivity.
type HealthServer struct {
	server *http.Server
	nats   *sdknats.NATSClient
	pool   *pgxpool.Pool
	mu     sync.RWMutex
	ready  bool
}

// HealthOption configures the HealthServer.
type HealthOption func(*healthConfig)

type healthConfig struct {
	port int
}

func defaultHealthConfig() *healthConfig {
	return &healthConfig{port: 8080}
}

// WithPort sets the port for the health server.
func WithPort(port int) HealthOption {
	return func(c *healthConfig) {
		c.port = port
	}
}

// NewHealthServer creates and starts the HTTP health server.
func NewHealthServer(nats *sdknats.NATSClient, pool *pgxpool.Pool, opts ...HealthOption) *HealthServer {
	cfg := defaultHealthConfig()
	for _, o := range opts {
		o(cfg)
	}

	hs := &HealthServer{
		nats:  nats,
		pool:  pool,
		ready: true,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", hs.handleLiveness)
	mux.HandleFunc("/readyz", hs.handleReadiness)

	hs.server = &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("health server starting", "port", cfg.port)
		if err := hs.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("health server error", "error", err)
		}
	}()

	return hs
}

// SetReady controls the readiness state.
func (h *HealthServer) SetReady(ready bool) {
	h.mu.Lock()
	h.ready = ready
	h.mu.Unlock()
}

// Shutdown gracefully stops the health server.
func (h *HealthServer) Shutdown(ctx context.Context) error {
	if h.server == nil {
		return nil
	}
	return h.server.Shutdown(ctx)
}

func (h *HealthServer) handleLiveness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
}

func (h *HealthServer) handleReadiness(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	ready := h.ready
	h.mu.RUnlock()

	checks := map[string]string{}
	status := http.StatusOK

	// Check NATS connectivity.
	if h.nats != nil && h.nats.IsConnected() {
		checks["nats"] = "connected"
	} else {
		checks["nats"] = "disconnected"
		status = http.StatusServiceUnavailable
	}

	// Check PG connectivity.
	if h.pool != nil {
		if err := h.pool.Ping(r.Context()); err != nil {
			checks["postgres"] = fmt.Sprintf("error: %v", err)
			status = http.StatusServiceUnavailable
		} else {
			checks["postgres"] = "connected"
		}
	}

	if !ready {
		status = http.StatusServiceUnavailable
		checks["ready"] = "false"
	} else {
		checks["ready"] = "true"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(checks)
}

// MetricsServer exposes /metrics on the specified port for Prometheus scraping.
type MetricsServer struct {
	server *http.Server
}

// MetricsOption configures the MetricsServer.
type MetricsOption func(*metricsConfig)

type metricsConfig struct {
	port int
}

// WithMetricsPort sets the port for the metrics server.
func WithMetricsPort(port int) MetricsOption {
	return func(c *metricsConfig) {
		c.port = port
	}
}

// NewMetricsServer starts the metrics server for Prometheus scraping.
func NewMetricsServer(opts ...MetricsOption) *MetricsServer {
	cfg := &metricsConfig{port: 8081}
	for _, o := range opts {
		o(cfg)
	}

	mux := http.NewServeMux()
	// Prometheus handler will be registered here when OTel metrics are configured.
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("# Prometheus metrics endpoint\n"))
	})

	ms := &MetricsServer{
		server: &http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.port),
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		},
	}

	go func() {
		slog.Info("metrics server starting", "port", cfg.port)
		if err := ms.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("metrics server error", "error", err)
		}
	}()

	return ms
}

// Shutdown gracefully stops the metrics server.
func (m *MetricsServer) Shutdown(ctx context.Context) error {
	if m.server == nil {
		return nil
	}
	return m.server.Shutdown(ctx)
}
