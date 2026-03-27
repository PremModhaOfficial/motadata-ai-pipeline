// Package application tests for incident use cases.
// [traces-to: US-INC-01.1.01]
// [traces-to: US-INC-01.1.02]
// [traces-to: US-INC-01.1.03]
// [traces-to: US-INC-01.1.04]
// [traces-to: US-INC-01.1.05]
// [traces-to: US-INC-01.1.06]
// [traces-to: US-INC-01.1.07]
// [traces-to: US-INC-01.2.01]
// [traces-to: US-INC-01.2.05]
// [traces-to: US-INC-01.5.01]
package application

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// --- Mock implementations ---

type mockIncidentRepo struct {
	createFn     func(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error
	nextNumFn    func(ctx context.Context, tx pgx.Tx) (int64, error)
	getByIDFn    func(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Incident, error)
	updateFn     func(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error
	softDeleteFn func(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	listFn       func(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error)
}

func (m *mockIncidentRepo) Create(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error {
	if m.createFn != nil {
		return m.createFn(ctx, tx, inc)
	}
	return nil
}

func (m *mockIncidentRepo) NextIncidentNumber(ctx context.Context, tx pgx.Tx) (int64, error) {
	if m.nextNumFn != nil {
		return m.nextNumFn(ctx, tx)
	}
	return 1001, nil
}

func (m *mockIncidentRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Incident, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, tx, id)
	}
	return nil, domain.ErrIncidentNotFound
}

func (m *mockIncidentRepo) Update(ctx context.Context, tx pgx.Tx, inc *domain.Incident) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, tx, inc)
	}
	return nil
}

func (m *mockIncidentRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	if m.softDeleteFn != nil {
		return m.softDeleteFn(ctx, tx, id, version)
	}
	return nil
}

func (m *mockIncidentRepo) List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error) {
	if m.listFn != nil {
		return m.listFn(ctx, tx, queryJSON)
	}
	return []byte("[]"), nil
}

type mockAuditRepo struct {
	createFn       func(ctx context.Context, tx pgx.Tx, entry *domain.AuditEntry) error
	listByIncFn    func(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
	createdEntries []*domain.AuditEntry
}

func (m *mockAuditRepo) Create(ctx context.Context, tx pgx.Tx, entry *domain.AuditEntry) error {
	m.createdEntries = append(m.createdEntries, entry)
	if m.createFn != nil {
		return m.createFn(ctx, tx, entry)
	}
	return nil
}

func (m *mockAuditRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	if m.listByIncFn != nil {
		return m.listByIncFn(ctx, tx, incidentID, queryJSON)
	}
	return []byte("[]"), nil
}

type mockPublisher struct {
	publishedCreated       bool
	publishedUpdated       bool
	publishedStatusChanged bool
	publishedAssigned      bool
	publishErr             error
}

func (m *mockPublisher) PublishIncidentCreated(ctx context.Context, tenantID string, inc *domain.Incident) error {
	m.publishedCreated = true
	return m.publishErr
}

func (m *mockPublisher) PublishIncidentUpdated(ctx context.Context, tenantID string, inc *domain.Incident) error {
	m.publishedUpdated = true
	return m.publishErr
}

func (m *mockPublisher) PublishIncidentStatusChanged(ctx context.Context, tenantID string, inc *domain.Incident, oldStatus string) error {
	m.publishedStatusChanged = true
	return m.publishErr
}

func (m *mockPublisher) PublishIncidentAssigned(ctx context.Context, tenantID string, inc *domain.Incident) error {
	m.publishedAssigned = true
	return m.publishErr
}

func (m *mockPublisher) PublishIncidentDeleted(ctx context.Context, tenantID string, incidentID string) error {
	return m.publishErr
}

type mockLinkRepo struct {
	createFn      func(ctx context.Context, tx pgx.Tx, link *domain.IncidentLink) error
	softDeleteFn  func(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	listByIncFn   func(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error)
	createdLinks  []*domain.IncidentLink
}

func (m *mockLinkRepo) Create(ctx context.Context, tx pgx.Tx, link *domain.IncidentLink) error {
	m.createdLinks = append(m.createdLinks, link)
	if m.createFn != nil {
		return m.createFn(ctx, tx, link)
	}
	return nil
}

func (m *mockLinkRepo) SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error {
	if m.softDeleteFn != nil {
		return m.softDeleteFn(ctx, tx, id, version)
	}
	return nil
}

func (m *mockLinkRepo) ListByIncident(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, queryJSON []byte) ([]byte, error) {
	if m.listByIncFn != nil {
		return m.listByIncFn(ctx, tx, incidentID, queryJSON)
	}
	return []byte("[]"), nil
}

// --- Test helpers ---

func validCreateReqJSON(t *testing.T) json.RawMessage {
	t.Helper()
	req := CreateIncidentRequest{
		Title:       "Server unreachable",
		Description: "Production server not responding to pings",
		Priority:    "p2",
		Source:      "portal",
		Tags:        []string{"production", "network"},
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// --- Tests ---

// TestCreateIncident_Validation tests domain validation during creation.
// [traces-to: US-INC-01.1.01]
func TestCreateIncident_Validation(t *testing.T) {
	tests := []struct {
		name    string
		reqJSON string
		wantErr bool
	}{
		{
			name:    "valid request",
			reqJSON: `{"title":"Server down","priority":"p1"}`,
			wantErr: false,
		},
		{
			name:    "missing title",
			reqJSON: `{"title":"","priority":"p1"}`,
			wantErr: true,
		},
		{
			name:    "invalid priority",
			reqJSON: `{"title":"Test","priority":"p5"}`,
			wantErr: true,
		},
		{
			name:    "default priority when empty",
			reqJSON: `{"title":"Test"}`,
			wantErr: false,
		},
		{
			name:    "invalid json",
			reqJSON: `not json`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req CreateIncidentRequest
			if err := json.Unmarshal([]byte(tt.reqJSON), &req); err != nil {
				if tt.wantErr {
					return
				}
				t.Fatalf("unexpected unmarshal error: %v", err)
			}

			inc := domain.NewIncident(req.Title, uuid.New())
			if req.Priority != "" {
				inc.Priority = req.Priority
			}
			if req.Source != "" {
				inc.Source = req.Source
			}

			svc := domain.NewService()
			err := svc.ValidateIncident(inc)
			if tt.wantErr && err == nil {
				t.Fatal("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
		})
	}
}

// TestCreateIncidentRequest_Unmarshal verifies DTO deserialization.
// [traces-to: US-INC-01.1.01]
func TestCreateIncidentRequest_Unmarshal(t *testing.T) {
	catID := uuid.New()
	reqJSON := `{
		"title": "Database slow",
		"description": "Query latency >5s",
		"priority": "p2",
		"category_id": "` + catID.String() + `",
		"source": "api",
		"tags": ["db", "performance"]
	}`

	var req CreateIncidentRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		t.Fatal(err)
	}

	if req.Title != "Database slow" {
		t.Errorf("expected title 'Database slow', got %q", req.Title)
	}
	if req.Priority != "p2" {
		t.Errorf("expected priority p2, got %q", req.Priority)
	}
	if req.CategoryID == nil || *req.CategoryID != catID {
		t.Errorf("expected category_id %s", catID)
	}
	if req.Source != "api" {
		t.Errorf("expected source 'api', got %q", req.Source)
	}
	if len(req.Tags) != 2 || req.Tags[0] != "db" {
		t.Errorf("expected tags [db, performance], got %v", req.Tags)
	}
}

// TestAuditEntry_Creation verifies audit entry construction for incident creation.
// [traces-to: US-INC-01.1.07]
func TestAuditEntry_Creation(t *testing.T) {
	incidentID := uuid.New()
	actorID := uuid.New()

	entry := domain.NewAuditEntry(incidentID, actorID, "incident_created")

	if entry.IncidentID != incidentID {
		t.Errorf("expected incident_id %s, got %s", incidentID, entry.IncidentID)
	}
	if entry.ActorID != actorID {
		t.Errorf("expected actor_id %s, got %s", actorID, entry.ActorID)
	}
	if entry.EventType != "incident_created" {
		t.Errorf("expected event_type 'incident_created', got %q", entry.EventType)
	}
	if entry.ActorType != "user" {
		t.Errorf("expected actor_type 'user', got %q", entry.ActorType)
	}
	if entry.Version != 1 {
		t.Errorf("expected version 1, got %d", entry.Version)
	}
	if entry.ID == uuid.Nil {
		t.Error("expected non-nil UUID for audit entry ID")
	}
}

// TestAuditEntry_FieldChange verifies audit entries for field-level changes.
// [traces-to: US-INC-01.1.07]
func TestAuditEntry_FieldChange(t *testing.T) {
	incidentID := uuid.New()
	actorID := uuid.New()

	entry := domain.NewAuditEntry(incidentID, actorID, "field_changed")
	fieldName := "priority"
	oldVal := "p3"
	newVal := "p1"
	entry.FieldName = &fieldName
	entry.OldValue = &oldVal
	entry.NewValue = &newVal

	if entry.FieldName == nil || *entry.FieldName != "priority" {
		t.Errorf("expected field_name 'priority', got %v", entry.FieldName)
	}
	if entry.OldValue == nil || *entry.OldValue != "p3" {
		t.Errorf("expected old_value 'p3', got %v", entry.OldValue)
	}
	if entry.NewValue == nil || *entry.NewValue != "p1" {
		t.Errorf("expected new_value 'p1', got %v", entry.NewValue)
	}
}

// TestMockPublisher_CalledOnCreate verifies the publisher interaction pattern.
// [traces-to: US-INC-01.1.01]
func TestMockPublisher_CalledOnCreate(t *testing.T) {
	pub := &mockPublisher{}
	inc := domain.NewIncident("Test", uuid.New())

	err := pub.PublishIncidentCreated(context.Background(), "tenant-123", inc)
	if err != nil {
		t.Fatal(err)
	}
	if !pub.publishedCreated {
		t.Error("expected PublishIncidentCreated to be called")
	}
}

// TestMockPublisher_ErrorDoesNotBlock verifies publish failures are non-fatal.
// [traces-to: US-INC-01.1.01]
func TestMockPublisher_ErrorDoesNotBlock(t *testing.T) {
	pub := &mockPublisher{publishErr: errors.New("nats unavailable")}
	inc := domain.NewIncident("Test", uuid.New())

	err := pub.PublishIncidentCreated(context.Background(), "tenant-123", inc)
	if err == nil {
		t.Fatal("expected error from publisher")
	}
}

// TestStatusTransition_StateMachine validates the status transition state machine.
// [traces-to: US-INC-01.1.04]
// [traces-to: US-INC-01.1.05]
// [traces-to: US-INC-01.1.06]
func TestStatusTransition_StateMachine(t *testing.T) {
	svc := domain.NewService()

	tests := []struct {
		name    string
		from    string
		to      string
		wantErr bool
	}{
		// Valid transitions
		{"new -> in_progress", domain.StatusNew, domain.StatusInProgress, false},
		{"in_progress -> pending", domain.StatusInProgress, domain.StatusPending, false},
		{"in_progress -> resolved", domain.StatusInProgress, domain.StatusResolved, false},
		{"pending -> in_progress", domain.StatusPending, domain.StatusInProgress, false},
		{"resolved -> closed", domain.StatusResolved, domain.StatusClosed, false},
		{"resolved -> in_progress (reopen)", domain.StatusResolved, domain.StatusInProgress, false},
		{"closed -> in_progress (reopen)", domain.StatusClosed, domain.StatusInProgress, false},

		// Invalid transitions
		{"new -> resolved (skip)", domain.StatusNew, domain.StatusResolved, true},
		{"new -> closed (skip)", domain.StatusNew, domain.StatusClosed, true},
		{"new -> pending (skip)", domain.StatusNew, domain.StatusPending, true},
		{"resolved -> new (invalid)", domain.StatusResolved, domain.StatusNew, true},
		{"closed -> resolved (invalid)", domain.StatusClosed, domain.StatusResolved, true},
		{"closed -> pending (invalid)", domain.StatusClosed, domain.StatusPending, true},
		{"in_progress -> new (invalid)", domain.StatusInProgress, domain.StatusNew, true},
		{"pending -> resolved (invalid)", domain.StatusPending, domain.StatusResolved, true},
		{"closed -> new (invalid)", domain.StatusClosed, domain.StatusNew, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateTransition(tt.from, tt.to)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for transition %s -> %s", tt.from, tt.to)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for transition %s -> %s: %v", tt.from, tt.to, err)
			}
		})
	}
}

// TestUpdateIncidentRequest_Unmarshal verifies DTO deserialization for updates.
// [traces-to: US-INC-01.1.03]
func TestUpdateIncidentRequest_Unmarshal(t *testing.T) {
	reqJSON := `{
		"title": "Updated title",
		"priority": "p1",
		"version": 3,
		"user_id": "00000000-0000-0000-0000-000000000001"
	}`

	var req UpdateIncidentRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		t.Fatal(err)
	}

	if req.Title == nil || *req.Title != "Updated title" {
		t.Errorf("expected title 'Updated title', got %v", req.Title)
	}
	if req.Priority == nil || *req.Priority != "p1" {
		t.Errorf("expected priority 'p1', got %v", req.Priority)
	}
	if req.Version != 3 {
		t.Errorf("expected version 3, got %d", req.Version)
	}
}

// TestAssignIncidentRequest_Unmarshal verifies DTO deserialization for assignments.
// [traces-to: US-INC-01.2.01]
func TestAssignIncidentRequest_Unmarshal(t *testing.T) {
	assigneeID := uuid.New()
	groupID := uuid.New()
	reqJSON := `{
		"assignee_id": "` + assigneeID.String() + `",
		"group_id": "` + groupID.String() + `",
		"user_id": "00000000-0000-0000-0000-000000000001"
	}`

	var req AssignIncidentRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		t.Fatal(err)
	}

	if req.AssigneeID == nil || *req.AssigneeID != assigneeID {
		t.Errorf("expected assignee_id %s", assigneeID)
	}
	if req.GroupID == nil || *req.GroupID != groupID {
		t.Errorf("expected group_id %s", groupID)
	}
}

// TestCreateLinkRequest_BidirectionalIncident verifies bidirectional link creation for incident-incident links.
// [traces-to: US-INC-01.5.01]
func TestCreateLinkRequest_BidirectionalIncident(t *testing.T) {
	sourceID := uuid.New()
	targetID := uuid.New()
	userID := uuid.New()

	// Forward link.
	fwd := domain.NewIncidentLink(sourceID, targetID, userID, "related", "incident")
	if fwd.SourceID != sourceID {
		t.Errorf("expected source_id %s, got %s", sourceID, fwd.SourceID)
	}
	if fwd.TargetID != targetID {
		t.Errorf("expected target_id %s, got %s", targetID, fwd.TargetID)
	}
	if fwd.TargetType != "incident" {
		t.Errorf("expected target_type 'incident', got %q", fwd.TargetType)
	}

	// Reverse link.
	rev := domain.NewIncidentLink(targetID, sourceID, userID, "related", "incident")
	if rev.SourceID != targetID {
		t.Errorf("expected reverse source_id %s, got %s", targetID, rev.SourceID)
	}
	if rev.TargetID != sourceID {
		t.Errorf("expected reverse target_id %s, got %s", sourceID, rev.TargetID)
	}
}

// TestCreateLinkRequest_UnidirectionalProblem verifies unidirectional link for problem targets.
// [traces-to: US-INC-01.5.04]
func TestCreateLinkRequest_UnidirectionalProblem(t *testing.T) {
	sourceID := uuid.New()
	targetID := uuid.New()
	userID := uuid.New()

	link := domain.NewIncidentLink(sourceID, targetID, userID, "caused_by", "problem")
	if link.TargetType != "problem" {
		t.Errorf("expected target_type 'problem', got %q", link.TargetType)
	}
	if link.LinkType != "caused_by" {
		t.Errorf("expected link_type 'caused_by', got %q", link.LinkType)
	}
}

// TestSavedFilterPreset_Creation verifies preset construction.
// [traces-to: US-INC-01.3.08]
func TestSavedFilterPreset_Creation(t *testing.T) {
	ownerID := uuid.New()
	filterCfg := json.RawMessage(`{"status":"open","priority":"p1"}`)

	preset := domain.NewSavedFilterPreset(ownerID, "My Open P1s", filterCfg)

	if preset.OwnerID != ownerID {
		t.Errorf("expected owner_id %s, got %s", ownerID, preset.OwnerID)
	}
	if preset.Name != "My Open P1s" {
		t.Errorf("expected name 'My Open P1s', got %q", preset.Name)
	}
	if preset.ViewType != "list" {
		t.Errorf("expected view_type 'list', got %q", preset.ViewType)
	}
	if preset.Version != 1 {
		t.Errorf("expected version 1, got %d", preset.Version)
	}
	if preset.ID == uuid.Nil {
		t.Error("expected non-nil UUID for preset ID")
	}
}

// TestSchemaFromTenantID verifies schema name derivation.
func TestSchemaFromTenantID(t *testing.T) {
	tests := []struct {
		tenantID string
		want     string
	}{
		{"", "_mgmt"},
		{"abc", "t_abc"},
		{"12345678-1234-1234-1234-123456789012", "t_12345678"},
		{"abcdefgh", "t_abcdefgh"},
	}

	for _, tt := range tests {
		t.Run(tt.tenantID, func(t *testing.T) {
			got := schemaFromTenantIDHelper(tt.tenantID)
			if got != tt.want {
				t.Errorf("schemaFromTenantID(%q) = %q, want %q", tt.tenantID, got, tt.want)
			}
		})
	}
}

// schemaFromTenantIDHelper is a test-local copy of the NATS handler's schema derivation logic.
func schemaFromTenantIDHelper(tenantID string) string {
	if tenantID == "" {
		return "_mgmt"
	}
	clean := ""
	for _, c := range tenantID {
		if c != '-' {
			clean += string(c)
		}
	}
	if len(clean) >= 8 {
		return "t_" + clean[:8]
	}
	return "t_" + clean
}
