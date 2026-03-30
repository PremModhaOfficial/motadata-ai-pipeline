// Package application provides application services for the incident service.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.05]
// [traces-to: US-INC-01.1.07, US-INC-03.1.01, US-INC-03.1.02, US-INC-03.1.03]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-service/internal/domain"
	"github.com/motadata/platform/services/incident-service/internal/ports"
)

// IncidentService handles incident CRUD and lifecycle operations.
type IncidentService struct {
	incidentRepo ports.IncidentRepository
	auditRepo    ports.AuditRepository
	pub          ports.EventPublisher
}

// NewIncidentService creates a new IncidentService.
func NewIncidentService(incidentRepo ports.IncidentRepository, auditRepo ports.AuditRepository, pub ports.EventPublisher) *IncidentService {
	return &IncidentService{incidentRepo: incidentRepo, auditRepo: auditRepo, pub: pub}
}

// Create creates a new incident and records an audit entry.
func (s *IncidentService) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	subject, _ := data["subject"].(string)
	if subject == "" {
		return nil, errors.ErrValidation.WithMessage("subject is required")
	}

	priority, _ := data["priority"].(string)
	if priority == "" {
		priority = domain.PriorityMedium
	}
	if !domain.IsValidPriority(priority) {
		return nil, domain.ErrInvalidPriority.WithMessage(fmt.Sprintf("invalid priority: %s", priority))
	}
	data["priority"] = priority

	actorID := extractActorID(ctx)
	id := uuid.New().String()
	now := time.Now().UTC()

	data["id"] = id
	data["status"] = domain.StatusOpen
	data["version"] = 1
	data["is_deleted"] = false
	data["created_at"] = now
	data["updated_at"] = now
	data["created_by"] = actorID
	data["updated_by"] = actorID
	if _, ok := data["source"]; !ok {
		data["source"] = "portal"
	}

	result, err := s.incidentRepo.Create(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("create incident: %w", err)
	}

	// Record audit entry for creation
	auditData := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": id,
		"actor_id":    actorID,
		"action":      domain.AuditActionCreated,
		"field_name":  "",
		"old_value":   "",
		"new_value":   subject,
		"change_type": domain.AuditActionCreated,
		"created_at":  now,
	}
	_, _ = s.auditRepo.Create(ctx, tenantID, auditData)

	// Publish incident.created event
	categoryID, _ := data["category_id"].(string)
	assigneeID, _ := data["assignee_id"].(string)
	requesterID, _ := data["requester_id"].(string)
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.incident.created",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.IncidentCreatedEvent{
			IncidentID:  id,
			TenantID:    tenantID,
			Subject:     subject,
			Priority:    priority,
			CategoryID:  categoryID,
			RequesterID: requesterID,
			AssigneeID:  assigneeID,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "incident", "created")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// Get retrieves an incident by ID.
func (s *IncidentService) Get(ctx context.Context, tenantID, incidentID string) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	result, err := s.incidentRepo.GetByID(ctx, tenantID, incidentID)
	if err != nil {
		return nil, fmt.Errorf("get incident: %w", err)
	}
	return result, nil
}

// Update modifies incident fields and records audit entries for each changed field.
func (s *IncidentService) Update(ctx context.Context, tenantID, incidentID string, data map[string]interface{}) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}

	// Validate priority if provided
	if p, ok := data["priority"]; ok {
		ps, _ := p.(string)
		if !domain.IsValidPriority(ps) {
			return nil, domain.ErrInvalidPriority.WithMessage(fmt.Sprintf("invalid priority: %s", ps))
		}
	}

	actorID := extractActorID(ctx)
	now := time.Now().UTC()
	data["updated_at"] = now
	data["updated_by"] = actorID

	version := 0
	if v, ok := data["version"]; ok {
		switch vt := v.(type) {
		case int:
			version = vt
		case float64:
			version = int(vt)
		}
		delete(data, "version")
	}

	result, err := s.incidentRepo.Update(ctx, tenantID, incidentID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update incident: %w", err)
	}

	// Record audit entries for changed fields
	changedFields := make([]string, 0, len(data))
	for k := range data {
		if k == "updated_at" || k == "updated_by" {
			continue
		}
		changedFields = append(changedFields, k)
		auditData := map[string]interface{}{
			"id":          uuid.New().String(),
			"tenant_id":   tenantID,
			"incident_id": incidentID,
			"actor_id":    actorID,
			"action":      domain.AuditActionFieldChanged,
			"field_name":  k,
			"old_value":   "",
			"new_value":   fmt.Sprintf("%v", data[k]),
			"change_type": domain.AuditActionUpdated,
			"created_at":  now,
		}
		_, _ = s.auditRepo.Create(ctx, tenantID, auditData)
	}

	// Publish incident.updated event
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.incident.updated",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.IncidentUpdatedEvent{
			IncidentID:    incidentID,
			TenantID:      tenantID,
			ChangedFields: changedFields,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "incident", "updated")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// List returns paginated incidents with optional filters.
func (s *IncidentService) List(ctx context.Context, tenantID string, filters map[string]interface{}, page, pageSize int) ([]byte, error) {
	return s.incidentRepo.List(ctx, tenantID, filters, page, pageSize)
}

// Assign assigns an incident to a user or group.
func (s *IncidentService) Assign(ctx context.Context, tenantID, incidentID, assigneeID, assigneeType string) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}

	actorID := extractActorID(ctx)
	now := time.Now().UTC()

	data := map[string]interface{}{
		"assignee_id":   assigneeID,
		"assignee_type": assigneeType,
		"updated_at":    now,
		"updated_by":    actorID,
	}

	result, err := s.incidentRepo.Update(ctx, tenantID, incidentID, data, 0)
	if err != nil {
		return nil, fmt.Errorf("assign incident: %w", err)
	}

	// Record audit entry for assignment
	auditData := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": incidentID,
		"actor_id":    actorID,
		"action":      domain.AuditActionAssigned,
		"field_name":  "assignee_id",
		"old_value":   "",
		"new_value":   assigneeID,
		"change_type": domain.AuditActionAssigned,
		"created_at":  now,
	}
	_, _ = s.auditRepo.Create(ctx, tenantID, auditData)

	// Publish incident.assigned event
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.incident.assigned",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.IncidentAssignedEvent{
			IncidentID:   incidentID,
			TenantID:     tenantID,
			AssigneeID:   assigneeID,
			AssigneeType: assigneeType,
		},
	}
	eventSubject := natspkg.BuildEventSubject(tenantID, "incident", "incident", "assigned")
	_ = s.pub.PublishEvent(ctx, eventSubject, evt)

	return result, nil
}

// Transition changes the incident status after validating the state machine.
func (s *IncidentService) Transition(ctx context.Context, tenantID, incidentID, newStatus string) ([]byte, error) {
	if incidentID == "" {
		return nil, errors.ErrValidation.WithMessage("incident_id is required")
	}
	if !domain.IsValidStatus(newStatus) {
		return nil, errors.ErrInvalidTransition.WithMessage(fmt.Sprintf("invalid status: %s", newStatus))
	}

	// Fetch current to validate transition
	currentData, err := s.incidentRepo.GetByID(ctx, tenantID, incidentID)
	if err != nil {
		return nil, fmt.Errorf("get incident for transition: %w", err)
	}
	if currentData == nil {
		return nil, domain.ErrIncidentNotFound
	}

	// Decode current status from DAL result
	currentStatus, currentPriority := extractStatusAndPriority(currentData)
	if !domain.IsValidTransition(currentStatus, newStatus) {
		return nil, domain.ErrInvalidStatusTransition.WithMessage(
			fmt.Sprintf("transition from %s to %s is not allowed", currentStatus, newStatus))
	}

	actorID := extractActorID(ctx)
	now := time.Now().UTC()

	updateData := map[string]interface{}{
		"status":     newStatus,
		"updated_at": now,
		"updated_by": actorID,
	}

	if newStatus == domain.StatusResolved {
		updateData["resolved_at"] = now
	}
	if newStatus == domain.StatusClosed {
		updateData["closed_at"] = now
	}

	result, err := s.incidentRepo.Update(ctx, tenantID, incidentID, updateData, 0)
	if err != nil {
		return nil, fmt.Errorf("transition incident: %w", err)
	}

	// Record audit entry for status change
	auditData := map[string]interface{}{
		"id":          uuid.New().String(),
		"tenant_id":   tenantID,
		"incident_id": incidentID,
		"actor_id":    actorID,
		"action":      domain.AuditActionStatusChanged,
		"field_name":  "status",
		"old_value":   currentStatus,
		"new_value":   newStatus,
		"change_type": domain.AuditActionStatusChanged,
		"created_at":  now,
	}
	_, _ = s.auditRepo.Create(ctx, tenantID, auditData)

	// Publish incident.status_changed event
	evt := &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: "incident.incident.status_changed",
		TenantID:  tenantID,
		ActorID:   actorID,
		Timestamp: now.Format(time.RFC3339),
		Payload: domain.IncidentStatusChangedEvent{
			IncidentID: incidentID,
			TenantID:   tenantID,
			OldStatus:  currentStatus,
			NewStatus:  newStatus,
			Priority:   currentPriority,
		},
	}
	statusSubject := natspkg.BuildEventSubject(tenantID, "incident", "incident", "status_changed")
	_ = s.pub.PublishEvent(ctx, statusSubject, evt)

	// If resolved, also publish incident.resolved for SLA (CSC-002/CSC-004)
	if newStatus == domain.StatusResolved {
		resolvedEvt := &natspkg.NATSEvent{
			EventID:   uuid.New().String(),
			EventType: "incident.incident.resolved",
			TenantID:  tenantID,
			ActorID:   actorID,
			Timestamp: now.Format(time.RFC3339),
			Payload: domain.IncidentResolvedEvent{
				IncidentID: incidentID,
				TenantID:   tenantID,
				Priority:   currentPriority,
			},
		}
		resolvedSubject := natspkg.BuildEventSubject(tenantID, "incident", "incident", "resolved")
		_ = s.pub.PublishEvent(ctx, resolvedSubject, resolvedEvt)
	}

	return result, nil
}

// extractActorID gets the actor ID from the tenant context.
func extractActorID(ctx context.Context) string {
	tc, ok := tenant.FromContext(ctx)
	if ok && tc != nil {
		return tc.ActorID
	}
	return "system"
}

// extractStatusAndPriority parses the DAL result bytes to get the current status and priority.
// DAL results are columnar MsgPack. We decode to find the status and priority columns.
func extractStatusAndPriority(data []byte) (string, string) {
	// The DAL returns columnar Result. We need to decode it.
	// For simplicity in the service layer, we use msgpack to decode.
	var result struct {
		Columns []string        `msgpack:"columns"`
		Rows    [][]interface{} `msgpack:"rows"`
		Total   int             `msgpack:"total"`
	}

	if err := msgpackUnmarshal(data, &result); err != nil || len(result.Rows) == 0 {
		return domain.StatusOpen, domain.PriorityMedium
	}

	status := domain.StatusOpen
	priority := domain.PriorityMedium
	for i, col := range result.Columns {
		if i >= len(result.Rows[0]) {
			break
		}
		val, _ := result.Rows[0][i].(string)
		switch col {
		case "status":
			if val != "" {
				status = val
			}
		case "priority":
			if val != "" {
				priority = val
			}
		}
	}
	return status, priority
}
