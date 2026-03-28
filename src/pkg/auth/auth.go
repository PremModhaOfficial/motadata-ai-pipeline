// Package auth provides OPA-based authorization and JWT validation for services.
// [traces-to: SDK]
package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	apperrors "github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
)

// Authorizer evaluates OPA policies for authorization decisions.
type Authorizer struct {
	opaURL string
	client *http.Client
}

// NewAuthorizer creates an authorizer that connects to the given OPA endpoint.
func NewAuthorizer(opaURL string) *Authorizer {
	return &Authorizer{
		opaURL: opaURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// opaInput is the payload sent to OPA for policy evaluation.
type opaInput struct {
	Input struct {
		TenantID string   `json:"tenant_id"`
		UserID   string   `json:"user_id"`
		Roles    []string `json:"roles"`
		Resource string   `json:"resource"`
		Action   string   `json:"action"`
	} `json:"input"`
}

// opaResult is the response from OPA.
type opaResult struct {
	Result struct {
		Allow bool `json:"allow"`
	} `json:"result"`
}

// Authorize checks if the action is allowed for the given request context.
func (a *Authorizer) Authorize(ctx context.Context, rc *natspkg.RequestContext, resource, action string) error {
	if rc == nil {
		return &apperrors.AppError{
			Code:    apperrors.ErrUnauthorized.Code,
			Message: "request context is nil",
		}
	}

	input := opaInput{}
	input.Input.TenantID = rc.TenantID
	input.Input.UserID = rc.UserID
	input.Input.Roles = rc.Roles
	input.Input.Resource = resource
	input.Input.Action = action

	body, err := json.Marshal(input)
	if err != nil {
		return apperrors.WrapInternal(err, "marshal opa input")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.opaURL+"/v1/data/authz/allow", bytes.NewReader(body))
	if err != nil {
		return apperrors.WrapInternal(err, "create opa request")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return apperrors.WrapInternal(err, "opa request failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return apperrors.WrapInternal(
			fmt.Errorf("opa returned status %d", resp.StatusCode),
			"opa request failed",
		)
	}

	var result opaResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return apperrors.WrapInternal(err, "decode opa response")
	}

	if !result.Result.Allow {
		return &apperrors.AppError{
			Code:    apperrors.ErrForbidden.Code,
			Message: fmt.Sprintf("access denied: %s %s", action, resource),
		}
	}

	return nil
}
