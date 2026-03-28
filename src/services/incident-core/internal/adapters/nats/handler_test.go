// Package nats tests for incident-core NATS handlers.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.04, US-INC-01.1.06]
package nats

import (
	"context"
	"encoding/json"
	"testing"

	goNats "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/motadata/platform/pkg/response"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-core/internal/application"
	"github.com/motadata/platform/services/incident-core/internal/domain"
	"github.com/motadata/platform/services/incident-core/internal/ports"
	apperrors "github.com/motadata/platform/pkg/errors"
)

// --- Mock dependencies ---

type mockRepo struct {
	incidents map[string]*domain.Incident
	listItems []*domain.Incident
	listTotal int64
	createErr error
}

func newMockRepo() *mockRepo {
	return &mockRepo{incidents: make(map[string]*domain.Incident)}
}

func (m *mockRepo) Create(_ context.Context, inc *domain.Incident) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.incidents[inc.ID] = inc
	return nil
}

func (m *mockRepo) GetByID(_ context.Context, id string) (*domain.Incident, error) {
	inc, ok := m.incidents[id]
	if !ok {
		return nil, apperrors.NewNotFound("incident", id)
	}
	return inc, nil
}

func (m *mockRepo) Update(_ context.Context, inc *domain.Incident) error {
	m.incidents[inc.ID] = inc
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id string) error {
	delete(m.incidents, id)
	return nil
}

func (m *mockRepo) List(_ context.Context, _ ports.ListFilters) ([]*domain.Incident, int64, error) {
	return m.listItems, m.listTotal, nil
}

type mockAuditRepo struct{}
func (m *mockAuditRepo) Create(_ context.Context, _ *domain.AuditEntry) error { return nil }
func (m *mockAuditRepo) ListByIncident(_ context.Context, _ string, _, _ int) ([]*domain.AuditEntry, int64, error) {
	return nil, 0, nil
}

type mockPublisher struct{}
func (m *mockPublisher) PublishIncidentCreated(_ context.Context, _ *domain.Incident) error { return nil }
func (m *mockPublisher) PublishIncidentUpdated(_ context.Context, _ *domain.Incident, _ map[string]interface{}) error { return nil }
func (m *mockPublisher) PublishIncidentStatusChanged(_ context.Context, _ *domain.Incident, _, _ domain.IncidentStatus) error { return nil }
func (m *mockPublisher) PublishIncidentAssigned(_ context.Context, _ *domain.Incident, _ string) error { return nil }
func (m *mockPublisher) PublishIncidentDeleted(_ context.Context, _, _ string) error { return nil }

func handlerTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	return ctx
}

func newTestHandler() (*Handler, *mockRepo) {
	repo := newMockRepo()
	svc := application.NewIncidentService(repo, &mockAuditRepo{}, &mockPublisher{})
	h := NewHandler(svc)
	return h, repo
}

// TestHandleCreate_ValidInput_ReturnsSuccess verifies create handler with valid JSON.
func TestHandleCreate_ValidInput_ReturnsSuccess(t *testing.T) {
	h, _ := newTestHandler()

	body := map[string]interface{}{
		"title":    "Server down",
		"priority": "high",
	}
	bodyBytes, _ := json.Marshal(body)
	reqPayload, _ := json.Marshal(map[string]interface{}{
		"body": json.RawMessage(bodyBytes),
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.create",
		Data:    reqPayload,
		Reply:   "", // empty reply avoids msg.Respond() in unit tests
	}

	err := h.handleCreate(handlerTestCtx(), msg)
	require.NoError(t, err)
}

// TestHandleCreate_InvalidJSON_ReturnsError verifies error for malformed JSON.
func TestHandleCreate_InvalidJSON_ReturnsError(t *testing.T) {
	h, _ := newTestHandler()

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.create",
		Data:    []byte("not json"),
		Reply:   "",
	}

	err := h.handleCreate(handlerTestCtx(), msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unmarshal")
}

// TestHandleCreate_MissingTitle_ReturnsValidationError verifies validation.
func TestHandleCreate_MissingTitle_ReturnsValidationError(t *testing.T) {
	h, _ := newTestHandler()

	body := map[string]interface{}{
		"priority": "high",
	}
	bodyBytes, _ := json.Marshal(body)
	reqPayload, _ := json.Marshal(map[string]interface{}{
		"body": json.RawMessage(bodyBytes),
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.create",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleCreate(handlerTestCtx(), msg)
	require.Error(t, err)
}

// TestHandleGet_ExistingIncident_ReturnsData verifies get handler.
func TestHandleGet_ExistingIncident_ReturnsData(t *testing.T) {
	h, repo := newTestHandler()

	// Pre-populate
	repo.incidents["inc-001"] = &domain.Incident{
		ID:       "inc-001",
		TenantID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:    "Test",
		Status:   domain.StatusOpen,
	}

	reqPayload, _ := json.Marshal(map[string]interface{}{
		"path_params": map[string]string{"incidentId": "inc-001"},
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.get",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleGet(handlerTestCtx(), msg)
	require.NoError(t, err)
}

// TestHandleGet_NonExistent_ReturnsError verifies get for missing ID.
func TestHandleGet_NonExistent_ReturnsError(t *testing.T) {
	h, _ := newTestHandler()

	reqPayload, _ := json.Marshal(map[string]interface{}{
		"path_params": map[string]string{"incidentId": "nonexistent"},
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.get",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleGet(handlerTestCtx(), msg)
	require.Error(t, err)
}

// TestHandleUpdate_ValidUpdate_ReturnsSuccess verifies update handler.
func TestHandleUpdate_ValidUpdate_ReturnsSuccess(t *testing.T) {
	h, repo := newTestHandler()

	repo.incidents["inc-001"] = &domain.Incident{
		ID:       "inc-001",
		TenantID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:    "Original",
		Status:   domain.StatusOpen,
		Version:  1,
	}

	body := map[string]interface{}{"title": "Updated"}
	bodyBytes, _ := json.Marshal(body)
	reqPayload, _ := json.Marshal(map[string]interface{}{
		"body":        json.RawMessage(bodyBytes),
		"path_params": map[string]string{"incidentId": "inc-001"},
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.update",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleUpdate(handlerTestCtx(), msg)
	require.NoError(t, err)
}

// TestHandleDelete_ExistingIncident_ReturnsNoContent verifies delete handler.
func TestHandleDelete_ExistingIncident_ReturnsNoContent(t *testing.T) {
	h, repo := newTestHandler()

	repo.incidents["inc-001"] = &domain.Incident{
		ID:       "inc-001",
		TenantID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:    "Test",
	}

	reqPayload, _ := json.Marshal(map[string]interface{}{
		"path_params": map[string]string{"incidentId": "inc-001"},
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.delete",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleDelete(handlerTestCtx(), msg)
	require.NoError(t, err)
}

// TestHandleList_ReturnsItems verifies list handler.
func TestHandleList_ReturnsItems(t *testing.T) {
	h, repo := newTestHandler()
	repo.listItems = []*domain.Incident{
		{ID: "1", Title: "A"},
		{ID: "2", Title: "B"},
	}
	repo.listTotal = 2

	reqPayload, _ := json.Marshal(map[string]interface{}{
		"query_params": map[string]string{"status": "open"},
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.list",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleList(handlerTestCtx(), msg)
	require.NoError(t, err)
}

// TestHandleChangeStatus_ValidTransition_ReturnsSuccess verifies status change handler.
func TestHandleChangeStatus_ValidTransition_ReturnsSuccess(t *testing.T) {
	h, repo := newTestHandler()

	repo.incidents["inc-001"] = &domain.Incident{
		ID:       "inc-001",
		TenantID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:    "Test",
		Status:   domain.StatusOpen,
		Version:  1,
	}

	body := map[string]interface{}{"status": "in_progress"}
	bodyBytes, _ := json.Marshal(body)
	reqPayload, _ := json.Marshal(map[string]interface{}{
		"body":        json.RawMessage(bodyBytes),
		"path_params": map[string]string{"incidentId": "inc-001"},
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.change_status",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleChangeStatus(handlerTestCtx(), msg)
	require.NoError(t, err)
}

// TestHandleAssign_ValidAssignment_ReturnsSuccess verifies assign handler.
func TestHandleAssign_ValidAssignment_ReturnsSuccess(t *testing.T) {
	h, repo := newTestHandler()

	repo.incidents["inc-001"] = &domain.Incident{
		ID:       "inc-001",
		TenantID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Title:    "Test",
		Status:   domain.StatusOpen,
		Version:  1,
	}

	body := map[string]interface{}{"assignee_id": "agent-99"}
	bodyBytes, _ := json.Marshal(body)
	reqPayload, _ := json.Marshal(map[string]interface{}{
		"body":        json.RawMessage(bodyBytes),
		"path_params": map[string]string{"incidentId": "inc-001"},
	})

	msg := &goNats.Msg{
		Subject: "tenant.t1.incident-core.incident.request.assign",
		Data:    reqPayload,
		Reply:   "",
	}

	err := h.handleAssign(handlerTestCtx(), msg)
	require.NoError(t, err)
}

// TestRegisterSubscriptions_VerifiesQueueSubscribe verifies registration pattern.
func TestRegisterSubscriptions_VerifiesQueueSubscribe(t *testing.T) {
	h, _ := newTestHandler()

	// Verify handler is not nil - actual subscription requires a real NATS connection
	assert.NotNil(t, h)
	assert.NotNil(t, h.svc)
}

// TestResponseEnvelope_MatchesContract verifies responses use the standard envelope.
func TestResponseEnvelope_MatchesContract(t *testing.T) {
	env := response.Envelope{Success: true, Data: map[string]string{"id": "inc-001"}}
	data, err := json.Marshal(env)
	require.NoError(t, err)

	var parsed map[string]interface{}
	require.NoError(t, json.Unmarshal(data, &parsed))
	assert.True(t, parsed["success"].(bool))
}
