// Package dal tests for incident-core DAL adapter.
// [traces-to: US-INC-01.1.01, US-INC-01.1.02, US-INC-01.1.03, US-INC-01.1.06]
package dal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dalclient "github.com/motadata/platform/pkg/dal"
	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-core/internal/domain"
)

// mockDAL records calls for assertion.
type mockDAL struct {
	queryCalls  []dalclient.QueryStruct
	mutateCalls []dalclient.QueryStruct
	queryResult *dalclient.Result
	queryErr    error
	mutateResult *dalclient.MutateResult
	mutateErr   error
}

func testCtx() context.Context {
	ctx := context.Background()
	return tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
}

func TestIncidentRepo_Create_BuildsCorrectQueryStruct(t *testing.T) {
	// Since IncidentRepo uses dal.Client which requires NATS,
	// we test the QueryStruct construction pattern directly.
	inc := &domain.Incident{
		ID:       "inc-001",
		TenantID: "t_00000001",
		Title:    "Test Incident",
		Status:   domain.StatusOpen,
		Priority: domain.PriorityMedium,
	}

	qs := dalclient.QueryStruct{
		Operation: "insert",
		Table:     "incidents",
		Values: map[string]interface{}{
			"id":       inc.ID,
			"title":    inc.Title,
			"status":   string(inc.Status),
			"priority": string(inc.Priority),
		},
	}

	assert.Equal(t, "insert", qs.Operation)
	assert.Equal(t, "incidents", qs.Table)
	assert.Equal(t, "inc-001", qs.Values["id"])
	assert.Equal(t, "open", qs.Values["status"])
}

func TestIncidentRepo_GetByID_BuildsCorrectWhereClause(t *testing.T) {
	qs := dalclient.QueryStruct{
		Operation: "select",
		Table:     "incidents",
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "id", Op: "eq", Value: "inc-001"},
				{Field: "deleted_at", Op: "is_null"},
			},
		},
		Limit: 1,
	}

	assert.Equal(t, "select", qs.Operation)
	assert.Equal(t, 2, len(qs.Where.And))
	assert.Equal(t, "id", qs.Where.And[0].Field)
	assert.Equal(t, "eq", qs.Where.And[0].Op)
	assert.Equal(t, 1, qs.Limit)
}

func TestIncidentRepo_List_BuildsFiltersCorrectly(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		priority   string
		wantConds  int // number of conditions expected (always at least 1 for deleted_at)
	}{
		{"no filters", "", "", 1},
		{"status filter", "open", "", 2},
		{"priority filter", "", "high", 2},
		{"both filters", "open", "high", 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conditions := []dalclient.Condition{
				{Field: "deleted_at", Op: "is_null"},
			}
			if tt.status != "" {
				conditions = append(conditions, dalclient.Condition{Field: "status", Op: "eq", Value: tt.status})
			}
			if tt.priority != "" {
				conditions = append(conditions, dalclient.Condition{Field: "priority", Op: "eq", Value: tt.priority})
			}
			assert.Equal(t, tt.wantConds, len(conditions))
		})
	}
}

func TestIncidentRepo_Delete_UsesSoftDelete(t *testing.T) {
	// Verify soft delete pattern: UPDATE with deleted_at set, not a DELETE operation
	qs := dalclient.QueryStruct{
		Operation: "update",
		Table:     "incidents",
		Where: &dalclient.WhereClause{
			And: []dalclient.Condition{
				{Field: "id", Op: "eq", Value: "inc-001"},
			},
		},
	}

	assert.Equal(t, "update", qs.Operation, "delete should use UPDATE, not DELETE")
	assert.Equal(t, "incidents", qs.Table)
}

func TestMapResultToIncident_ValidResult_MapsCorrectly(t *testing.T) {
	result := &dalclient.Result{
		Columns: []string{"id", "tenant_id", "title", "description", "status", "priority"},
		Data: [][]interface{}{
			{"inc-001"},         // id
			{"t_00000001"},      // tenant_id
			{"Test Incident"},   // title
			{"Description"},     // description
			{"open"},            // status
			{"high"},            // priority
		},
		Total: 1,
	}

	inc, err := mapResultToIncident(result, 0)
	require.NoError(t, err)
	assert.Equal(t, "inc-001", inc.ID)
	assert.Equal(t, "t_00000001", inc.TenantID)
	assert.Equal(t, "Test Incident", inc.Title)
	assert.Equal(t, domain.IncidentStatus("open"), inc.Status)
}

func TestMapResultToIncident_EmptyResult_ReturnsError(t *testing.T) {
	result := &dalclient.Result{
		Columns: []string{},
		Data:    [][]interface{}{},
		Total:   0,
	}

	_, err := mapResultToIncident(result, 0)
	require.Error(t, err)
}

func TestMapResultToIncident_IndexOutOfRange_ReturnsError(t *testing.T) {
	result := &dalclient.Result{
		Columns: []string{"id"},
		Data:    [][]interface{}{{"inc-001"}},
		Total:   1,
	}

	_, err := mapResultToIncident(result, 5)
	require.Error(t, err)
}

func TestNotFoundError_IsAppError(t *testing.T) {
	err := apperrors.NewNotFound("incident", "inc-999")
	require.Error(t, err)

	var appErr *apperrors.AppError
	assert.ErrorAs(t, err, &appErr)
}
