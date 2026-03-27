// Package auth provides authorization evaluation via OPA policies
// through the permission-service RPC.
// [traces-to: sdk]
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	sdkerrors "github.com/motadata/platform/pkg/sdk/errors"
	sdknats "github.com/motadata/platform/pkg/sdk/nats"
	"github.com/motadata/platform/pkg/sdk/tenant"
)

// Authorizer evaluates OPA policies via permission-service RPC.
type Authorizer struct {
	nats    *sdknats.NATSClient
	devMode bool
}

// AuthorizerOption configures the Authorizer.
type AuthorizerOption func(*Authorizer)

// WithDevMode enables dev-mode bypass for authorization.
func WithDevMode(enabled bool) AuthorizerOption {
	return func(a *Authorizer) {
		a.devMode = enabled
	}
}

// NewAuthorizer creates an Authorizer that sends ABAC evaluation requests
// to the permission-service via NATS RPC.
func NewAuthorizer(nats *sdknats.NATSClient, opts ...AuthorizerOption) *Authorizer {
	a := &Authorizer{
		nats:    nats,
		devMode: os.Getenv("AUTH_MODE") == "dev",
	}
	for _, o := range opts {
		o(a)
	}
	return a
}

// EvaluateRequest is the payload sent to permission-service.
type EvaluateRequest struct {
	Resource   string         `json:"resource"`
	Action     string         `json:"action"`
	SubjectID  string         `json:"subject_id"`
	Roles      []string       `json:"roles"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

// EvaluateResponse is the payload returned by permission-service.
type EvaluateResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

// Evaluate sends an ABAC evaluation request to permission-service.
// Subject: tenant.{tid}.permission.policy.request.evaluate.
// In dev mode, always returns true.
func (a *Authorizer) Evaluate(ctx context.Context, tc tenant.TenantContext, resource string, action string, attrs map[string]any) (bool, error) {
	if a.devMode {
		slog.Debug("auth dev-mode: allowing all requests",
			"tenant_id", tc.TenantID,
			"resource", resource,
			"action", action,
		)
		return true, nil
	}

	req := EvaluateRequest{
		Resource:   resource,
		Action:     action,
		SubjectID:  tc.UserID,
		Roles:      tc.Roles,
		Attributes: attrs,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return false, fmt.Errorf("marshal evaluate request: %w", err)
	}

	subject := sdknats.BuildRequestSubject(tc.TenantID, "permission", "policy", "evaluate")
	resp, err := a.nats.Request(ctx, subject, data)
	if err != nil {
		return false, fmt.Errorf("permission evaluate RPC: %w", err)
	}

	var evalResp EvaluateResponse
	if err := json.Unmarshal(resp, &evalResp); err != nil {
		return false, fmt.Errorf("unmarshal evaluate response: %w", err)
	}

	if !evalResp.Allowed {
		return false, sdkerrors.Wrap(sdkerrors.ErrForbidden, "FORBIDDEN",
			fmt.Sprintf("access denied: %s", evalResp.Reason))
	}

	return true, nil
}

// IsDevMode returns whether the authorizer is in dev-mode.
func (a *Authorizer) IsDevMode() bool {
	return a.devMode
}
