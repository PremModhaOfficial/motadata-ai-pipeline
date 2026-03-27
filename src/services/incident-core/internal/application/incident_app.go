// Package application provides use case orchestration for incident-core-service.
// [traces-to: US-INC-01.1.01]
// [traces-to: US-INC-01.1.02]
// [traces-to: US-INC-01.1.03]
// [traces-to: US-INC-01.1.04]
// [traces-to: US-INC-01.1.05]
// [traces-to: US-INC-01.1.06]
// [traces-to: US-INC-01.2.01]
// [traces-to: US-INC-01.2.02]
// [traces-to: US-INC-01.2.03]
// [traces-to: US-INC-01.2.05]
// [traces-to: US-INC-01.3.01]
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdkdb "github.com/motadata/platform/pkg/sdk/database"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
)

// CreateIncidentRequest is the inbound DTO for creating an incident.
// [traces-to: US-INC-01.1.01]
type CreateIncidentRequest struct {
	Title             string          `json:"title"`
	Description       string          `json:"description"`
	Priority          string          `json:"priority"`
	CategoryID        *uuid.UUID      `json:"category_id,omitempty"`
	AssigneeID        *uuid.UUID      `json:"assignee_id,omitempty"`
	GroupID           *uuid.UUID      `json:"group_id,omitempty"`
	RequesterID       *uuid.UUID      `json:"requester_id,omitempty"`
	CustomFieldValues json.RawMessage `json:"custom_field_values,omitempty"`
	Source            string          `json:"source"`
	Tags              []string        `json:"tags"`
}

// UpdateIncidentRequest is the inbound DTO for editing an incident.
// [traces-to: US-INC-01.1.03]
type UpdateIncidentRequest struct {
	Title             *string          `json:"title,omitempty"`
	Description       *string          `json:"description,omitempty"`
	Priority          *string          `json:"priority,omitempty"`
	CategoryID        *uuid.UUID       `json:"category_id,omitempty"`
	CustomFieldValues *json.RawMessage `json:"custom_field_values,omitempty"`
	Source            *string          `json:"source,omitempty"`
	Tags              *[]string        `json:"tags,omitempty"`
	Version           int              `json:"version"`
	UserID            uuid.UUID        `json:"user_id"`
}

// TransitionStatusRequest is the inbound DTO for status transitions.
// [traces-to: US-INC-01.1.04]
// [traces-to: US-INC-01.1.05]
// [traces-to: US-INC-01.1.06]
type TransitionStatusRequest struct {
	NewStatus string    `json:"new_status"`
	UserID    uuid.UUID `json:"user_id"`
}

// AssignIncidentRequest is the inbound DTO for assignment operations.
// [traces-to: US-INC-01.2.01]
// [traces-to: US-INC-01.2.02]
// [traces-to: US-INC-01.2.03]
type AssignIncidentRequest struct {
	AssigneeID *uuid.UUID `json:"assignee_id,omitempty"`
	GroupID    *uuid.UUID `json:"group_id,omitempty"`
	UserID     uuid.UUID  `json:"user_id"`
}

// IncidentAppService orchestrates incident use cases.
type IncidentAppService struct {
	pool      *pgxpool.Pool
	incidents ports.IncidentStorer
	audits    ports.AuditStorer
	publisher ports.EventPublisher
	domainSvc *domain.Service
}

// NewIncidentAppService creates a new IncidentAppService with all dependencies.
func NewIncidentAppService(
	pool *pgxpool.Pool,
	incidents ports.IncidentStorer,
	audits ports.AuditStorer,
	publisher ports.EventPublisher,
	domainSvc *domain.Service,
) *IncidentAppService {
	return &IncidentAppService{
		pool:      pool,
		incidents: incidents,
		audits:    audits,
		publisher: publisher,
		domainSvc: domainSvc,
	}
}

// CreateIncident creates a new incident within a tenant-scoped transaction.
// It validates the request, assigns an incident number from a sequence,
// persists the incident, writes an audit entry, and publishes a domain event.
// [traces-to: US-INC-01.1.01]
// [traces-to: US-INC-01.1.07]
func (s *IncidentAppService) CreateIncident(ctx context.Context, schemaName, tenantID string, req json.RawMessage) (json.RawMessage, error) {
	var createReq CreateIncidentRequest
	if err := json.Unmarshal(req, &createReq); err != nil {
		return nil, fmt.Errorf("unmarshal create request: %w", err)
	}

	// Extract user ID from context or request; default to zero UUID for now.
	userID := uuid.Nil
	if createReq.RequesterID != nil {
		userID = *createReq.RequesterID
	}

	// Build domain entity with defaults.
	inc := domain.NewIncident(createReq.Title, userID)
	inc.Description = createReq.Description

	if createReq.Priority != "" {
		inc.Priority = createReq.Priority
	}
	if createReq.Source != "" {
		inc.Source = createReq.Source
	}
	if createReq.CategoryID != nil {
		inc.CategoryID = createReq.CategoryID
	}
	if createReq.AssigneeID != nil {
		inc.AssigneeID = createReq.AssigneeID
	}
	if createReq.GroupID != nil {
		inc.GroupID = createReq.GroupID
	}
	if createReq.RequesterID != nil {
		inc.RequesterID = createReq.RequesterID
	}
	if createReq.CustomFieldValues != nil {
		inc.CustomFieldValues = createReq.CustomFieldValues
	}
	if createReq.Tags != nil {
		inc.Tags = createReq.Tags
	}

	// Domain validation.
	if err := s.domainSvc.ValidateIncident(inc); err != nil {
		return nil, fmt.Errorf("validate incident: %w", err)
	}

	// Persist within tenant transaction.
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		// Get next incident number from sequence.
		num, err := s.incidents.NextIncidentNumber(ctx, tx)
		if err != nil {
			return fmt.Errorf("next incident number: %w", err)
		}
		inc.IncidentNumber = num

		// Insert incident.
		if err := s.incidents.Create(ctx, tx, inc); err != nil {
			return fmt.Errorf("create incident: %w", err)
		}

		// Write audit entry for creation.
		// [traces-to: US-INC-01.1.07]
		audit := domain.NewAuditEntry(inc.ID, inc.CreatedBy, "incident_created")
		if err := s.audits.Create(ctx, tx, audit); err != nil {
			return fmt.Errorf("create audit entry: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("create incident tx: %w", err)
	}

	// Publish domain event (best-effort, outside transaction).
	if err := s.publisher.PublishIncidentCreated(ctx, tenantID, inc); err != nil {
		// Log but do not fail the request since the data is already committed.
		slog.Warn("failed to publish incident.created event", "error", err, "tenant_id", tenantID)
	}

	// Return the created incident as JSON.
	result, err := json.Marshal(inc)
	if err != nil {
		return nil, fmt.Errorf("marshal incident response: %w", err)
	}
	return result, nil
}

// GetIncident retrieves a single incident by ID.
// [traces-to: US-INC-01.1.02]
func (s *IncidentAppService) GetIncident(ctx context.Context, schemaName string, id uuid.UUID) (*domain.Incident, error) {
	var inc *domain.Incident
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		inc, err = s.incidents.GetByID(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get incident: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return inc, nil
}

// UpdateIncident applies changes to an existing incident with optimistic locking.
// [traces-to: US-INC-01.1.03]
func (s *IncidentAppService) UpdateIncident(ctx context.Context, schemaName, tenantID string, id uuid.UUID, req json.RawMessage) (json.RawMessage, error) {
	var updateReq UpdateIncidentRequest
	if err := json.Unmarshal(req, &updateReq); err != nil {
		return nil, fmt.Errorf("unmarshal update request: %w", err)
	}

	var updated *domain.Incident
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		// Fetch current state.
		inc, err := s.incidents.GetByID(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get incident for update: %w", err)
		}

		// Optimistic lock check: caller must provide the version they read.
		if updateReq.Version != inc.Version {
			return domain.ErrOptimisticLockConflict
		}

		// Apply changes.
		now := time.Now().UTC()
		inc.UpdatedAt = now
		inc.UpdatedBy = updateReq.UserID

		var changes []auditChange
		if updateReq.Title != nil && *updateReq.Title != inc.Title {
			changes = append(changes, auditChange{Field: "title", Old: inc.Title, New: *updateReq.Title})
			inc.Title = *updateReq.Title
		}
		if updateReq.Description != nil && *updateReq.Description != inc.Description {
			changes = append(changes, auditChange{Field: "description", Old: inc.Description, New: *updateReq.Description})
			inc.Description = *updateReq.Description
		}
		if updateReq.Priority != nil && *updateReq.Priority != inc.Priority {
			changes = append(changes, auditChange{Field: "priority", Old: inc.Priority, New: *updateReq.Priority})
			inc.Priority = *updateReq.Priority
		}
		if updateReq.CategoryID != nil {
			inc.CategoryID = updateReq.CategoryID
		}
		if updateReq.CustomFieldValues != nil {
			inc.CustomFieldValues = *updateReq.CustomFieldValues
		}
		if updateReq.Source != nil && *updateReq.Source != inc.Source {
			changes = append(changes, auditChange{Field: "source", Old: inc.Source, New: *updateReq.Source})
			inc.Source = *updateReq.Source
		}
		if updateReq.Tags != nil {
			inc.Tags = *updateReq.Tags
		}

		// Validate after applying changes.
		if err := s.domainSvc.ValidateIncident(inc); err != nil {
			return fmt.Errorf("validate updated incident: %w", err)
		}

		// Persist with optimistic lock (version check in SQL).
		if err := s.incidents.Update(ctx, tx, inc); err != nil {
			return fmt.Errorf("update incident: %w", err)
		}

		// Audit: one entry per field change.
		// [traces-to: US-INC-01.1.07]
		for _, c := range changes {
			audit := domain.NewAuditEntry(inc.ID, updateReq.UserID, "field_changed")
			audit.FieldName = &c.Field
			audit.OldValue = &c.Old
			audit.NewValue = &c.New
			if err := s.audits.Create(ctx, tx, audit); err != nil {
				return fmt.Errorf("create audit for field %s: %w", c.Field, err)
			}
		}
		if len(changes) == 0 {
			// Even if no tracked field changes, record the update.
			audit := domain.NewAuditEntry(inc.ID, updateReq.UserID, "incident_updated")
			if err := s.audits.Create(ctx, tx, audit); err != nil {
				return fmt.Errorf("create audit for update: %w", err)
			}
		}

		updated = inc
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Publish event (best-effort).
	if err := s.publisher.PublishIncidentUpdated(ctx, tenantID, updated); err != nil {
		slog.Warn("failed to publish incident.updated event", "error", err, "tenant_id", tenantID)
	}

	result, err := json.Marshal(updated)
	if err != nil {
		return nil, fmt.Errorf("marshal updated incident: %w", err)
	}
	return result, nil
}

// ListIncidents returns incidents matching query parameters.
// [traces-to: US-INC-01.3.01]
func (s *IncidentAppService) ListIncidents(ctx context.Context, schemaName string, queryJSON []byte) ([]byte, error) {
	var result []byte
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		result, err = s.incidents.List(ctx, tx, queryJSON)
		if err != nil {
			return fmt.Errorf("list incidents: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteIncident soft-deletes an incident.
func (s *IncidentAppService) DeleteIncident(ctx context.Context, schemaName, tenantID string, id uuid.UUID, version int) error {
	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.incidents.SoftDelete(ctx, tx, id, version); err != nil {
			return fmt.Errorf("soft delete incident: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if err := s.publisher.PublishIncidentDeleted(ctx, tenantID, id.String()); err != nil {
		slog.Warn("failed to publish incident.deleted event", "error", err, "tenant_id", tenantID)
	}
	return nil
}

// TransitionStatus changes the incident status with state machine validation.
// [traces-to: US-INC-01.1.04]
// [traces-to: US-INC-01.1.05]
// [traces-to: US-INC-01.1.06]
func (s *IncidentAppService) TransitionStatus(ctx context.Context, schemaName, tenantID string, id uuid.UUID, newStatus string, userID uuid.UUID) error {
	var inc *domain.Incident
	var oldStatus string

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		inc, err = s.incidents.GetByID(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get incident for transition: %w", err)
		}
		oldStatus = inc.Status

		// Validate state machine transition.
		if err := s.domainSvc.ValidateTransition(inc.Status, newStatus); err != nil {
			return err
		}

		// Apply transition.
		now := time.Now().UTC()
		inc.Status = newStatus
		inc.UpdatedAt = now
		inc.UpdatedBy = userID

		if err := s.incidents.Update(ctx, tx, inc); err != nil {
			return fmt.Errorf("update incident status: %w", err)
		}

		// [traces-to: US-INC-01.1.07]
		audit := domain.NewAuditEntry(inc.ID, userID, "status_changed")
		fieldName := "status"
		audit.FieldName = &fieldName
		audit.OldValue = &oldStatus
		audit.NewValue = &newStatus
		if err := s.audits.Create(ctx, tx, audit); err != nil {
			return fmt.Errorf("create status change audit: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	// Publish event.
	if err := s.publisher.PublishIncidentStatusChanged(ctx, tenantID, inc, oldStatus); err != nil {
		slog.Warn("failed to publish incident.status-changed event", "error", err, "tenant_id", tenantID)
	}
	return nil
}

// AssignIncident assigns an incident to a user and/or group.
// [traces-to: US-INC-01.2.01]
// [traces-to: US-INC-01.2.02]
// [traces-to: US-INC-01.2.03]
func (s *IncidentAppService) AssignIncident(ctx context.Context, schemaName, tenantID string, id uuid.UUID, assigneeID, groupID *uuid.UUID, userID uuid.UUID) error {
	var inc *domain.Incident

	err := sdkdb.WithTenant(ctx, s.pool, schemaName, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		inc, err = s.incidents.GetByID(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get incident for assignment: %w", err)
		}

		now := time.Now().UTC()
		inc.UpdatedAt = now
		inc.UpdatedBy = userID

		// Track changes for audit.
		var oldAssignee, newAssignee, oldGroup, newGroup string
		if inc.AssigneeID != nil {
			oldAssignee = inc.AssigneeID.String()
		}
		if inc.GroupID != nil {
			oldGroup = inc.GroupID.String()
		}

		inc.AssigneeID = assigneeID
		inc.GroupID = groupID

		if assigneeID != nil {
			newAssignee = assigneeID.String()
		}
		if groupID != nil {
			newGroup = groupID.String()
		}

		if err := s.incidents.Update(ctx, tx, inc); err != nil {
			return fmt.Errorf("update incident assignment: %w", err)
		}

		// [traces-to: US-INC-01.1.07]
		audit := domain.NewAuditEntry(inc.ID, userID, "assigned")
		if oldAssignee != newAssignee {
			fieldName := "assignee_id"
			audit.FieldName = &fieldName
			audit.OldValue = &oldAssignee
			audit.NewValue = &newAssignee
		} else if oldGroup != newGroup {
			fieldName := "group_id"
			audit.FieldName = &fieldName
			audit.OldValue = &oldGroup
			audit.NewValue = &newGroup
		}
		if err := s.audits.Create(ctx, tx, audit); err != nil {
			return fmt.Errorf("create assignment audit: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	// Publish assignment event.
	if err := s.publisher.PublishIncidentAssigned(ctx, tenantID, inc); err != nil {
		slog.Warn("failed to publish incident.assigned event", "error", err, "tenant_id", tenantID)
	}
	return nil
}

// UnassignIncident removes assignment from an incident.
// [traces-to: US-INC-01.2.05]
func (s *IncidentAppService) UnassignIncident(ctx context.Context, schemaName, tenantID string, id uuid.UUID, userID uuid.UUID) error {
	return s.AssignIncident(ctx, schemaName, tenantID, id, nil, nil, userID)
}

// auditChange tracks a single field change for audit logging.
type auditChange struct {
	Field string
	Old   string
	New   string
}
