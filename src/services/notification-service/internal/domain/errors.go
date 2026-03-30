// Package domain provides domain-specific errors for the notification service.
// [traces-to: ALL]
package domain

import "github.com/motadata/platform/pkg/errors"

// Domain-specific sentinel errors.
var (
	ErrSMTPNotConfigured  = errors.New("SMTP_NOT_CONFIGURED", "SMTP is not configured for this tenant")
	ErrTemplateNotFound   = errors.New("TEMPLATE_NOT_FOUND", "email template not found")
	ErrTemplateExists     = errors.New("TEMPLATE_EVENT_TYPE_EXISTS", "template for this event type already exists")
	ErrDeliveryFailed     = errors.New("DELIVERY_FAILED", "email delivery failed")
)
