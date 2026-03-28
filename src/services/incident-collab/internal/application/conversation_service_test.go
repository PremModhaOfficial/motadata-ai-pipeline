// Package application tests for incident-collab conversation operations.
// [traces-to: US-INC-04.1.01, US-INC-04.1.02, US-INC-04.1.03, US-INC-04.1.04, US-INC-04.1.08]
package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "github.com/motadata/platform/pkg/errors"
	"github.com/motadata/platform/pkg/tenant"
	"github.com/motadata/platform/services/incident-collab/internal/domain"
)

// --- Mock Conversation Repo ---

type mockConversationRepo struct {
	entries map[string]*domain.ConversationEntry
}

func newMockConversationRepo() *mockConversationRepo {
	return &mockConversationRepo{entries: make(map[string]*domain.ConversationEntry)}
}

func (m *mockConversationRepo) Create(_ context.Context, entry *domain.ConversationEntry) error {
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockConversationRepo) GetByID(_ context.Context, id string) (*domain.ConversationEntry, error) {
	e, ok := m.entries[id]
	if !ok {
		return nil, apperrors.NewNotFound("conversation", id)
	}
	return e, nil
}

func (m *mockConversationRepo) Update(_ context.Context, entry *domain.ConversationEntry) error {
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockConversationRepo) SoftDelete(_ context.Context, id string) error {
	if e, ok := m.entries[id]; ok {
		e.IsDeleted = true
	}
	return nil
}

func (m *mockConversationRepo) ListByIncident(_ context.Context, incidentID string) ([]domain.ConversationEntry, error) {
	var result []domain.ConversationEntry
	for _, e := range m.entries {
		if e.IncidentID == incidentID && !e.IsDeleted {
			result = append(result, *e)
		}
	}
	return result, nil
}

// --- Mock Collab Publisher ---

type mockCollabPublisher struct {
	conversationAdded   int
	conversationUpdated int
	conversationDeleted int
}

func (m *mockCollabPublisher) PublishConversationAdded(_ context.Context, _ *domain.ConversationEntry) error {
	m.conversationAdded++
	return nil
}
func (m *mockCollabPublisher) PublishConversationUpdated(_ context.Context, _ *domain.ConversationEntry) error {
	m.conversationUpdated++
	return nil
}
func (m *mockCollabPublisher) PublishConversationDeleted(_ context.Context, _, _, _ string) error {
	m.conversationDeleted++
	return nil
}
func (m *mockCollabPublisher) PublishWorklogAdded(_ context.Context, _ *domain.WorklogEntry) error {
	return nil
}
func (m *mockCollabPublisher) PublishWorklogUpdated(_ context.Context, _ *domain.WorklogEntry) error {
	return nil
}
func (m *mockCollabPublisher) PublishWorklogDeleted(_ context.Context, _, _, _ string) error {
	return nil
}
func (m *mockCollabPublisher) PublishWatcherAdded(_ context.Context, _ *domain.Watcher) error {
	return nil
}
func (m *mockCollabPublisher) PublishWatcherRemoved(_ context.Context, _, _, _ string) error {
	return nil
}
func (m *mockCollabPublisher) PublishTaskCreated(_ context.Context, _ *domain.Task) error {
	return nil
}
func (m *mockCollabPublisher) PublishTaskUpdated(_ context.Context, _ *domain.Task) error {
	return nil
}
func (m *mockCollabPublisher) PublishTaskDeleted(_ context.Context, _, _, _ string) error {
	return nil
}
func (m *mockCollabPublisher) PublishTaskTransitioned(_ context.Context, _ *domain.Task, _, _ domain.TaskStatus) error {
	return nil
}

// --- Helpers ---

func collabTestCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-001")
	ctx = tenant.WithRoles(ctx, []string{"agent"})
	return ctx
}

func endUserCtx() context.Context {
	ctx := context.Background()
	ctx = tenant.WithTenantID(ctx, "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	ctx = tenant.WithUserID(ctx, "user-002")
	ctx = tenant.WithRoles(ctx, []string{"end_user"})
	return ctx
}

// --- Tests ---

// TestConversationAdd_HappyPath verifies adding a conversation entry.
// [traces-to: US-INC-04.1.01]
func TestConversationAdd_HappyPath(t *testing.T) {
	repo := newMockConversationRepo()
	pub := &mockCollabPublisher{}
	svc := NewConversationService(repo, pub)

	entry := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryPublicReply,
		Content:    "This is a reply",
	}

	result, err := svc.Add(collabTestCtx(), entry)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, "user-001", result.AuthorID)
	assert.Equal(t, 1, result.Version)
	assert.Equal(t, 1, pub.conversationAdded)
}

// TestConversationAdd_MissingContent verifies validation for empty content.
// [traces-to: US-INC-04.1.01]
func TestConversationAdd_MissingContent(t *testing.T) {
	repo := newMockConversationRepo()
	svc := NewConversationService(repo, nil)

	entry := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryPublicReply,
	}

	_, err := svc.Add(collabTestCtx(), entry)
	require.Error(t, err)
	assert.True(t, apperrors.Is(err, apperrors.ErrValidation))
}

// TestConversationAdd_InvalidEntryType verifies validation for bad entry type.
// [traces-to: US-INC-04.1.01]
func TestConversationAdd_InvalidEntryType(t *testing.T) {
	repo := newMockConversationRepo()
	svc := NewConversationService(repo, nil)

	entry := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  "BadType",
		Content:    "test",
	}

	_, err := svc.Add(collabTestCtx(), entry)
	require.Error(t, err)
}

// TestConversationUpdate_HappyPath verifies updating own entry.
// [traces-to: US-INC-04.1.02]
func TestConversationUpdate_HappyPath(t *testing.T) {
	repo := newMockConversationRepo()
	pub := &mockCollabPublisher{}
	svc := NewConversationService(repo, pub)

	entry := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryPublicReply,
		Content:    "Original",
	}
	created, err := svc.Add(collabTestCtx(), entry)
	require.NoError(t, err)

	updated, err := svc.Update(collabTestCtx(), created.ID, "Edited content")
	require.NoError(t, err)
	assert.Equal(t, "Edited content", updated.Content)
	assert.True(t, updated.IsEdited)
	assert.Equal(t, 2, updated.Version)
	assert.Equal(t, 1, pub.conversationUpdated)
}

// TestConversationUpdate_ForbiddenForOtherUser verifies edit restriction.
// [traces-to: US-INC-04.1.02]
func TestConversationUpdate_ForbiddenForOtherUser(t *testing.T) {
	repo := newMockConversationRepo()
	svc := NewConversationService(repo, nil)

	entry := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryPublicReply,
		Content:    "Original",
	}
	created, err := svc.Add(collabTestCtx(), entry)
	require.NoError(t, err)

	// Different user context
	otherCtx := endUserCtx()
	_, err = svc.Update(otherCtx, created.ID, "Hacked!")
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrForbidden.Code, appErr.Code)
}

// TestConversationDelete_HappyPath verifies soft-deleting own entry.
// [traces-to: US-INC-04.1.03]
func TestConversationDelete_HappyPath(t *testing.T) {
	repo := newMockConversationRepo()
	pub := &mockCollabPublisher{}
	svc := NewConversationService(repo, pub)

	entry := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryPublicReply,
		Content:    "To delete",
	}
	created, err := svc.Add(collabTestCtx(), entry)
	require.NoError(t, err)

	err = svc.Delete(collabTestCtx(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, pub.conversationDeleted)
}

// TestConversationDelete_ForbiddenForOtherUser verifies delete restriction.
// [traces-to: US-INC-04.1.03]
func TestConversationDelete_ForbiddenForOtherUser(t *testing.T) {
	repo := newMockConversationRepo()
	svc := NewConversationService(repo, nil)

	entry := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryPublicReply,
		Content:    "My entry",
	}
	created, err := svc.Add(collabTestCtx(), entry)
	require.NoError(t, err)

	err = svc.Delete(endUserCtx(), created.ID)
	require.Error(t, err)
}

// TestConversationList_FiltersByVisibility verifies agents see all, end users see public only.
// [traces-to: US-INC-04.1.04, US-INC-04.1.08]
func TestConversationList_FiltersByVisibility(t *testing.T) {
	repo := newMockConversationRepo()
	svc := NewConversationService(repo, nil)

	// Add a public reply and an internal note
	pub := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryPublicReply,
		Content:    "Public reply",
	}
	_, err := svc.Add(collabTestCtx(), pub)
	require.NoError(t, err)

	note := &domain.ConversationEntry{
		IncidentID: "inc-001",
		EntryType:  domain.EntryInternalNote,
		Content:    "Internal note",
	}
	_, err = svc.Add(collabTestCtx(), note)
	require.NoError(t, err)

	// Agent sees both
	agentEntries, err := svc.List(collabTestCtx(), "inc-001")
	require.NoError(t, err)
	assert.Len(t, agentEntries, 2)

	// End user sees only public reply
	endUserEntries, err := svc.List(endUserCtx(), "inc-001")
	require.NoError(t, err)
	assert.Len(t, endUserEntries, 1)
	assert.Equal(t, domain.EntryPublicReply, endUserEntries[0].EntryType)
}
