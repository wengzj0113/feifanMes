package data

import (
	"context"
	"fmt"

	"feifanMES/services/data-center/internal/biz"

	"gorm.io/gorm"
)

// materialModel is the GORM model for the material table.
type materialModel struct {
	ID         int64  `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID   int64  `gorm:"column:tenant_id;not null;index"`
	Code       string `gorm:"column:material_code;type:varchar(64);not null"`
	Name       string `gorm:"column:material_name;type:varchar(200);not null"`
	Spec       string `gorm:"column:specification;type:varchar(200)"`
	Category   string `gorm:"column:category;type:varchar(64)"`
	Unit       string `gorm:"column:unit;type:varchar(20)"`
	Status     int8   `gorm:"column:status;type:tinyint;default:1"`
	CreatedAt  string `gorm:"column:created_at;type:datetime"`
	UpdatedAt  string `gorm:"column:updated_at;type:datetime"`
}

func (materialModel) TableName() string {
	return "material"
}

func (m *materialModel) ToDomain() *biz.Material {
	if m == nil {
		return nil
	}
	return &biz.Material{
		ID:        m.ID,
		Code:      m.Code,
		Name:      m.Name,
		Spec:      m.Spec,
		Unit:      m.Unit,
		Category:  m.Category,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func fromDomainMaterial(m *biz.Material) *materialModel {
	return &materialModel{
		ID:        m.ID,
		TenantID:  m.TenantID,
		Code:      m.Code,
		Name:      m.Name,
		Spec:      m.Spec,
		Unit:      m.Unit,
		Category:  m.Category,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// materialRepo implements biz.MaterialRepo.
type materialRepo struct {
	data *Data
}

// NewMaterialRepo creates a new MaterialRepo.
func NewMaterialRepo(data *Data) biz.MaterialRepo {
	return &materialRepo{data: data}
}

func (r *materialRepo) List(ctx context.Context, tenantID int64, keyword string, page, pageSize int32) ([]*biz.Material, int32, error) {
	query := r.data.DB.WithContext(ctx).Model(&materialModel{}).
		Where("tenant_id = ?", tenantID)

	if keyword != "" {
		query = query.Where("material_code LIKE ? OR material_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count materials: %w", err)
	}

	offset := int((page - 1) * pageSize)
	var models []materialModel
	if err := query.Order("id DESC").Offset(offset).Limit(int(pageSize)).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("list materials: %w", err)
	}

	materials := make([]*biz.Material, 0, len(models))
	for i := range models {
		materials = append(materials, models[i].ToDomain())
	}
	return materials, int32(total), nil
}

func (r *materialRepo) Create(ctx context.Context, tenantID int64, m *biz.Material) error {
	model := fromDomainMaterial(m)
	model.TenantID = tenantID
	return r.data.DB.WithContext(ctx).Create(model).Error
}

func (r *materialRepo) Update(ctx context.Context, tenantID int64, m *biz.Material) error {
	return r.data.DB.WithContext(ctx).Model(&materialModel{}).
		Where("id = ? AND tenant_id = ?", m.ID, tenantID).
		Updates(map[string]interface{}{
			"material_code": m.Code,
			"material_name": m.Name,
			"specification": m.Spec,
			"category":      m.Category,
			"unit":          m.Unit,
			"status":        m.Status,
			"updated_at":    m.UpdatedAt,
		}).Error
}

func (r *materialRepo) Delete(ctx context.Context, tenantID, id int64) error {
	result := r.data.DB.WithContext(ctx).
		Where("id = ? AND tenant_id = ?", id, tenantID).
		Delete(&materialModel{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
