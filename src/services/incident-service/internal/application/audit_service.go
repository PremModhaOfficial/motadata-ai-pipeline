// Package application provides audit trail management for the incident service.
// [traces-to: US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03, US-INC-03.1.04, US-INC-03.1.05, US-INC-03.1.06]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/services/incident-service/internal/domain"
	"github.com/motadata/platform/services/incident-service/internal/ports"
)

// AuditService handles audit trail operations for incidents.
type AuditService struct {
	auditRepo ports.AuditRepository
}

// NewAuditService creates a new AuditService.
func NewAuditService(auditRepo ports.AuditRepository) *AuditService {
	return &AuditService{auditRepo: auditRepo}
}

// RecordChange records a single field change in the audit trail.
func (s *AuditService) RecordChange(ctx context.Context, tenantID, incidentID, actorID, action, fieldName, oldVal, newVal string) error {
	if incidentID == "" {
		return errors.ErrValidation.WithMessage("incident_id is required")
	}

	data := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": incidentID,
		"actor_id":    actorID,
		"action":      action,
		"field_name":  fieldName,
		"old_value":   oldVal,
		"new_value":   newVal,
		"change_type": action,
		"created_at":  time.Now().UTC(),
	}

	_, err := s.auditRepo.Create(ctx, tenantID, data)
	if err != nil {
		return fmt.Errorf("record audit change: %w", err)
	}
	return nil
}

// RecordFieldChanges records audit entries for multiple field changes.
func (s *AuditService) RecordFieldChanges(ctx context.Context, tenantID, incidentID, actorID string, changes map[string][2]string) error {
	for fieldName, vals := range changes {
		if err := s.RecordChange(ctx, tenantID, incidentID, actorID,
			domain.AuditActionFieldChanged, fieldName, vals[0], vals[1]); err != nil {
			return err
		}
	}
	return nil
}

// RecordStatusTransition records a status change in the audit trail.
func (s *AuditService) RecordStatusTransition(ctx context.Context, tenantID, incidentID, actorID, oldStatus, newStatus string) error {
	return s.RecordChange(ctx, tenantID, incidentID, actorID,
		domain.AuditActionStatusChanged, "status", oldStatus, newStatus)
}

// RecordAssignment records an assignment change in the audit trail.
func (s *AuditService) RecordAssignment(ctx context.Context, tenantID, incidentID, actorID, oldAssignee, newAssignee string) error {
	return s.RecordChange(ctx, tenantID, incidentID, actorID,
		domain.AuditActionAssigned, "assignee_id", oldAssignee, newAssignee)
}

// RecordCustomFieldChange records a custom field value change in the audit trail.
func (s *AuditService) RecordCustomFieldChange(ctx context.Context, tenantID, incidentID, actorID, fieldName, oldVal, newVal string) error {
	return s.RecordChange(ctx, tenantID, incidentID, actorID,
		domain.AuditActionCustomFieldSet, fieldName, oldVal, newVal)
}

// ListByIncident returns paginated and filterable audit entries for an incident.
func (s *AuditService) ListByIncident(ctx context.Context, tenantID, incidentID string, filters map[string]interface{}, page, pageSize int) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	return s.auditRepo.List(ctx, tenantID, incidentID, filters, page, pageSize)
}
