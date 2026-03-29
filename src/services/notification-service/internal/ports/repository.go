// Package ports defines repository interfaces for the notification service.
// [traces-to: ALL]
package ports

import "context"

// SMTPConfigRepository defines data access for SMTP configurations.
type SMTPConfigRepository interface {
	Get(ctx context.Context, tenantID string) ([]byte, error)
	Upsert(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
}

// TemplateRepository defines data access for email templates.
type TemplateRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	GetByID(ctx context.Context, tenantID, templateID string) ([]byte, error)
	Update(ctx context.Context, tenantID, templateID string, data map[string]interface{}, version int) ([]byte, error)
	Delete(ctx context.Context, tenantID, templateID string) ([]byte, error)
	List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error)
	GetByEventType(ctx context.Context, tenantID, eventType string) ([]byte, error)
}

// DeliveryRepository defines data access for email delivery logs.
type DeliveryRepository interface {
	Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error)
	Update(ctx context.Context, tenantID, deliveryID string, data map[string]interface{}) ([]byte, error)
}
