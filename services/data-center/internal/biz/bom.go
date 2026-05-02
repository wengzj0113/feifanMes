package biz

import (
	"time"
)

// BOM represents Bill of Materials.
type BOM struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	TenantID    int64     `json:"tenant_id"`
	ProductID   int64     `json:"product_id"`
	BOMNo       string    `json:"bom_no"`
	Version     string    `json:"version"`
	Status      int8      `json:"status"`
	EffectiveAt time.Time `json:"effective_at"`
	ExpiredAt   *time.Time `json:"expired_at"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// BOMLine represents a line item in BOM.
type BOMLine struct {
	ID        int64   `json:"id" gorm:"primaryKey"`
	BOMID     int64   `json:"bom_id"`
	MaterialID int64  `json:"material_id"`
	Quantity   float64 `json:"quantity"`
	Unit       string  `json:"unit"`
	SortOrder  int32   `json:"sort_order"`
	Remark     string  `json:"remark"`
}

// TableName for GORM.
func (BOM) TableName() string      { return "bom" }
func (BOMLine) TableName() string  { return "bom_line" }
