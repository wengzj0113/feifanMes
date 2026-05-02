package data

import (
	"context"
	"fmt"

	"feifanMES/services/data-center/internal/biz"
	"gorm.io/gorm"
)

type routingRepo struct {
	data *Data
}

func NewRoutingRepo(data *Data) biz.RoutingRepo {
	return &routingRepo{data: data}
}

func (r *routingRepo) Create(ctx context.Context, rting *biz.Routing) error {
	return r.data.DB(ctx).Create(rting).Error
}

func (r *routingRepo) GetByProductID(ctx context.Context, tenantID, productID int64) ([]*biz.Routing, error) {
	var routings []*biz.Routing
	err := r.data.DB(ctx).Where("tenant_id = ? AND product_id = ?", tenantID, productID).Find(&routings).Error
	if err != nil {
		return nil, fmt.Errorf("get routing by product: %w", err)
	}
	return routings, nil
}

func (r *routingRepo) List(ctx context.Context, tenantID int64, page, pageSize int32) ([]*biz.Routing, int32, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	var total int64
	r.data.DB(ctx).Model(&biz.Routing{}).Where("tenant_id = ?", tenantID).Count(&total)

	var routings []*biz.Routing
	err := r.data.DB(ctx).Where("tenant_id = ?", tenantID).
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&routings).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list routing: %w", err)
	}
	return routings, int32(total), nil
}
