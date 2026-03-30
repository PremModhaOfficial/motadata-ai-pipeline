//go:build testing

// Package testutil provides typed factory functions for incident-service domain entities.
// Every factory returns a NEW object — never shared state.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-02.1.01, US-INC-03.1.01]
package testutil

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/motadata/platform/services/incident-service/internal/domain"
)

const (
	// TestTenantA is the primary test tenant.
	TestTenantA = "t_aabbccdd"
	// TestTenantB is the secondary test tenant for isolation tests.
	TestTenantB = "t_11223344"
)

func newRng(seed int64) *rand.Rand {
	//nolint:gosec
	return rand.New(rand.NewSource(seed))
}

func uuid(rng *rand.Rand) string {
	var b [16]byte
	rng.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%12x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// ─────────────────────────────────────────────────────────────────────────────
// Incident factories
// ─────────────────────────────────────────────────────────────────────────────

// IncidentOption is a functional option for Incident factory.
type IncidentOption func(*domain.Incident)

// WithTenantID overrides the tenant ID.
func WithTenantID(id string) IncidentOption {
	return func(i *domain.Incident) { i.TenantID = id }
}

// WithID overrides the incident ID.
func WithID(id string) IncidentOption {
	return func(i *domain.Incident) { i.ID = id }
}

// WithStatus overrides the status.
func WithStatus(status string) IncidentOption {
	return func(i *domain.Incident) { i.Status = status }
}

// WithPriority overrides the priority.
func WithPriority(priority string) IncidentOption {
	return func(i *domain.Incident) { i.Priority = priority }
}

// WithSubject overrides the subject.
func WithSubject(subject string) IncidentOption {
	return func(i *domain.Incident) { i.Subject = subject }
}

// WithAssignee overrides assignee ID and type.
func WithAssignee(assigneeID, assigneeType string) IncidentOption {
	return func(i *domain.Incident) {
		i.AssigneeID = assigneeID
		i.AssigneeType = assigneeType
	}
}

// WithCategory sets the category ID.
func WithCategory(categoryID string) IncidentOption {
	return func(i *domain.Incident) { i.CategoryID = categoryID }
}

// WithRequester sets the requester ID.
func WithRequester(requesterID string) IncidentOption {
	return func(i *domain.Incident) {
		i.RequesterID = requesterID
		i.CreatedBy = requesterID
	}
}

// WithResolved marks the incident as resolved with a resolved timestamp.
func WithResolved() IncidentOption {
	return func(i *domain.Incident) {
		i.Status = domain.StatusResolved
		i.ResolvedAt = time.Now().UTC()
	}
}

// NewIncident builds a valid Incident with sensible defaults.
func NewIncident(opts ...IncidentOption) *domain.Incident {
	rng := newRng(50)
	now := time.Now().UTC()
	requesterID := uuid(rng)
	inc := &domain.Incident{
		ID:          uuid(rng),
		TenantID:    TestTenantA,
		Subject:     "Test incident subject",
		Description: "Test incident description for automated tests",
		Status:      domain.StatusOpen,
		Priority:    domain.PriorityMedium,
		Urgency:     "medium",
		Impact:      "medium",
		RequesterID: requesterID,
		Source:      "portal",
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   requesterID,
	}
	for _, o := range opts {
		o(inc)
	}
	return inc
}

// ─────────────────────────────────────────────────────────────────────────────
// Category factories
// ─────────────────────────────────────────────────────────────────────────────

// CategoryOption is a functional option for Category factory.
type CategoryOption func(*domain.Category)

// WithCategoryTenantID overrides the tenant ID.
func WithCategoryTenantID(id string) CategoryOption {
	return func(c *domain.Category) { c.TenantID = id }
}

// WithCategoryID overrides the ID.
func WithCategoryID(id string) CategoryOption {
	return func(c *domain.Category) { c.ID = id }
}

// WithCategoryName overrides the name.
func WithCategoryName(name string) CategoryOption {
	return func(c *domain.Category) { c.Name = name }
}

// WithCategoryParent sets the parent category ID.
func WithCategoryParent(parentID string) CategoryOption {
	return func(c *domain.Category) { c.ParentID = parentID }
}

// NewCategory builds a valid Category with sensible defaults.
func NewCategory(opts ...CategoryOption) *domain.Category {
	rng := newRng(51)
	now := time.Now().UTC()
	c := &domain.Category{
		ID:        uuid(rng),
		TenantID:  TestTenantA,
		Name:      "Hardware",
		IsActive:  true,
		IsDefault: false,
		SortOrder: 1,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// ─────────────────────────────────────────────────────────────────────────────
// Task factories
// ─────────────────────────────────────────────────────────────────────────────

// TaskOption is a functional option for Task factory.
type TaskOption func(*domain.Task)

// WithTaskTenantID overrides the tenant ID.
func WithTaskTenantID(id string) TaskOption {
	return func(t *domain.Task) { t.TenantID = id }
}

// WithTaskStatus overrides the status.
func WithTaskStatus(status string) TaskOption {
	return func(t *domain.Task) { t.Status = status }
}

// NewTask builds a valid Task with sensible defaults.
func NewTask(incidentID string, opts ...TaskOption) *domain.Task {
	rng := newRng(52)
	now := time.Now().UTC()
	t := &domain.Task{
		ID:         uuid(rng),
		TenantID:   TestTenantA,
		IncidentID: incidentID,
		Title:      "Test task",
		Status:     "open",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	for _, o := range opts {
		o(t)
	}
	return t
}

// ─────────────────────────────────────────────────────────────────────────────
// AuditEntry factory
// ─────────────────────────────────────────────────────────────────────────────

// NewAuditEntry builds a valid AuditEntry for a created incident.
func NewAuditEntry(tenantID, incidentID, actorID string) *domain.AuditEntry {
	rng := newRng(53)
	return &domain.AuditEntry{
		ID:         uuid(rng),
		TenantID:   tenantID,
		IncidentID: incidentID,
		ActorID:    actorID,
		Action:     domain.AuditActionCreated,
		ChangeType: domain.AuditActionCreated,
		CreatedAt:  time.Now().UTC(),
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CustomFieldDefinition factory
// ─────────────────────────────────────────────────────────────────────────────

// CustomFieldOption is a functional option for CustomFieldDefinition factory.
type CustomFieldOption func(*domain.CustomFieldDefinition)

// WithFieldTenantID overrides the tenant ID.
func WithFieldTenantID(id string) CustomFieldOption {
	return func(f *domain.CustomFieldDefinition) { f.TenantID = id }
}

// WithFieldRequired marks the field as required.
func WithFieldRequired(v bool) CustomFieldOption {
	return func(f *domain.CustomFieldDefinition) { f.IsRequired = v }
}

// NewCustomField builds a valid CustomFieldDefinition with sensible defaults.
func NewCustomField(fieldType string, opts ...CustomFieldOption) *domain.CustomFieldDefinition {
	rng := newRng(54)
	now := time.Now().UTC()
	f := &domain.CustomFieldDefinition{
		ID:        uuid(rng),
		TenantID:  TestTenantA,
		Name:      "Test Field",
		FieldType: fieldType,
		IsActive:  true,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	for _, o := range opts {
		o(f)
	}
	return f
}

// ─────────────────────────────────────────────────────────────────────────────
// ConversationEntry factory
// ─────────────────────────────────────────────────────────────────────────────

// NewConversationEntry builds a valid ConversationEntry.
func NewConversationEntry(tenantID, incidentID, authorID string) *domain.ConversationEntry {
	rng := newRng(55)
	now := time.Now().UTC()
	return &domain.ConversationEntry{
		ID:         uuid(rng),
		TenantID:   tenantID,
		IncidentID: incidentID,
		AuthorID:   authorID,
		Body:       "Test comment body for automated tests",
		IsPrivate:  false,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// EntityLink factory
// ─────────────────────────────────────────────────────────────────────────────

// NewEntityLink builds a valid EntityLink between two incidents.
func NewEntityLink(tenantID, sourceID, targetID, linkType string) *domain.EntityLink {
	rng := newRng(56)
	return &domain.EntityLink{
		ID:        uuid(rng),
		TenantID:  tenantID,
		SourceID:  sourceID,
		TargetID:  targetID,
		LinkType:  linkType,
		CreatedAt: time.Now().UTC(),
		CreatedBy: "system",
	}
}
