// Package http provides the HTTP routing and proxy infrastructure for the api-gateway.
//
// PROTECTED FILE — DO NOT OVERWRITE DURING IMPLEMENTATION PHASE.
// This file wires the route table to the generic proxy. The code-generator
// MUST NOT modify this file. To add routes, edit routes.go only.
//
// [traces-to: api-gateway]
package http

import (
	"fmt"
	"log/slog"
	"net/http"

	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/gateway/internal/adapters/auth"
)

// Router holds HTTP route handlers backed by the generic NATS proxy.
type Router struct {
	mux *http.ServeMux
}

// NewRouter creates a new HTTP router with local endpoints only (health, ready).
// Use NewProxyRouter to create a router with the full HTTP→NATS proxy.
func NewRouter() *Router {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	return &Router{mux: mux}
}

// NewProxyRouter creates a router that registers all routes from the route table
// and proxies them to NATS JetStream via the generic proxy.
//
// If natsClient is nil (e.g., NATS not available), it falls back to dev-mode handlers.
func NewProxyRouter(natsClient *natspkg.Client, logger *slog.Logger, devMode bool) *Router {
	router := NewRouter()
	jwtValidator := auth.NewJWTValidator()

	if natsClient == nil {
		logger.Warn("NATS client not available — registering dev-mode fallback handlers")
		router.registerDevFallbacks(logger)
		return router
	}

	proxy := NewProxy(natsClient, jwtValidator, logger, devMode)

	// Register all routes from the route table
	registered := 0
	for _, route := range Routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		router.mux.HandleFunc(pattern, proxy.Handle(route))
		registered++
	}

	logger.Info("proxy routes registered",
		"count", registered,
		"dev_mode", devMode,
	)

	// Also register dev-mode direct handlers as fallbacks for when
	// services are not yet running (they respond if NATS times out)
	if devMode {
		router.registerDevOverrides(logger)
	}

	return router
}

// registerDevFallbacks registers fallback handlers when NATS is completely unavailable.
func (r *Router) registerDevFallbacks(logger *slog.Logger) {
	// Dev sign-in works without NATS
	r.mux.HandleFunc("POST /v1/auth/sign-in", DevSignInHandler())
	r.mux.HandleFunc("POST /v1/auth/sign-out", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	r.mux.HandleFunc("GET /v1/users/me", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"id": "00000000-0000-0000-0000-000000000001", "email": "admin@motadata.dev",
				"first_name": "Dev", "last_name": "Admin", "status": "active",
				"tenant_id": "00000000-0000-0000-0000-000000000099",
			},
		})
	})
	r.mux.HandleFunc("GET /v1/account/settings", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"account_name": "Motadata Dev", "timezone": "UTC",
				"date_format": "MM/DD/YYYY", "language": "en",
			},
		})
	})
	logger.Info("dev fallback handlers registered (NATS unavailable)")
}

// registerDevOverrides registers dev-mode overrides that take priority.
// These handle the auth flow locally without NATS for faster dev iteration.
// NOTE: The proxy routes are registered first, so these won't conflict.
// The mux will match the most specific pattern.
func (r *Router) registerDevOverrides(_ *slog.Logger) {
	// In dev mode, we don't override proxy routes — the proxy will send to NATS,
	// and if the service responds, that's used. If NATS times out, the error
	// response is returned. For auth, the identity-service has its own dev mode.
}

// Handler returns the http.Handler.
func (r *Router) Handler() http.Handler {
	return r.mux
}
