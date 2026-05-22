package data

import (
	"context"
	"fmt"
	"strings"
	"time"

	"feifanMES/services/order-center/internal/biz"
)

// inspectionModel is the GORM model for the quality_inspection table.
type inspectionModel struct {
	ID              int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID        int64     `gorm:"column:tenant_id;type:bigint;not null;index:idx_order;index:idx_inspector;index:idx_result"`
	WorkOrderID     int64     `gorm:"column:work_order_id;type:bigint;not null;index:idx_order"`
	OrderNo         string    `gorm:"column:order_no;type:varchar(64);not null"`
	InspectorID     int64     `gorm:"column:inspector_id;type:bigint;not null;index:idx_inspector"`
	InspectionType  int8      `gorm:"column:inspection_type;type:tinyint;default:1"`
	Status          int8      `gorm:"column:status;type:tinyint;default:0"`
	Result          int8      `gorm:"column:result;type:tinyint;index:idx_result"`
	RejectionReason string    `gorm:"column:rejection_reason;type:varchar(1000)"`
	DefectCategory  string    `gorm:"column:defect_category;type:varchar(32)"`
	IsAdminIntervene bool     `gorm:"column:is_admin_intervene;type:tinyint(1);default:0"`
	InterveneReason string    `gorm:"column:intervene_reason;type:varchar(500)"`
	OperatorID      int64     `gorm:"column:operator_id;type:bigint"`
	Version         int32     `gorm:"column:version;type:int;default:0"`
	CreatedAt       time.Time `gorm:"column:created_at;type:datetime;autoCreateTime;index:idx_inspector;index:idx_result"`
	UpdatedAt       time.Time `gorm:"column:updated_at;type:datetime;autoUpdateTime"`
}

func (inspectionModel) TableName() string {
	return "quality_inspection"
}

func toInspectionModel(i *biz.Inspection) *inspectionModel {
	return &inspectionModel{
		ID:              i.ID,
		TenantID:        i.TenantID,
		WorkOrderID:     i.WorkOrderID,
		OrderNo:         i.OrderNo,
		InspectorID:     i.InspectorID,
		InspectionType:  i.InspectionType,
		Status:          i.Status,
		Result:          i.Result,
		RejectionReason: i.RejectionReason,
		IsAdminIntervene: i.IsAdminIntervene,
		InterveneReason: i.InterveneReason,
		CreatedAt:       i.CreatedAt,
	}
}

func toBizInspection(m *inspectionModel) *biz.Inspection {
	return &biz.Inspection{
		ID:              m.ID,
		TenantID:        m.TenantID,
		WorkOrderID:     m.WorkOrderID,
		OrderNo:         m.OrderNo,
		InspectorID:     m.InspectorID,
		InspectionType:  m.InspectionType,
		Status:          m.Status,
		Result:          m.Result,
		RejectionReason: m.RejectionReason,
		IsAdminIntervene: m.IsAdminIntervene,
		InterveneReason: m.InterveneReason,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

// inspectionRepo implements biz.InspectionRepo using GORM.
type inspectionRepo struct {
	data *Data
}

// NewInspectionRepo creates a new InspectionRepo implementation.
func NewInspectionRepo(data *Data) biz.InspectionRepo {
	return &inspectionRepo{data: data}
}

func (r *inspectionRepo) Create(ctx context.Context, i *biz.Inspection) error {
	m := toInspectionModel(i)
	return r.data.DB(ctx).Create(m).Error
}

func (r *inspectionRepo) FindByID(ctx context.Context, id int64) (*biz.Inspection, error) {
	var m inspectionModel
	if err := r.data.DB(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, fmt.Errorf("find inspection %d: %w", id, err)
	}
	return toBizInspection(&m), nil
}

func (r *inspectionRepo) ListByOrderID(ctx context.Context, orderID int64, page, pageSize int32) ([]*biz.Inspection, int32, error) {
	query := r.data.DB(ctx).Model(&inspectionModel{}).Where("work_order_id = ?", orderID)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count inspections: %w", err)
	}

	offset := int((page - 1) * pageSize)
	var models []inspectionModel
	if err := query.Order("created_at DESC").Offset(offset).Limit(int(pageSize)).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("list inspections: %w", err)
	}

	inspections := make([]*biz.Inspection, 0, len(models))
	for i := range models {
		inspections = append(inspections, toBizInspection(&models[i]))
	}
	return inspections, int32(total), nil
}

func (r *inspectionRepo) List(ctx context.Context, tenantID int64, page, pageSize int32, status string) ([]*biz.Inspection, int32, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	query := r.data.DB(ctx).Model(&inspectionModel{}).Where("tenant_id = ?", tenantID)

	if status != "" {
		ids := strings.Split(status, ",")
		query = query.Where("status IN ?", ids)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count inspections: %w", err)
	}

	offset := int((page - 1) * pageSize)
	var models []inspectionModel
	if err := query.Order("created_at DESC").Offset(offset).Limit(int(pageSize)).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("list inspections: %w", err)
	}

	inspections := make([]*biz.Inspection, 0, len(models))
	for i := range models {
		inspections = append(inspections, toBizInspection(&models[i]))
	}
	return inspections, int32(total), nil
}
