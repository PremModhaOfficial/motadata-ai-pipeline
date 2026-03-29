// Package http provides the HTTP routing and proxy infrastructure for the api-gateway.
//
// PROTECTED FILE — DO NOT OVERWRITE DURING IMPLEMENTATION PHASE.
// This file implements the generic HTTP→NATS proxy. The code-generator
// MUST NOT modify this file. It works entirely from the route table in routes.go.
//
// [traces-to: api-gateway]
package http

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	gonats "github.com/nats-io/nats.go"
	"github.com/vmihailenco/msgpack/v5"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/gateway/internal/adapters/auth"
	"github.com/motadata/platform/pkg/tenant"
)

// Proxy translates HTTP requests into NATS JetStream messages and returns replies.
type Proxy struct {
	natsClient   *natspkg.Client
	jwtValidator *auth.JWTValidator
	logger       *slog.Logger
	devMode      bool
}

// NewProxy creates a new HTTP→NATS proxy.
func NewProxy(natsClient *natspkg.Client, jwtValidator *auth.JWTValidator, logger *slog.Logger, devMode bool) *Proxy {
	return &Proxy{
		natsClient:   natsClient,
		jwtValidator: jwtValidator,
		logger:       logger,
		devMode:      devMode,
	}
}

// Handle returns an http.HandlerFunc that proxies the request to NATS.
func (p *Proxy) Handle(route Route) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		correlationID := uuid.New().String()

		// 1. Authenticate (skip for public endpoints)
		var tenantID, userID string
		if !route.IsPublic {
			claims, err := p.authenticate(r)
			if err != nil {
				p.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
				return
			}
			tenantID = claims.TenantID
			userID = claims.Sub
		} else {
			// Public endpoints: use default dev tenant or extract from body
			tenantID = p.resolvePublicTenantID(r)
			userID = "anonymous"
		}

		// 2. Read request body
		var body []byte
		if r.Body != nil {
			var err error
			body, err = io.ReadAll(r.Body)
			if err != nil {
				p.writeError(w, http.StatusBadRequest, "INVALID_BODY", "failed to read request body")
				return
			}
			defer r.Body.Close()
		}

		// 3. Build NATS subject from template
		subject := p.buildSubject(route.SubjectTemplate, tenantID, r)

		// 4. Build request envelope with path params and query params
		envelope := p.buildEnvelope(r, body)

		// 5. Build context with tenant info for NATS header injection
		tc := &tenant.TenantContext{
			TenantID:  tenantID,
			ActorID:   userID,
			RequestID: correlationID,
		}
		natsCtx := tenant.WithTenant(ctx, tc)

		p.logger.Info("proxy request",
			"correlation_id", correlationID,
			"method", r.Method,
			"path", r.URL.Path,
			"subject", subject,
			"target", route.TargetService,
			"tenant_id", tenantID,
		)

		// 6. Send request via Core NATS Request (synchronous RPC) and wait for reply
		reply, err := p.natsClient.Request(natsCtx, subject, envelope, route.Timeout)
		if err != nil {
			p.logger.Error("nats request failed",
				"correlation_id", correlationID,
				"subject", subject,
				"error", err,
			)
			p.writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE",
				fmt.Sprintf("service %s did not respond within %s", route.TargetService, route.Timeout))
			return
		}

		// 7. Process NATS reply and return HTTP response
		w.Header().Set("X-Correlation-Id", correlationID)
		w.Header().Set("Content-Type", "application/x-msgpack")

		// Check for error status in reply headers
		if reply.Header.Get("Nats-Status") == "error" {
			p.handleErrorReply(w, reply)
			return
		}

		// Success
		if route.SuccessStatus == 204 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(route.SuccessStatus)
		w.Write(reply.Data)
	}
}

// authenticate validates the JWT token from the Authorization header.
func (p *Proxy) authenticate(r *http.Request) (*auth.Claims, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, fmt.Errorf("missing Authorization header")
	}
	return p.jwtValidator.ValidateToken(r.Context(), authHeader)
}

// resolvePublicTenantID resolves the tenant ID for public endpoints.
// In dev mode, uses the dev tenant. In production, would resolve from subdomain or body.
func (p *Proxy) resolvePublicTenantID(r *http.Request) string {
	// Check X-Tenant-Id header first (for API clients)
	if tid := r.Header.Get("X-Tenant-Id"); tid != "" {
		return tid
	}
	// Dev mode default
	if p.devMode {
		return "00000000-0000-0000-0000-000000000099"
	}
	// Production: resolve from subdomain
	host := r.Host
	parts := strings.SplitN(host, ".", 2)
	if len(parts) >= 2 {
		return parts[0] // subdomain as tenant identifier
	}
	return "default"
}

// buildSubject replaces template placeholders with actual values.
func (p *Proxy) buildSubject(template, tenantID string, r *http.Request) string {
	subject := strings.ReplaceAll(template, "{tenant_id}", tenantID)

	// Replace path parameter placeholders using Go 1.22+ PathValue
	subject = strings.ReplaceAll(subject, "{userId}", r.PathValue("userId"))
	subject = strings.ReplaceAll(subject, "{roleId}", r.PathValue("roleId"))
	subject = strings.ReplaceAll(subject, "{groupId}", r.PathValue("groupId"))
	subject = strings.ReplaceAll(subject, "{locationId}", r.PathValue("locationId"))
	subject = strings.ReplaceAll(subject, "{departmentId}", r.PathValue("departmentId"))
	subject = strings.ReplaceAll(subject, "{templateId}", r.PathValue("templateId"))
	subject = strings.ReplaceAll(subject, "{tenantId}", r.PathValue("tenantId"))
	subject = strings.ReplaceAll(subject, "{incidentId}", r.PathValue("incidentId"))
	subject = strings.ReplaceAll(subject, "{categoryId}", r.PathValue("categoryId"))
	subject = strings.ReplaceAll(subject, "{fieldId}", r.PathValue("fieldId"))
	subject = strings.ReplaceAll(subject, "{slaTargetId}", r.PathValue("slaTargetId"))
	subject = strings.ReplaceAll(subject, "{ruleId}", r.PathValue("ruleId"))
	subject = strings.ReplaceAll(subject, "{scheduleId}", r.PathValue("scheduleId"))
	subject = strings.ReplaceAll(subject, "{worklogId}", r.PathValue("worklogId"))
	subject = strings.ReplaceAll(subject, "{taskId}", r.PathValue("taskId"))

	return subject
}

// buildEnvelope wraps the request body with metadata for the receiving service.
// All NATS payloads MUST use MsgPack — JSON is forbidden for inter-service communication.
type requestEnvelope struct {
	Body        []byte            `msgpack:"body,omitempty"`
	PathParams  map[string]string `msgpack:"path_params,omitempty"`
	QueryParams map[string]string `msgpack:"query_params,omitempty"`
}

func (p *Proxy) buildEnvelope(r *http.Request, body []byte) []byte {
	env := requestEnvelope{}
	if len(body) > 0 {
		env.Body = body
	}

	// Extract path params
	params := map[string]string{}
	for _, name := range []string{"userId", "roleId", "groupId", "locationId", "departmentId", "templateId", "tenantId", "incidentId", "categoryId", "fieldId", "slaTargetId", "ruleId", "scheduleId", "worklogId", "taskId"} {
		if v := r.PathValue(name); v != "" {
			params[name] = v
		}
	}
	if len(params) > 0 {
		env.PathParams = params
	}

	// Extract query params
	qp := map[string]string{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			qp[k] = v[0]
		}
	}
	if len(qp) > 0 {
		env.QueryParams = qp
	}

	data, _ := msgpack.Marshal(env)
	return data
}

// handleErrorReply maps NATS error replies to HTTP error responses.
func (p *Proxy) handleErrorReply(w http.ResponseWriter, reply *gonats.Msg) {
	// Try to parse the MsgPack error response to extract status code
	var errResp struct {
		Success bool `msgpack:"success"`
		Error   struct {
			Code    string `msgpack:"code"`
			Message string `msgpack:"message"`
		} `msgpack:"error"`
	}
	if err := msgpack.Unmarshal(reply.Data, &errResp); err == nil && errResp.Error.Code != "" {
		status := mapErrorCodeToHTTP(errResp.Error.Code)
		w.WriteHeader(status)
		w.Write(reply.Data)
		return
	}

	// Fallback: return raw error data with 500
	w.WriteHeader(http.StatusInternalServerError)
	w.Write(reply.Data)
}

// mapErrorCodeToHTTP maps service error codes to HTTP status codes.
func mapErrorCodeToHTTP(code string) int {
	switch code {
	case "INVALID_CREDENTIALS", "SESSION_EXPIRED", "UNAUTHORIZED":
		return http.StatusUnauthorized
	case "PERMISSION_DENIED":
		return http.StatusForbidden
	case "USER_NOT_FOUND", "ROLE_NOT_FOUND", "GROUP_NOT_FOUND", "LOCATION_NOT_FOUND",
		"DEPARTMENT_NOT_FOUND", "TEMPLATE_NOT_FOUND", "TENANT_NOT_FOUND", "NOT_FOUND":
		return http.StatusNotFound
	case "EMAIL_ALREADY_EXISTS", "TENANT_SUBDOMAIN_EXISTS", "TEMPLATE_EVENT_TYPE_EXISTS", "CONFLICT":
		return http.StatusConflict
	case "SEED_ROLE_CANNOT_BE_DELETED", "LOCATION_HAS_ASSIGNED_USERS",
		"DEPARTMENT_HAS_ASSIGNED_USERS", "SMTP_NOT_CONFIGURED", "BAD_REQUEST":
		return http.StatusBadRequest
	case "RESET_TOKEN_INVALID", "VALIDATION_FAILED":
		return http.StatusUnprocessableEntity
	case "RATE_LIMIT_EXCEEDED":
		return http.StatusTooManyRequests
	case "SERVICE_UNAVAILABLE":
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// writeError writes a standardized error response.
func (p *Proxy) writeError(w http.ResponseWriter, status int, code, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error": map[string]interface{}{
			"code":    code,
			"message": detail,
		},
	})
}

// DevFallbackHandler returns a handler that responds with dev-mode defaults
// when NATS is not available (e.g., services haven't started yet).
func DevFallbackHandler(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Warn("nats unavailable, using dev fallback",
			"method", r.Method,
			"path", r.URL.Path,
		)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error": map[string]interface{}{
				"code":    "SERVICE_UNAVAILABLE",
				"message": "backend service not available (dev mode — service may not be running)",
			},
		})
	}
}

// writeJSON writes a JSON response (used by local endpoints like /health).
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// DevSignInHandler handles sign-in in dev mode without NATS.
// This is kept as a fallback when services haven't started yet.
func DevSignInHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.Email == "" || req.Password == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error":   map[string]string{"code": "BAD_REQUEST", "message": "email and password are required"},
			})
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"session_token": "dev-session-" + uuid.New().String(),
				"user_id":       "00000000-0000-0000-0000-000000000001",
				"email":         req.Email,
				"tenant_id":     "00000000-0000-0000-0000-000000000099",
				"expires_at":    time.Now().Add(24 * time.Hour).Format(time.RFC3339),
			},
		})
	}
}
