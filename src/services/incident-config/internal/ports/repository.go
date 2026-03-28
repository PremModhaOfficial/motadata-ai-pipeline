// Package ports defines interfaces for incident-config adapters.
// [traces-to: US-INC-02.1.01, US-INC-03.1.01]
package ports

import (
	"context"

	dalclient "github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// CategoryRepository defines data access for categories via DAL.
type CategoryRepository interface {
	Create(ctx context.Context, node *domain.CategoryNode) error
	GetByID(ctx context.Context, id string) (*domain.CategoryNode, error)
	Update(ctx context.Context, node *domain.CategoryNode) error
	List(ctx context.Context, filter *domain.CategoryFilter) (*dalclient.Result, error)
	ListAll(ctx context.Context) ([]domain.CategoryNode, error)
	HasChildren(ctx context.Context, id string) (bool, error)
	Reorder(ctx context.Context, items []domain.ReorderItem) error
	GetSetting(ctx context.Context, key string) (*domain.CategorySetting, error)
	UpdateSetting(ctx context.Context, key, value, updatedBy string) error
}

// CustomFieldRepository defines data access for custom fields via DAL.
type CustomFieldRepository interface {
	Create(ctx context.Context, def *domain.CustomFieldDefinition) error
	GetByID(ctx context.Context, id string) (*domain.CustomFieldDefinition, error)
	Update(ctx context.Context, def *domain.CustomFieldDefinition) error
	List(ctx context.Context) ([]domain.CustomFieldDefinition, error)
	Reorder(ctx context.Context, items []domain.ReorderItem) error
	ManageDropdownOptions(ctx context.Context, fieldID string, opts []domain.DropdownOption) error
}
