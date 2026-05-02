package biz

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Tenant represents a multi-tenant organization.
type Tenant struct {
	ID         int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantCode string         `gorm:"column:tenant_code;type:varchar(50);not null;uniqueIndex" json:"tenant_code"`
	TenantName string         `gorm:"column:tenant_name;type:varchar(200);not null" json:"tenant_name"`
	Contact    string         `gorm:"column:contact;type:varchar(100)" json:"contact"`
	Phone      string         `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Status     int32          `gorm:"column:status;default:1" json:"status"`
	Version    int32          `gorm:"column:version;default:1" json:"version"`
	CreatedAt  time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

// TableName specifies the table name for Tenant.
func (Tenant) TableName() string {
	return "tenant"
}

// TenantUseCase contains business logic for tenant management.
type TenantUseCase struct {
	repo TenantRepo
}

// NewTenantUseCase creates a new TenantUseCase.
func NewTenantUseCase(repo TenantRepo) *TenantUseCase {
	return &TenantUseCase{repo: repo}
}

// Create validates and creates a new tenant.
func (uc *TenantUseCase) Create(ctx context.Context, t *Tenant) error {
	if t.TenantCode == "" {
		return ErrTenantCodeReq
	}
	if t.TenantName == "" {
		return ErrTenantNameReq
	}
	existing, _ := uc.repo.FindByCode(ctx, t.TenantCode)
	if existing != nil {
		return ErrTenantCodeExists
	}
	return uc.repo.Create(ctx, t)
}

// Update validates and updates an existing tenant.
func (uc *TenantUseCase) Update(ctx context.Context, t *Tenant) error {
	if t.ID == 0 {
		return ErrTenantIDReq
	}
	return uc.repo.Update(ctx, t)
}

// Get retrieves a tenant by ID.
func (uc *TenantUseCase) Get(ctx context.Context, id int64) (*Tenant, error) {
	if id <= 0 {
		return nil, ErrInvalidTenantID
	}
	return uc.repo.FindById(ctx, id)
}

// List retrieves a paginated list of tenants.
func (uc *TenantUseCase) List(ctx context.Context, page, pageSize int32) ([]*Tenant, int32, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.List(ctx, page, pageSize)
}
