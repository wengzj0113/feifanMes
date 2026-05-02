package data

import (
	"context"
	"fmt"

	"feifanMES/services/data-center/internal/biz"
	"gorm.io/gorm"
)

type bomRepo struct {
	data *Data
}

func NewBOMRepo(data *Data) biz.BOMRepo {
	return &bomRepo{data: data}
}

func (r *bomRepo) Create(ctx context.Context, b *biz.BOM) error {
	return r.data.DB(ctx).Create(b).Error
}

func (r *bomRepo) GetByProductID(ctx context.Context, tenantID, productID int64) ([]*biz.BOM, error) {
	var boms []*biz.BOM
	err := r.data.DB(ctx).Where("tenant_id = ? AND product_id = ?", tenantID, productID).Find(&boms).Error
	if err != nil {
		return nil, fmt.Errorf("get bom by product: %w", err)
	}
	return boms, nil
}

func (r *bomRepo) List(ctx context.Context, tenantID int64, page, pageSize int32) ([]*biz.BOM, int32, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	var total int64
	r.data.DB(ctx).Model(&biz.BOM{}).Where("tenant_id = ?", tenantID).Count(&total)

	var boms []*biz.BOM
	err := r.data.DB(ctx).Where("tenant_id = ?", tenantID).
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&boms).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list bom: %w", err)
	}
	return boms, int32(total), nil
}
