// Package auth — OPA policy evaluation client.
// JSON is used here because OPA is an external third-party API.
// [traces-to: ALL]
package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// AuthzInput represents the input payload for OPA policy evaluation.
type AuthzInput struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"user_id"`
	Action   string `json:"action"`
	Resource string `json:"resource"`
	Scope    string `json:"scope"`
}

// OPAClient evaluates authorization policies against an OPA server.
type OPAClient struct {
	endpoint   string
	httpClient *http.Client
}

// OPAOption is a functional option for NewOPAClient.
type OPAOption func(*OPAClient)

// WithOPATimeout sets the HTTP timeout for OPA requests.
func WithOPATimeout(d time.Duration) OPAOption {
	return func(c *OPAClient) { c.httpClient.Timeout = d }
}

// NewOPAClient creates an OPA client for policy evaluation.
func NewOPAClient(endpoint string, opts ...OPAOption) *OPAClient {
	c := &OPAClient{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Authorize checks if actor has permission for action on resource.
// Returns true if allowed, false if denied, error on communication failure.
func (o *OPAClient) Authorize(ctx context.Context, input *AuthzInput) (bool, error) {
	body := map[string]interface{}{"input": input}
	jsonData, err := json.Marshal(body)
	if err != nil {
		return false, fmt.Errorf("opa: marshal input: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.endpoint, bytes.NewReader(jsonData))
	if err != nil {
		return false, fmt.Errorf("opa: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("opa: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("opa: unexpected status %d", resp.StatusCode)
	}

	var result struct {
		Result struct {
			Allow bool `json:"allow"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, fmt.Errorf("opa: decode response: %w", err)
	}

	return result.Result.Allow, nil
}
