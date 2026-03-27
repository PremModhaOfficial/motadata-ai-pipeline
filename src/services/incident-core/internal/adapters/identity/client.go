// Package identity provides an RPC client to the identity-service for user/group lookups.
// [traces-to: scaffold]
package identity

import (
	"context"
	"encoding/json"
	"fmt"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
)

// UserInfo holds resolved user details from identity-service.
type UserInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Client is an RPC client for identity-service.
type Client struct {
	nats    *sdknats.NATSClient
	devMode bool
}

// NewClient creates a new identity-service RPC client.
// When devMode is true, it returns mock data without making RPC calls.
func NewClient(nats *sdknats.NATSClient, devMode bool) *Client {
	return &Client{nats: nats, devMode: devMode}
}

// GetUser retrieves user information by ID.
func (c *Client) GetUser(ctx context.Context, tenantID, userID string) (*UserInfo, error) {
	if c.devMode {
		return &UserInfo{
			ID:    userID,
			Name:  "Dev User",
			Email: "dev@example.com",
		}, nil
	}
	subject := sdknats.BuildRequestSubject(tenantID, "identity", "user", "get")
	payload, _ := json.Marshal(map[string]string{"user_id": userID})
	resp, err := c.nats.Request(ctx, subject, payload)
	if err != nil {
		return nil, fmt.Errorf("identity get user: %w", err)
	}
	var info UserInfo
	if err := json.Unmarshal(resp, &info); err != nil {
		return nil, fmt.Errorf("unmarshal user info: %w", err)
	}
	return &info, nil
}
