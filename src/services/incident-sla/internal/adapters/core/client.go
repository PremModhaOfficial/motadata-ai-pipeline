// Package core provides an RPC client to incident-core-service for incident lookups.
// [traces-to: scaffold]
package core

import (
	"context"
	"encoding/json"
	"fmt"

	sdknats "github.com/motadata/platform/pkg/sdk/nats"
)

// IncidentInfo holds resolved incident details from incident-core-service.
type IncidentInfo struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

// Client is an RPC client for incident-core-service.
type Client struct {
	nats    *sdknats.NATSClient
	devMode bool
}

// NewClient creates a new incident-core-service RPC client.
func NewClient(nats *sdknats.NATSClient, devMode bool) *Client {
	return &Client{nats: nats, devMode: devMode}
}

// GetIncident retrieves incident information by ID.
func (c *Client) GetIncident(ctx context.Context, tenantID, incidentID string) (*IncidentInfo, error) {
	if c.devMode {
		return &IncidentInfo{ID: incidentID, Status: "new", Priority: "p3"}, nil
	}
	subject := sdknats.BuildRequestSubject(tenantID, "incident-core", "incident", "get")
	payload, _ := json.Marshal(map[string]string{"id": incidentID})
	resp, err := c.nats.Request(ctx, subject, payload)
	if err != nil {
		return nil, fmt.Errorf("core get incident: %w", err)
	}
	var info IncidentInfo
	if err := json.Unmarshal(resp, &info); err != nil {
		return nil, fmt.Errorf("unmarshal incident info: %w", err)
	}
	return &info, nil
}
