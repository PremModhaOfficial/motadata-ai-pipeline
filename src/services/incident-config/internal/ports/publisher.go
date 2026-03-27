// Package ports defines the event publisher interface for incident-config-service.
// [traces-to: scaffold]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// EventPublisher defines the interface for publishing domain events.
type EventPublisher interface {
	PublishCategoryCreated(ctx context.Context, tenantID string, cat *domain.Category) error
	PublishCategoryUpdated(ctx context.Context, tenantID string, cat *domain.Category) error
	PublishCustomFieldCreated(ctx context.Context, tenantID string, field *domain.CustomField) error
	PublishCustomFieldUpdated(ctx context.Context, tenantID string, field *domain.CustomField) error
}
