// Package dal provides DAL client adapters for the notification service.
// [traces-to: US-INC-05.4.05, US-INC-05.4.06]
package dal

import (
	"context"
	"fmt"

	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
)

const (
	tableSMTPConfig     = "smtp_configurations"
	tableEmailTemplates = "email_templates"
	tableDeliveryLog    = "email_delivery_log"
)

// SMTPConfigDALRepo implements ports.SMTPConfigRepository.
type SMTPConfigDALRepo struct{ client *dal.Client }

// NewSMTPConfigDALRepo creates a new SMTPConfigDALRepo.
func NewSMTPConfigDALRepo(client *dal.Client) *SMTPConfigDALRepo {
	return &SMTPConfigDALRepo{client: client}
}

// Get retrieves SMTP config for a tenant.
func (r *SMTPConfigDALRepo) Get(ctx context.Context, tenantID string) ([]byte, error) {
	qs := dal.NewSelect(tableSMTPConfig,
		"id", "host", "port", "username", "password", "from_email", "from_name", "use_tls", "is_active", "version").
		Where("is_active", "eq", true).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get smtp config: %w", err)
	}
	return marshalResult(result)
}

// Upsert creates or updates SMTP config.
func (r *SMTPConfigDALRepo) Upsert(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	existing, _ := r.Get(ctx, tenantID)
	if existing != nil && len(existing) > 0 {
		var res dal.Result
		if err := msgpack.Unmarshal(existing, &res); err == nil && res.Total > 0 {
			existingID := ""
			for i, c := range res.Columns {
				if c == "id" && len(res.Rows) > 0 && i < len(res.Rows[0]) {
					existingID, _ = res.Rows[0][i].(string)
				}
			}
			if existingID != "" {
				qs := dal.NewUpdate(tableSMTPConfig, data).
					Where("id", "eq", existingID).
					WithReturning("id", "host", "port", "version")
				result, err := r.client.Execute(ctx, tenantID, qs)
				if err != nil {
					return nil, fmt.Errorf("dal update smtp config: %w", err)
				}
				return marshalResult(result)
			}
		}
	}
	qs := dal.NewInsert(tableSMTPConfig, data).
		WithReturning("id", "host", "port", "version")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create smtp config: %w", err)
	}
	return marshalResult(result)
}

// TemplateDALRepo implements ports.TemplateRepository.
type TemplateDALRepo struct{ client *dal.Client }

// NewTemplateDALRepo creates a new TemplateDALRepo.
func NewTemplateDALRepo(client *dal.Client) *TemplateDALRepo {
	return &TemplateDALRepo{client: client}
}

// Create creates a template.
func (r *TemplateDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableEmailTemplates, data).
		WithReturning("id", "event_type", "name", "version")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create template: %w", err)
	}
	return marshalResult(result)
}

// GetByID retrieves a template.
func (r *TemplateDALRepo) GetByID(ctx context.Context, tenantID, templateID string) ([]byte, error) {
	qs := dal.NewSelect(tableEmailTemplates,
		"id", "event_type", "name", "subject", "body_html", "body_text", "is_active", "version").
		Where("id", "eq", templateID).
		Where("is_deleted", "eq", false).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get template: %w", err)
	}
	return marshalResult(result)
}

// Update modifies a template.
func (r *TemplateDALRepo) Update(ctx context.Context, tenantID, templateID string, data map[string]interface{}, version int) ([]byte, error) {
	qs := dal.NewUpdate(tableEmailTemplates, data).
		Where("id", "eq", templateID).
		Where("is_deleted", "eq", false)
	if version > 0 {
		qs = qs.Where("version", "eq", version)
		data["version"] = version + 1
	}
	qs.WithReturning("id", "name", "version")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update template: %w", err)
	}
	return marshalResult(result)
}

// Delete removes a template (soft delete).
func (r *TemplateDALRepo) Delete(ctx context.Context, tenantID, templateID string) ([]byte, error) {
	qs := dal.NewSoftDelete(tableEmailTemplates).Where("id", "eq", templateID)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal delete template: %w", err)
	}
	return marshalResult(result)
}

// List returns templates.
func (r *TemplateDALRepo) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	qs := dal.NewSelect(tableEmailTemplates,
		"id", "event_type", "name", "subject", "is_active", "version", "created_at").
		Where("is_deleted", "eq", false).
		OrderByDesc("created_at").
		Page(page, pageSize)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal list templates: %w", err)
	}
	return marshalResult(result)
}

// GetByEventType retrieves a template by event type.
func (r *TemplateDALRepo) GetByEventType(ctx context.Context, tenantID, eventType string) ([]byte, error) {
	qs := dal.NewSelect(tableEmailTemplates,
		"id", "event_type", "name", "subject", "body_html", "body_text", "is_active", "version").
		Where("event_type", "eq", eventType).
		Where("is_deleted", "eq", false).
		Where("is_active", "eq", true).
		WithLimit(1)
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal get template by event type: %w", err)
	}
	return marshalResult(result)
}

// DeliveryDALRepo implements ports.DeliveryRepository.
type DeliveryDALRepo struct{ client *dal.Client }

// NewDeliveryDALRepo creates a new DeliveryDALRepo.
func NewDeliveryDALRepo(client *dal.Client) *DeliveryDALRepo {
	return &DeliveryDALRepo{client: client}
}

// Create creates a delivery record.
func (r *DeliveryDALRepo) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewInsert(tableDeliveryLog, data).
		WithReturning("id", "recipient", "status")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal create delivery: %w", err)
	}
	return marshalResult(result)
}

// Update modifies a delivery record.
func (r *DeliveryDALRepo) Update(ctx context.Context, tenantID, deliveryID string, data map[string]interface{}) ([]byte, error) {
	qs := dal.NewUpdate(tableDeliveryLog, data).
		Where("id", "eq", deliveryID).
		WithReturning("id", "status")
	result, err := r.client.Execute(ctx, tenantID, qs)
	if err != nil {
		return nil, fmt.Errorf("dal update delivery: %w", err)
	}
	return marshalResult(result)
}

func marshalResult(result *dal.Result) ([]byte, error) {
	if result == nil {
		return nil, nil
	}
	data, err := msgpack.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return data, nil
}
