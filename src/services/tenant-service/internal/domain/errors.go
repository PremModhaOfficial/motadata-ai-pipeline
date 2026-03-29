// Package domain provides domain-specific errors for the tenant service.
// [traces-to: ALL]
package domain

import "github.com/motadata/platform/pkg/errors"

// Domain-specific sentinel errors.
var (
	ErrTenantNotFound       = errors.New("TENANT_NOT_FOUND", "tenant not found")
	ErrSubdomainExists      = errors.New("TENANT_SUBDOMAIN_EXISTS", "subdomain already in use")
	ErrTenantAlreadySuspended = errors.New("TENANT_ALREADY_SUSPENDED", "tenant is already suspended")
)
