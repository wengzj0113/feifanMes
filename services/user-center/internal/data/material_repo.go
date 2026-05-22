package data

import (
	"context"
	"errors"
	"fmt"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type materialRepo struct {
	data *Data
	log  *log.Helper
}

// NewMaterialRepo creates a new biz.MaterialRepo implementation.
func NewMaterialRepo(data *Data, logger log.Logger) biz.MaterialRepo {
	return &materialRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *materialRepo) Create(ctx context.Context, m *biz.Material) error {
	return wrapDuplicateError(
		r.data.DB.WithContext(ctx).Create(m).Error,
		biz.ErrMaterialCodeExists,
	)
}

func (r *materialRepo) Update(ctx context.Context, m *biz.Material) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.Material{}).
		Where("id = ? AND version = ?", m.ID, m.Version).
		Updates(map[string]interface{}{
			"material_name":    m.MaterialName,
			"category":         m.Category,
			"material_type":    m.MaterialType,
			"category_path":    m.CategoryPath,
			"unit":             m.Unit,
			"unit_weight":      m.UnitWeight,
			"weight_unit":      m.WeightUnit,
			"specification":    m.Specification,
			"spec_json":        m.SpecJSON,
			"supplier_id":      m.SupplierId,
			"lead_time_days":   m.LeadTimeDays,
			"min_stock_qty":    m.MinStockQty,
			"max_stock_qty":    m.MaxStockQty,
			"safety_stock_qty": m.SafetyStockQty,
			"is_batch_managed": m.IsBatchManaged,
			"image_url":        m.ImageURL,
			"status":           m.Status,
			"version":          m.Version + 1,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUpdateConflict
	}
	m.Version++
	return nil
}

func (r *materialRepo) Delete(ctx context.Context, id int64) error {
	result := r.data.DB.WithContext(ctx).Delete(&biz.Material{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *materialRepo) FindById(ctx context.Context, id int64) (*biz.Material, error) {
	var m biz.Material
	err := r.data.DB.WithContext(ctx).
		Where("id = ?", id).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *materialRepo) FindByCode(ctx context.Context, tenantId int64, code string) (*biz.Material, error) {
	var m biz.Material
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND material_code = ?", tenantId, code).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *materialRepo) List(ctx context.Context, tenantId int64, keyword, category string, page, pageSize int32) ([]*biz.Material, int32, error) {
	var materials []*biz.Material
	var total int64

	query := r.data.DB.WithContext(ctx).Model(&biz.Material{}).
		Where("tenant_id = ?", tenantId)

	if keyword != "" {
		like := fmt.Sprintf("%%%s%%", keyword)
		query = query.Where("material_code LIKE ? OR material_name LIKE ? OR specification LIKE ?", like, like, like)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := int((page - 1) * pageSize)
	if err := query.Offset(offset).Limit(int(pageSize)).Order("id ASC").Find(&materials).Error; err != nil {
		return nil, 0, err
	}

	return materials, int32(total), nil
}

func (r *materialRepo) Search(ctx context.Context, tenantId int64, q string, page, pageSize int32) ([]*biz.Material, int32, error) {
	return r.List(ctx, tenantId, q, "", page, pageSize)
}
