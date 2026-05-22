package data

import (
	"context"
	"fmt"

	"feifanMES/services/order-center/internal/biz"

	"gorm.io/gorm"
)

type productRouteModel struct {
	ID                  int64  `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID            int64  `gorm:"column:tenant_id;not null"`
	MaterialID          int64  `gorm:"column:material_id;not null"`
	EquipmentTypeCode   string `gorm:"column:equipment_type_code;type:varchar(64);not null;default:''"`
	Name                string `gorm:"column:name;type:varchar(128);not null"`
	Version             int32  `gorm:"column:version;not null;default:1"`
	IsActive            bool   `gorm:"column:is_active;not null;default:true"`
	Remark              string `gorm:"column:remark;type:varchar(500);not null;default:''"`
}

func (productRouteModel) TableName() string { return "product_route" }

type productRouteStepModel struct {
	ID                 int64   `gorm:"column:id;primaryKey;autoIncrement"`
	RouteID            int64   `gorm:"column:route_id;not null"`
	SeqOrder           int32   `gorm:"column:seq_order;not null"`
	StepName           string  `gorm:"column:step_name;type:varchar(200);not null"`
	DeptID             int64   `gorm:"column:dept_id;not null"`
	OrderType          int8    `gorm:"column:order_type;not null"`
	PlanQty            int     `gorm:"column:plan_qty;not null;default:1"`
	PerUnit            bool    `gorm:"column:per_unit;not null;default:true"`
	RequireInspection  bool    `gorm:"column:require_inspection;not null;default:true"`
	ApprovedHours      float64 `gorm:"column:approved_hours;type:decimal(6,1);not null;default:0"`
	Remark             string  `gorm:"column:remark;type:varchar(500);not null;default:''"`
}

func (productRouteStepModel) TableName() string { return "product_route_step" }

func routeToDomain(r *productRouteModel) *biz.ProductRoute {
	if r == nil {
		return nil
	}
	return &biz.ProductRoute{
		ID:                  r.ID,
		TenantID:            r.TenantID,
		MaterialID:          r.MaterialID,
		EquipmentTypeCode:   r.EquipmentTypeCode,
		Name:                r.Name,
		Version:             r.Version,
		IsActive:            r.IsActive,
		Remark:              r.Remark,
	}
}

func routeFromDomain(r *biz.ProductRoute) *productRouteModel {
	if r == nil {
		return nil
	}
	return &productRouteModel{
		ID:                  r.ID,
		TenantID:            r.TenantID,
		MaterialID:          r.MaterialID,
		EquipmentTypeCode:   r.EquipmentTypeCode,
		Name:                r.Name,
		Version:             r.Version,
		IsActive:            r.IsActive,
		Remark:              r.Remark,
	}
}

func stepToDomain(m *productRouteStepModel) *biz.ProductRouteStep {
	return &biz.ProductRouteStep{
		ID:                m.ID,
		RouteID:           m.RouteID,
		SeqOrder:          int(m.SeqOrder),
		StepName:          m.StepName,
		DeptID:            m.DeptID,
		OrderType:         m.OrderType,
		PlanQty:           m.PlanQty,
		PerUnit:           m.PerUnit,
		RequireInspection: m.RequireInspection,
		ApprovedHours:     m.ApprovedHours,
		Remark:            m.Remark,
	}
}

func stepModelsFromBiz(routeID int64, steps []*biz.ProductRouteStep) []productRouteStepModel {
	out := make([]productRouteStepModel, 0, len(steps))
	for _, s := range steps {
		out = append(out, productRouteStepModel{
			RouteID:           routeID,
			SeqOrder:          int32(s.SeqOrder),
			StepName:          s.StepName,
			DeptID:            s.DeptID,
			OrderType:         s.OrderType,
			PlanQty:           s.PlanQty,
			PerUnit:           s.PerUnit,
			RequireInspection: s.RequireInspection,
			ApprovedHours:     s.ApprovedHours,
			Remark:            s.Remark,
		})
	}
	return out
}

type productRouteRepo struct {
	data *Data
}

// NewProductRouteRepo implements biz.ProductRouteRepo.
func NewProductRouteRepo(d *Data) biz.ProductRouteRepo {
	return &productRouteRepo{data: d}
}

func (r *productRouteRepo) Create(ctx context.Context, pr *biz.ProductRoute) error {
	m := routeFromDomain(pr)
	if err := r.data.DB(ctx).Create(m).Error; err != nil {
		return err
	}
	pr.ID = m.ID
	return nil
}

func (r *productRouteRepo) Update(ctx context.Context, pr *biz.ProductRoute) error {
	return r.data.DB(ctx).Model(&productRouteModel{}).
		Where("id = ? AND tenant_id = ?", pr.ID, pr.TenantID).
		Updates(map[string]interface{}{
			"name":                   pr.Name,
			"is_active":              pr.IsActive,
			"remark":                 pr.Remark,
			"equipment_type_code":    pr.EquipmentTypeCode,
		}).Error
}

func (r *productRouteRepo) Get(ctx context.Context, id int64, tenantID int64) (*biz.ProductRoute, error) {
	var m productRouteModel
	err := r.data.DB(ctx).Where("id = ? AND tenant_id = ?", id, tenantID).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("get product_route: %w", err)
	}
	return routeToDomain(&m), nil
}

func (r *productRouteRepo) List(ctx context.Context, tenantID int64, materialID *int64, equipmentTypeCode string, activeOnly bool) ([]*biz.ProductRoute, error) {
	q := r.data.DB(ctx).Model(&productRouteModel{}).Where("tenant_id = ?", tenantID).Order("material_id ASC, version DESC")
	if materialID != nil {
		q = q.Where("material_id = ?", *materialID)
	}
	if equipmentTypeCode != "" {
		q = q.Where("equipment_type_code IN ?", []string{equipmentTypeCode, ""})
	}
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	var rows []productRouteModel
	if err := q.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list product_route: %w", err)
	}
	out := make([]*biz.ProductRoute, 0, len(rows))
	for i := range rows {
		cp := rows[i]
		out = append(out, routeToDomain(&cp))
	}
	return out, nil
}

func (r *productRouteRepo) NextVersion(ctx context.Context, tenantID, materialID int64) (int32, error) {
	var maxV int32
	err := r.data.DB(ctx).Model(&productRouteModel{}).
		Select("COALESCE(MAX(version), 0)").
		Where("tenant_id = ? AND material_id = ?", tenantID, materialID).
		Scan(&maxV).Error
	if err != nil {
		return 0, fmt.Errorf("next product_route version: %w", err)
	}
	return maxV + 1, nil
}

func (r *productRouteRepo) ReplaceSteps(ctx context.Context, routeID int64, steps []*biz.ProductRouteStep) error {
	return r.data.DB(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("route_id = ?", routeID).Delete(&productRouteStepModel{}).Error; err != nil {
			return err
		}
		models := stepModelsFromBiz(routeID, steps)
		if len(models) == 0 {
			return nil
		}
		return tx.Create(&models).Error
	})
}

func (r *productRouteRepo) ListSteps(ctx context.Context, routeID int64) ([]*biz.ProductRouteStep, error) {
	var rows []productRouteStepModel
	err := r.data.DB(ctx).Where("route_id = ?", routeID).Order("seq_order ASC").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list product_route_step: %w", err)
	}
	out := make([]*biz.ProductRouteStep, 0, len(rows))
	for i := range rows {
		cp := rows[i]
		out = append(out, stepToDomain(&cp))
	}
	return out, nil
}
