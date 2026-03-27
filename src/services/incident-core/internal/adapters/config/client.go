// Package config provides an RPC client to incident-config-service for field/category lookups.
// [traces-to: scaffold]
package config

import (
	"context"
	"encoding/json"
	"fmt"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
)

// CategoryInfo holds resolved category details.
type CategoryInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// Client is an RPC client for incident-config-service.
type Client struct {
	nats    *sdknats.NATSClient
	devMode bool
}

// NewClient creates a new incident-config-service RPC client.
func NewClient(nats *sdknats.NATSClient, devMode bool) *Client {
	return &Client{nats: nats, devMode: devMode}
}

// GetCategory retrieves category information by ID.
func (c *Client) GetCategory(ctx context.Context, tenantID, categoryID string) (*CategoryInfo, error) {
	if c.devMode {
		return &CategoryInfo{
			ID:   categoryID,
			Name: "Dev Category",
			Path: "/" + categoryID,
		}, nil
	}
	subject := sdknats.BuildRequestSubject(tenantID, "incident-config", "category", "get")
	payload, _ := json.Marshal(map[string]string{"id": categoryID})
	resp, err := c.nats.Request(ctx, subject, payload)
	if err != nil {
		return nil, fmt.Errorf("config get category: %w", err)
	}
	var info CategoryInfo
	if err := json.Unmarshal(resp, &info); err != nil {
		return nil, fmt.Errorf("unmarshal category info: %w", err)
	}
	return &info, nil
}
