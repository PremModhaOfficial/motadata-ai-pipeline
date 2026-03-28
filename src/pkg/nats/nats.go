// Package nats provides NATS connection helpers, subject builders, and context extraction.
// [traces-to: SDK]
package nats

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"

	apperrors "github.com/motadata/platform/pkg/errors"
)

// Header keys for NATS message metadata.
const (
	HeaderTenantID  = "X-Tenant-ID"
	HeaderUserID    = "X-User-ID"
	HeaderRequestID = "X-Request-ID"
	HeaderRoles     = "X-Roles"
)

// RequestContext holds metadata extracted from NATS message headers.
type RequestContext struct {
	TenantID  string
	UserID    string
	RequestID string
	Roles     []string
}

// Connect establishes a NATS connection and returns both the connection
// and the JetStream context for event publishing/subscribing.
func Connect(ctx context.Context, url string, opts ...nats.Option) (*nats.Conn, nats.JetStreamContext, error) {
	defaultOpts := []nats.Option{
		nats.Name("motadata-service"),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2 * time.Second),
		nats.PingInterval(20 * time.Second),
		nats.MaxPingsOutstanding(5),
	}
	allOpts := append(defaultOpts, opts...)

	nc, err := nats.Connect(url, allOpts...)
	if err != nil {
		return nil, nil, fmt.Errorf("nats connect: %w", err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, nil, fmt.Errorf("nats jetstream: %w", err)
	}

	return nc, js, nil
}

// EnsureStream creates or updates a JetStream stream (idempotent).
// Each service calls this on startup to ensure its event stream exists.
func EnsureStream(js nats.JetStreamContext, cfg *nats.StreamConfig) error {
	if cfg == nil {
		return fmt.Errorf("stream config is nil")
	}
	_, err := js.StreamInfo(cfg.Name)
	if err != nil {
		// Stream doesn't exist, create it.
		_, err = js.AddStream(cfg)
		if err != nil {
			return fmt.Errorf("add stream %s: %w", cfg.Name, err)
		}
		return nil
	}
	// Stream exists, update it.
	_, err = js.UpdateStream(cfg)
	if err != nil {
		return fmt.Errorf("update stream %s: %w", cfg.Name, err)
	}
	return nil
}

// Subject builds a tenant-scoped NATS subject.
// Format: tenant.{tenantID}.{service}.{entity}.{reqType}.{action}
func Subject(tenantID, service, entity, reqType, action string) string {
	return fmt.Sprintf("tenant.%s.%s.%s.%s.%s", tenantID, service, entity, reqType, action)
}

// ExtractContext extracts standard metadata from NATS message headers.
func ExtractContext(msg *nats.Msg) (*RequestContext, error) {
	if msg == nil {
		return nil, apperrors.WrapInternal(nil, "message is nil")
	}
	if msg.Header == nil {
		return nil, &apperrors.AppError{
			Code:    apperrors.ErrValidation.Code,
			Message: "message has no headers",
		}
	}

	tenantID := msg.Header.Get(HeaderTenantID)
	if tenantID == "" {
		return nil, &apperrors.AppError{
			Code:    apperrors.ErrUnauthorized.Code,
			Message: "X-Tenant-ID header is missing",
		}
	}

	rc := &RequestContext{
		TenantID:  tenantID,
		UserID:    msg.Header.Get(HeaderUserID),
		RequestID: msg.Header.Get(HeaderRequestID),
	}

	rolesStr := msg.Header.Get(HeaderRoles)
	if rolesStr != "" {
		rc.Roles = strings.Split(rolesStr, ",")
	}

	return rc, nil
}

// SetHeaders sets standard metadata headers on a NATS message.
func SetHeaders(msg *nats.Msg, rc *RequestContext) {
	if msg.Header == nil {
		msg.Header = nats.Header{}
	}
	if rc.TenantID != "" {
		msg.Header.Set(HeaderTenantID, rc.TenantID)
	}
	if rc.UserID != "" {
		msg.Header.Set(HeaderUserID, rc.UserID)
	}
	if rc.RequestID != "" {
		msg.Header.Set(HeaderRequestID, rc.RequestID)
	}
	if len(rc.Roles) > 0 {
		msg.Header.Set(HeaderRoles, strings.Join(rc.Roles, ","))
	}
}
