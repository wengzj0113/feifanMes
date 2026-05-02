package biz

import (
	"context"
	"fmt"
	"time"
)

// Material represents a material entity.
type Material struct {
	ID        int64  `json:"id"`
	TenantID  int64  `json:"tenant_id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Spec      string `json:"spec"`
	Unit      string `json:"unit"`
	Category  string `json:"category"`
	Status    int8   `json:"status"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// MaterialService handles material business logic.
type MaterialService struct {
	repo MaterialRepo
}

// NewMaterialService creates a new MaterialService.
func NewMaterialService(repo MaterialRepo) *MaterialService {
	return &MaterialService{repo: repo}
}

// List retrieves materials with pagination and keyword search.
func (s *MaterialService) List(ctx context.Context, tenantID int64, keyword string, page, pageSize int32) ([]*Material, int32, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.List(ctx, tenantID, keyword, page, pageSize)
}

// Create creates a new material.
func (s *MaterialService) Create(ctx context.Context, tenantID int64, m *Material) error {
	if m.Code == "" {
		return fmt.Errorf("%w: material code is required", ErrInvalidInput)
	}
	if m.Name == "" {
		return fmt.Errorf("%w: material name is required", ErrInvalidInput)
	}
	now := time.Now()
	m.CreatedAt = now.Format("2006-01-02 15:04:05")
	m.UpdatedAt = now.Format("2006-01-02 15:04:05")
	m.Status = 1
	return s.repo.Create(ctx, tenantID, m)
}

// Update updates an existing material.
func (s *MaterialService) Update(ctx context.Context, tenantID int64, m *Material) error {
	if m.ID == 0 {
		return fmt.Errorf("%w: material id is required", ErrInvalidInput)
	}
	m.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	return s.repo.Update(ctx, tenantID, m)
}

// Delete soft-deletes a material.
func (s *MaterialService) Delete(ctx context.Context, tenantID, id int64) error {
	return s.repo.Delete(ctx, tenantID, id)
}
