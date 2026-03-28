// Package ports defines event publishing interfaces for incident-config.
// [traces-to: US-INC-02.1.01, US-INC-03.1.01]
package ports

import (
	"context"

	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// ConfigPublisher publishes domain events via NATS JetStream.
type ConfigPublisher interface {
	PublishCategoryCreated(ctx context.Context, node *domain.CategoryNode) error
	PublishCategoryUpdated(ctx context.Context, node *domain.CategoryNode) error
	PublishCategoryArchived(ctx context.Context, id, tenantID string) error
	PublishFieldCreated(ctx context.Context, def *domain.CustomFieldDefinition) error
	PublishFieldUpdated(ctx context.Context, def *domain.CustomFieldDefinition) error
	PublishFieldDeactivated(ctx context.Context, id, tenantID string) error
	PublishSettingChanged(ctx context.Context, key, value, tenantID string) error
}
