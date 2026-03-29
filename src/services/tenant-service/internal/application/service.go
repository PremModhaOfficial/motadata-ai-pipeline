// Package application provides application services for the tenant service.
// [traces-to: US-FND-01.1.01, US-FND-01.1.02]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/tenant-service/internal/domain"
	"github.com/motadata/platform/services/tenant-service/internal/ports"
)

// TenantService handles tenant lifecycle operations.
type TenantService struct {
	tenantRepo ports.TenantRepository
	pub        ports.EventPublisher
}

// NewTenantService creates a new TenantService.
func NewTenantService(tenantRepo ports.TenantRepository, pub ports.EventPublisher) *TenantService {
	return &TenantService{tenantRepo: tenantRepo, pub: pub}
}

// Provision creates a new tenant with a derived schema name.
func (s *TenantService) Provision(ctx context.Context, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	subdomain, _ := data["subdomain"].(string)
	adminEmail, _ := data["admin_email"].(string)

	if name == "" {
		return nil, errors.ErrValidation.WithMessage("name is required")
	}
	if subdomain == "" {
		return nil, errors.ErrValidation.WithMessage("subdomain is required")
	}

	tenantID := uuid.New().String()
	schemaName := tenant.SchemaName(tenantID)
	now := time.Now().UTC().Format(time.RFC3339)

	data["id"] = tenantID
	data["schema_name"] = schemaName
	data["status"] = "active"
	data["plan"] = "standard"
	data["version"] = 1
	data["created_at"] = now
	data["updated_at"] = now

	result, err := s.tenantRepo.Create(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("provision tenant: %w", err)
	}

	// Publish tenant provisioned event
	subject := natspkg.BuildEventSubject(tenantID, "tenant", "tenant", "provisioned")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "tenant.tenant.provisioned",
		TenantID:  tenantID,
		Timestamp: now,
		Payload: domain.TenantProvisionedEvent{
			TenantID:  tenantID,
			Name:      name,
			Subdomain: subdomain,
		},
	})

	_ = adminEmail // used in data map already
	return result, nil
}

// Get retrieves a tenant by ID.
func (s *TenantService) Get(ctx context.Context, tenantID string) ([]byte, error) {
	if tenantID == "" {
		return nil, errors.ErrValidation.WithMessage("tenant_id is required")
	}
	result, err := s.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("get tenant: %w", err)
	}
	if result == nil || len(result) == 0 {
		return nil, domain.ErrTenantNotFound
	}
	// Check if result has rows
	var res dal.Result
	if err := msgpack.Unmarshal(result, &res); err == nil && res.Total == 0 {
		return nil, domain.ErrTenantNotFound
	}
	return result, nil
}

// List returns paginated tenants.
func (s *TenantService) List(ctx context.Context, page, pageSize int) ([]byte, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return s.tenantRepo.List(ctx, page, pageSize)
}

// Suspend suspends a tenant.
func (s *TenantService) Suspend(ctx context.Context, tenantID string) error {
	if tenantID == "" {
		return errors.ErrValidation.WithMessage("tenant_id is required")
	}

	// Get current tenant to check status and version
	existing, err := s.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("suspend tenant lookup: %w", err)
	}
	if existing == nil || len(existing) == 0 {
		return domain.ErrTenantNotFound
	}

	var res dal.Result
	if err := msgpack.Unmarshal(existing, &res); err != nil || res.Total == 0 {
		return domain.ErrTenantNotFound
	}

	// Extract version and status from columnar result
	version := 0
	status := ""
	for i, col := range res.Columns {
		if len(res.Rows) == 0 || i >= len(res.Rows[0]) {
			continue
		}
		v := res.Rows[0][i]
		switch col {
		case "version":
			version = toInt(v)
		case "status":
			status, _ = v.(string)
		}
	}

	if status == "suspended" {
		return domain.ErrTenantAlreadySuspended
	}

	_, err = s.tenantRepo.Suspend(ctx, tenantID, version)
	if err != nil {
		return fmt.Errorf("suspend tenant: %w", err)
	}

	// Publish suspended event
	subject := natspkg.BuildEventSubject(tenantID, "tenant", "tenant", "suspended")
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "tenant.tenant.suspended",
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   domain.TenantSuspendedEvent{TenantID: tenantID},
	})

	return nil
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	case float32:
		return int(n)
	default:
		return 0
	}
}
