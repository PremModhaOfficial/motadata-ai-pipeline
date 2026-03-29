// Package application provides department management for the identity service.
// [traces-to: US-FND-02.5.01, US-FND-02.5.02, US-FND-02.5.03, US-FND-02.5.04, US-FND-02.5.05]
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/motadata/platform/services/identity-service/internal/ports"
)

// DepartmentService handles department hierarchy operations.
type DepartmentService struct {
	departmentRepo ports.DepartmentRepository
}

// NewDepartmentService creates a new DepartmentService.
func NewDepartmentService(departmentRepo ports.DepartmentRepository) *DepartmentService {
	return &DepartmentService{departmentRepo: departmentRepo}
}

// CreateDepartment creates a new department.
func (s *DepartmentService) CreateDepartment(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, ok := data["id"]; !ok {
		data["id"] = uuid.New().String()
	}
	data["tenant_id"] = tenantID
	data["created_at"] = now
	data["updated_at"] = now
	data["version"] = 1

	result, err := s.departmentRepo.Create(ctx, tenantID, data)
	if err != nil {
		return nil, fmt.Errorf("create department: %w", err)
	}
	return result, nil
}

// GetDepartment retrieves a department by ID.
func (s *DepartmentService) GetDepartment(ctx context.Context, tenantID, departmentID string) ([]byte, error) {
	result, err := s.departmentRepo.GetByID(ctx, tenantID, departmentID)
	if err != nil {
		return nil, fmt.Errorf("get department: %w", err)
	}
	return result, nil
}

// UpdateDepartment updates department fields.
func (s *DepartmentService) UpdateDepartment(ctx context.Context, tenantID, departmentID string, data map[string]interface{}) ([]byte, error) {
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	version := 0
	if v, ok := data["version"]; ok {
		if vi, ok2 := v.(int); ok2 {
			version = vi
		}
		delete(data, "version")
	}
	result, err := s.departmentRepo.Update(ctx, tenantID, departmentID, data, version)
	if err != nil {
		return nil, fmt.Errorf("update department: %w", err)
	}
	return result, nil
}

// DeleteDepartment soft-deletes a department.
func (s *DepartmentService) DeleteDepartment(ctx context.Context, tenantID, departmentID string) error {
	_, err := s.departmentRepo.Delete(ctx, tenantID, departmentID)
	if err != nil {
		return fmt.Errorf("delete department: %w", err)
	}
	return nil
}

// Tree retrieves the department hierarchy tree.
func (s *DepartmentService) Tree(ctx context.Context, tenantID string) ([]byte, error) {
	result, err := s.departmentRepo.Tree(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("department tree: %w", err)
	}
	return result, nil
}
