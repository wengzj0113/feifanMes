package data

import (
	"context"
	"fmt"

	"feifanMES/services/process-engine/internal/biz"

	"gorm.io/gorm"
)

type processRouteModel struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID  int64  `gorm:"column:tenant_id;not null"`
	Name      string `gorm:"column:name;type:varchar(128);not null"`
	Version   int32  `gorm:"column:version;not null;default:1"`
	IsActive  bool   `gorm:"column:is_active;not null;default:true"`
	Remark    string `gorm:"column:remark;type:varchar(500);not null;default:''"`
}

func (processRouteModel) TableName() string { return "process_route" }

func routeToDomain(m *processRouteModel) *biz.Route {
	if m == nil {
		return nil
	}
	return &biz.Route{
		ID:       m.ID,
		TenantID: m.TenantID,
		Name:     m.Name,
		Version:  m.Version,
		IsActive: m.IsActive,
		Remark:   m.Remark,
	}
}

type routeRepo struct {
	data *Data
}

func NewRouteRepo(d *Data) biz.RouteRepo {
	return &routeRepo{data: d}
}

func (r *routeRepo) FindByID(ctx context.Context, id int64) (*biz.Route, error) {
	var m processRouteModel
	err := r.data.DB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find route: %w", err)
	}
	return routeToDomain(&m), nil
}

func (r *routeRepo) Create(ctx context.Context, route *biz.Route) error {
	m := &processRouteModel{
		TenantID: route.TenantID,
		Name:     route.Name,
		Version:  route.Version,
		IsActive: route.IsActive,
		Remark:   route.Remark,
	}
	if err := r.data.DB(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("create route: %w", err)
	}
	route.ID = m.ID
	return nil
}
