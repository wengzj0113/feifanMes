package biz

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// MaterialSpecJSON is a map for JSON specification fields.
type MaterialSpecJSON map[string]interface{}

// Material represents a material/item master record within a tenant.
type Material struct {
	ID              int64            `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantId        int64            `gorm:"column:tenant_id;not null;uniqueIndex:uk_tenant_material_code" json:"tenant_id"`
	MaterialCode    string           `gorm:"column:material_code;type:varchar(64);not null;uniqueIndex:uk_tenant_material_code" json:"material_code"`
	MaterialName    string           `gorm:"column:material_name;type:varchar(200);not null" json:"material_name"`
	Category        string           `gorm:"column:category;type:varchar(64)" json:"category"`
	MaterialType    int32            `gorm:"column:material_type;type:tinyint" json:"material_type"`
	CategoryPath    string           `gorm:"column:category_path;type:varchar(200)" json:"category_path"`
	Unit            string           `gorm:"column:unit;type:varchar(10)" json:"unit"`
	UnitWeight      float64          `gorm:"column:unit_weight;type:decimal(12,4)" json:"unit_weight"`
	WeightUnit      string           `gorm:"column:weight_unit;type:varchar(10)" json:"weight_unit"`
	Specification   string           `gorm:"column:specification;type:varchar(200)" json:"specification"`
	SpecJSON        MaterialSpecJSON `gorm:"column:spec_json;type:json" json:"spec_json"`
	SupplierId      int64            `gorm:"column:supplier_id" json:"supplier_id"`
	LeadTimeDays    int32            `gorm:"column:lead_time_days;type:int" json:"lead_time_days"`
	MinStockQty     float64          `gorm:"column:min_stock_qty;type:decimal(14,4)" json:"min_stock_qty"`
	MaxStockQty     float64          `gorm:"column:max_stock_qty;type:decimal(14,4)" json:"max_stock_qty"`
	SafetyStockQty  float64          `gorm:"column:safety_stock_qty;type:decimal(14,4)" json:"safety_stock_qty"`
	IsBatchManaged  bool             `gorm:"column:is_batch_managed;type:tinyint(1)" json:"is_batch_managed"`
	ImageURL        string           `gorm:"column:image_url;type:varchar(500)" json:"image_url"`
	Status          int32            `gorm:"column:status;type:tinyint;default:1" json:"status"`
	Version         int32            `gorm:"column:version;default:0" json:"version"`
	CreatedAt       time.Time        `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time        `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt   `gorm:"column:deleted_at;index" json:"-"`
}

// TableName specifies the table name for Material.
func (Material) TableName() string {
	return "material"
}

// MaterialUseCase contains business logic for material master data management.
type MaterialUseCase struct {
	repo MaterialRepo
}

// NewMaterialUseCase creates a new MaterialUseCase.
func NewMaterialUseCase(repo MaterialRepo) *MaterialUseCase {
	return &MaterialUseCase{repo: repo}
}

// Create validates and creates a new material.
func (uc *MaterialUseCase) Create(ctx context.Context, m *Material) error {
	if m.MaterialCode == "" {
		return ErrMaterialCodeReq
	}
	if m.MaterialName == "" {
		return ErrMaterialNameReq
	}
	if m.TenantId == 0 {
		return ErrTenantIDReq
	}
	existing, _ := uc.repo.FindByCode(ctx, m.TenantId, m.MaterialCode)
	if existing != nil {
		return ErrMaterialCodeExists
	}
	return uc.repo.Create(ctx, m)
}

// Update validates and updates an existing material.
func (uc *MaterialUseCase) Update(ctx context.Context, m *Material) error {
	if m.ID == 0 {
		return ErrMaterialIDReq
	}
	return uc.repo.Update(ctx, m)
}

// Get retrieves a material by ID.
func (uc *MaterialUseCase) Get(ctx context.Context, id int64) (*Material, error) {
	if id <= 0 {
		return nil, ErrInvalidMaterialID
	}
	return uc.repo.FindById(ctx, id)
}

// GetByCode retrieves a material by tenant and code.
func (uc *MaterialUseCase) GetByCode(ctx context.Context, tenantId int64, code string) (*Material, error) {
	if code == "" {
		return nil, ErrMaterialCodeReq
	}
	return uc.repo.FindByCode(ctx, tenantId, code)
}

// Delete soft-deletes a material.
func (uc *MaterialUseCase) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidMaterialID
	}
	return uc.repo.Delete(ctx, id)
}

// List retrieves a paginated list of materials for a tenant with optional keyword search.
func (uc *MaterialUseCase) List(ctx context.Context, tenantId int64, keyword string, category string, page, pageSize int32) ([]*Material, int32, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.List(ctx, tenantId, keyword, category, page, pageSize)
}

// Search performs a full-text-like search across material code and name.
func (uc *MaterialUseCase) Search(ctx context.Context, tenantId int64, q string, page, pageSize int32) ([]*Material, int32, error) {
	return uc.repo.Search(ctx, tenantId, q, page, pageSize)
}
