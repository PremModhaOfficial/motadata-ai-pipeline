// Package ports defines the port interfaces for incident-config-service.
// [traces-to: scaffold]
// [traces-to: US-INC-02.1.01]
// [traces-to: US-INC-02.1.02]
// [traces-to: US-INC-02.1.03]
// [traces-to: US-INC-02.1.04]
// [traces-to: US-INC-02.1.05]
// [traces-to: US-INC-02.1.06]
// [traces-to: US-INC-02.2.04]
// [traces-to: US-INC-03.1.01]
// [traces-to: US-INC-03.1.02]
// [traces-to: US-INC-03.1.03]
// [traces-to: US-INC-03.1.04]
// [traces-to: US-INC-03.1.05]
// [traces-to: US-INC-03.1.06]
package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/motadata/platform/services/incident-config/internal/domain"
)

// CategoryStorer defines the repository interface for Category.
type CategoryStorer interface {
	Create(ctx context.Context, tx pgx.Tx, cat *domain.Category) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Category, error)
	ExistsByNameAndParent(ctx context.Context, tx pgx.Tx, name string, parentID *uuid.UUID) (bool, error)
	Update(ctx context.Context, tx pgx.Tx, cat *domain.Category) error
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	ListAll(ctx context.Context, tx pgx.Tx) ([]*domain.Category, error)
	ListChildren(ctx context.Context, tx pgx.Tx, parentID uuid.UUID) ([]*domain.Category, error)
	UpdatePath(ctx context.Context, tx pgx.Tx, id uuid.UUID, newPath string, newDepth int, newParentID *uuid.UUID) error
	ListDescendants(ctx context.Context, tx pgx.Tx, pathPrefix string) ([]*domain.Category, error)
	SetArchived(ctx context.Context, tx pgx.Tx, id uuid.UUID, archived bool, version int) error
	List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error)
	MoveSubtree(ctx context.Context, tx pgx.Tx, id uuid.UUID, newParentID *uuid.UUID) error
}

// CustomFieldStorer defines the repository interface for CustomField.
type CustomFieldStorer interface {
	Create(ctx context.Context, tx pgx.Tx, field *domain.CustomField) error
	GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.CustomField, error)
	ExistsByFieldKey(ctx context.Context, tx pgx.Tx, fieldKey string) (bool, error)
	Update(ctx context.Context, tx pgx.Tx, field *domain.CustomField) error
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	Restore(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	List(ctx context.Context, tx pgx.Tx, queryJSON []byte) ([]byte, error)
	ListActive(ctx context.Context, tx pgx.Tx) ([]*domain.CustomField, error)
	Reorder(ctx context.Context, tx pgx.Tx, fieldIDs []uuid.UUID) error
}

// DropdownOptionStorer defines the repository interface for DropdownOption.
type DropdownOptionStorer interface {
	Create(ctx context.Context, tx pgx.Tx, opt *domain.DropdownOption) error
	Update(ctx context.Context, tx pgx.Tx, opt *domain.DropdownOption) error
	SoftDelete(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int) error
	ListByField(ctx context.Context, tx pgx.Tx, fieldID uuid.UUID, queryJSON []byte) ([]byte, error)
}

// CategorySettingStorer defines the repository interface for CategorySetting.
type CategorySettingStorer interface {
	Get(ctx context.Context, tx pgx.Tx) (*domain.CategorySetting, error)
	Upsert(ctx context.Context, tx pgx.Tx, setting *domain.CategorySetting) error
}
