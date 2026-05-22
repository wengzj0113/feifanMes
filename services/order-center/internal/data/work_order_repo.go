package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/order-center/internal/biz"

	"gorm.io/gorm"
)

// workOrderModel is the GORM model for the work_orders table.
type workOrderModel struct {
	ID                int64      `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID          int64      `gorm:"column:tenant_id;not null;index:idx_pool;index:idx_grab_deadline;index:idx_force_recycle;index:idx_employee;index:idx_created_by;index:idx_cycle;index:idx_type"`
	OrderNo           string     `gorm:"column:order_no;type:varchar(64);not null"`
	OrderType         int8       `gorm:"column:order_type;type:tinyint;not null;index:idx_type"`
	Title             string     `gorm:"column:title;type:varchar(200);not null"`
	Description       string     `gorm:"column:description;type:text"`
	Status            int8       `gorm:"column:status;type:tinyint;not null;default:1;index:idx_pool;index:idx_grab_deadline;index:idx_force_recycle;index:idx_employee;index:idx_type"`
	Priority          int8       `gorm:"column:priority;type:tinyint;not null;default:5;index:idx_pool"`
	ApprovedHours     float64    `gorm:"column:approved_hours;type:decimal(6,1);not null"`
	ActualHours       float64    `gorm:"column:actual_hours;type:decimal(6,1);default:0"`
	CreditedHours     float64    `gorm:"column:credited_hours;type:decimal(6,1);default:0"`
	CycleStart        string     `gorm:"column:cycle_start;type:date;not null;index:idx_cycle"`
	CycleEnd          string     `gorm:"column:cycle_end;type:date;not null;index:idx_cycle;index:idx_pool"`
	PlanQty           int        `gorm:"column:plan_qty;type:int;default:1"`
	CompletedQty      int        `gorm:"column:completed_qty;type:int;default:0"`
	ScrappedQty       int        `gorm:"column:scrapped_qty;type:int;default:0"`
	ProductID         int64      `gorm:"column:product_id;type:bigint"`
	ComponentID       int64      `gorm:"column:component_id;type:bigint"`
	CustomerID        int64      `gorm:"column:customer_id;type:bigint"`
	DeptID            int64      `gorm:"column:dept_id;type:bigint"`
	RequireInspection bool       `gorm:"column:require_inspection;type:tinyint(1);default:1"`
	GrabEmployeeID    int64      `gorm:"column:grab_employee_id;type:bigint;index:idx_employee"`
	GrabDeadline      *time.Time `gorm:"column:grab_deadline;type:datetime;index:idx_grab_deadline"`
	GrabCount         int8       `gorm:"column:grab_count;type:tinyint;default:0"`
	ReworkCount       int8       `gorm:"column:rework_count;type:tinyint;default:0"`
	Paused            bool       `gorm:"column:paused;type:tinyint(1);default:0"`
	PauseReason       string     `gorm:"column:pause_reason;type:varchar(200)"`
	PausedAt          *time.Time `gorm:"column:paused_at;type:datetime"`
	TotalPauseSeconds int        `gorm:"column:total_pause_seconds;type:int;default:0"`
	ForceRecycleAt    *time.Time `gorm:"column:force_recycle_at;type:datetime;index:idx_force_recycle"`
	CreatedBy         int64      `gorm:"column:created_by;type:bigint;not null;index:idx_created_by"`
	Version           int32      `gorm:"column:version;type:int;default:0"`
	RouteBatchID      string     `gorm:"column:route_batch_id;type:varchar(64)"`
	RouteID           int64      `gorm:"column:route_id;type:bigint"`
	RouteStepSeq      int        `gorm:"column:route_step_seq;type:int"`
	MachineUnitIndex  *int       `gorm:"column:machine_unit_index;type:int"`
	CreatedAt         time.Time  `gorm:"column:created_at;type:datetime;autoCreateTime"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;type:datetime;autoUpdateTime"`
}

func (workOrderModel) TableName() string {
	return "work_order"
}

// toDomain converts the GORM model to the biz WorkOrder entity.
func (m *workOrderModel) toDomain() *biz.WorkOrder {
	return &biz.WorkOrder{
		ID:                m.ID,
		TenantID:          m.TenantID,
		OrderNo:           m.OrderNo,
		OrderType:         m.OrderType,
		Title:             m.Title,
		Description:       m.Description,
		Status:            biz.OrderStatus(m.Status),
		Priority:          m.Priority,
		ApprovedHours:     m.ApprovedHours,
		ActualHours:       m.ActualHours,
		CreditedHours:     m.CreditedHours,
		PlanStart:         m.CycleStart,
		PlanEnd:           m.CycleEnd,
		PlanQty:           m.PlanQty,
		CompletedQty:      m.CompletedQty,
		ScrappedQty:       m.ScrappedQty,
		ProductID:         m.ProductID,
		ComponentID:       m.ComponentID,
		CustomerID:        m.CustomerID,
		DeptID:            m.DeptID,
		RequireInspection: m.RequireInspection,
		AssigneeID:        m.GrabEmployeeID,
		GrabDeadline:      m.GrabDeadline,
		GrabCount:         m.GrabCount,
		ReworkCount:       m.ReworkCount,
		Paused:            m.Paused,
		PauseReason:       m.PauseReason,
		PausedAt:          m.PausedAt,
		TotalPauseSeconds: m.TotalPauseSeconds,
		CreatedBy:         m.CreatedBy,
		Version:           m.Version,
		RouteBatchID:      m.RouteBatchID,
		RouteID:           m.RouteID,
		RouteStepSeq:      m.RouteStepSeq,
		MachineUnitIndex:  m.MachineUnitIndex,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

// fromDomain converts the biz WorkOrder entity to the GORM model.
func fromDomainWorkOrder(o *biz.WorkOrder) *workOrderModel {
	return &workOrderModel{
		ID:                o.ID,
		TenantID:          o.TenantID,
		OrderNo:           o.OrderNo,
		OrderType:         o.OrderType,
		Title:             o.Title,
		Description:       o.Description,
		Status:            int8(o.Status),
		Priority:          o.Priority,
		ApprovedHours:     o.ApprovedHours,
		ActualHours:       o.ActualHours,
		CreditedHours:     o.CreditedHours,
		CycleStart:        o.PlanStart,
		CycleEnd:          o.PlanEnd,
		PlanQty:           o.PlanQty,
		CompletedQty:      o.CompletedQty,
		ScrappedQty:       o.ScrappedQty,
		ProductID:         o.ProductID,
		ComponentID:       o.ComponentID,
		CustomerID:        o.CustomerID,
		DeptID:            o.DeptID,
		RequireInspection: o.RequireInspection,
		GrabEmployeeID:    o.AssigneeID,
		GrabDeadline:      o.GrabDeadline,
		GrabCount:         o.GrabCount,
		ReworkCount:       o.ReworkCount,
		Paused:            o.Paused,
		PauseReason:       o.PauseReason,
		PausedAt:          o.PausedAt,
		TotalPauseSeconds: o.TotalPauseSeconds,
		CreatedBy:         o.CreatedBy,
		Version:           o.Version,
		RouteBatchID:      o.RouteBatchID,
		RouteID:           o.RouteID,
		RouteStepSeq:      o.RouteStepSeq,
		MachineUnitIndex:  o.MachineUnitIndex,
		CreatedAt:         o.CreatedAt,
		UpdatedAt:         o.UpdatedAt,
	}
}

// workOrderRepo implements biz.OrderRepo using GORM.
type workOrderRepo struct {
	data *Data
}

// NewWorkOrderRepo creates a new OrderRepo implementation.
func NewWorkOrderRepo(data *Data) biz.OrderRepo {
	return &workOrderRepo{data: data}
}

func (r *workOrderRepo) Create(ctx context.Context, o *biz.WorkOrder) error {
	m := fromDomainWorkOrder(o)
	return r.data.DB(ctx).Create(m).Error
}

func (r *workOrderRepo) Update(ctx context.Context, o *biz.WorkOrder) error {
	m := fromDomainWorkOrder(o)
	return r.data.DB(ctx).Model(&workOrderModel{}).Where("id = ? AND tenant_id = ?", m.ID, m.TenantID).Updates(map[string]interface{}{
		"title":              m.Title,
		"description":        m.Description,
		"priority":           m.Priority,
		"approved_hours":     m.ApprovedHours,
		"cycle_start":        m.CycleStart,
		"cycle_end":          m.CycleEnd,
		"plan_qty":           m.PlanQty,
		"dept_id":            m.DeptID,
		"require_inspection": m.RequireInspection,
		"product_id":         m.ProductID,
		"component_id":       m.ComponentID,
		"customer_id":        m.CustomerID,
	}).Error
}

func (r *workOrderRepo) FindByID(ctx context.Context, id int64) (*biz.WorkOrder, error) {
	var m workOrderModel
	err := r.data.DB(ctx).First(&m, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find work_order by id %d: %w", id, err)
	}
	return m.toDomain(), nil
}

func (r *workOrderRepo) FindByOrderNo(ctx context.Context, orderNo string) (*biz.WorkOrder, error) {
	var m workOrderModel
	err := r.data.DB(ctx).Where("order_no = ?", orderNo).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find work_order by order_no %s: %w", orderNo, err)
	}
	return m.toDomain(), nil
}

func (r *workOrderRepo) List(ctx context.Context, tenantID int64, filter biz.OrderFilter, page, pageSize int32) ([]*biz.WorkOrder, int32, error) {
	query := r.data.DB(ctx).Model(&workOrderModel{}).Where("tenant_id = ?", tenantID)

	if filter.Status != nil {
		query = query.Where("status = ?", int8(*filter.Status))
	}
	if filter.OrderType != nil {
		query = query.Where("order_type = ?", *filter.OrderType)
	}
	if filter.DeptID != nil {
		query = query.Where("dept_id = ?", *filter.DeptID)
	}
	if filter.AssigneeID != nil {
		query = query.Where("grab_employee_id = ?", *filter.AssigneeID)
	}
	if filter.Keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
	}
	if filter.DateFrom != "" {
		query = query.Where("cycle_start >= ?", filter.DateFrom)
	}
	if filter.DateTo != "" {
		query = query.Where("cycle_end <= ?", filter.DateTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count work_orders: %w", err)
	}

	offset := int((page - 1) * pageSize)
	var models []workOrderModel
	if err := query.Order("created_at DESC").Offset(offset).Limit(int(pageSize)).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("list work_orders: %w", err)
	}

	orders := make([]*biz.WorkOrder, 0, len(models))
	for i := range models {
		orders = append(orders, models[i].toDomain())
	}
	return orders, int32(total), nil
}

func (r *workOrderRepo) UpdateStatusAndVersion(ctx context.Context, id int64, currentStatus, targetStatus biz.OrderStatus, currentVersion int32) (int64, error) {
	result := r.data.DB(ctx).Model(&workOrderModel{}).Where("id = ? AND status = ? AND version = ?", id, int8(currentStatus), currentVersion).Updates(map[string]interface{}{
		"status": int8(targetStatus),
		"version": gorm.Expr("version + 1"),
	})
	return result.RowsAffected, result.Error
}

func (r *workOrderRepo) BeginTx(ctx context.Context) (context.Context, biz.Tx, error) {
	tx := r.data.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, nil, fmt.Errorf("begin tx: %w", tx.Error)
	}
	txCtx := injectTx(ctx, tx)
	return txCtx, &gormTx{db: tx}, nil
}

func (r *workOrderRepo) IncrementGrabCount(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Model(&workOrderModel{}).Where("id = ?", id).
		UpdateColumn("grab_count", gorm.Expr("grab_count + 1")).Error
}

func (r *workOrderRepo) UpdateOrderFields(ctx context.Context, id int64, fields map[string]interface{}) error {
	return r.data.DB(ctx).Model(&workOrderModel{}).Where("id = ?", id).Updates(fields).Error
}

func (r *workOrderRepo) ListByRouteBatch(ctx context.Context, tenantID int64, batch string) ([]*biz.WorkOrder, error) {
	var models []workOrderModel
	err := r.data.DB(ctx).Where("tenant_id = ? AND route_batch_id = ?", tenantID, batch).Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("list by route batch: %w", err)
	}
	orders := make([]*biz.WorkOrder, 0, len(models))
	for i := range models {
		orders = append(orders, models[i].toDomain())
	}
	return orders, nil
}
