package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/order-center/internal/biz"
)

// hoursModel is the GORM model for the hours_transaction table.
type hoursModel struct {
	ID            int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID      int64     `gorm:"column:tenant_id;type:bigint;not null;index:idx_employee_month;index:idx_order;index:idx_month"`
	EmployeeID    int64     `gorm:"column:employee_id;type:bigint;not null;index:idx_employee_month"`
	WorkOrderID   int64     `gorm:"column:work_order_id;type:bigint;not null;index:idx_order"`
	OrderNo       string    `gorm:"column:order_no;type:varchar(64)"`
	YearMonth     string    `gorm:"column:year_month;type:varchar(7);not null;index:idx_employee_month;index:idx_month"`
	TransType     int8      `gorm:"column:trans_type;type:tinyint;not null"`
	ApprovedHours float64   `gorm:"column:approved_hours;type:decimal(6,1)"`
	ActualHours   float64   `gorm:"column:actual_hours;type:decimal(6,1)"`
	CreditedHours float64   `gorm:"column:credited_hours;type:decimal(6,1)"`
	PenaltyHours  float64   `gorm:"column:penalty_hours;type:decimal(6,1);default:0"`
	Remark        string    `gorm:"column:remark;type:varchar(500)"`
	Source        string    `gorm:"column:source;type:varchar(32);default:'report'"`
	Version       int32     `gorm:"column:version;type:int;default:0"`
	CreatedAt     time.Time `gorm:"column:created_at;type:datetime;autoCreateTime"`
}

func (hoursModel) TableName() string {
	return "hours_transaction"
}

func toHoursModel(h *biz.WorkHours) *hoursModel {
	return &hoursModel{
		ID:            h.ID,
		TenantID:      h.TenantID,
		EmployeeID:    h.EmployeeID,
		WorkOrderID:   h.WorkOrderID,
		OrderNo:       h.OrderNo,
		YearMonth:     h.YearMonth,
		TransType:     h.TransType,
		ApprovedHours: h.ApprovedHours,
		ActualHours:   h.ActualHours,
		CreditedHours: h.CreditedHours,
		PenaltyHours:  h.PenaltyHours,
		Remark:        h.Remark,
		Source:        h.Source,
		CreatedAt:     h.CreatedAt,
	}
}

func toBizHours(m *hoursModel) *biz.WorkHours {
	return &biz.WorkHours{
		ID:            m.ID,
		TenantID:      m.TenantID,
		EmployeeID:    m.EmployeeID,
		WorkOrderID:   m.WorkOrderID,
		OrderNo:       m.OrderNo,
		YearMonth:     m.YearMonth,
		TransType:     m.TransType,
		ApprovedHours: m.ApprovedHours,
		ActualHours:   m.ActualHours,
		CreditedHours: m.CreditedHours,
		PenaltyHours:  m.PenaltyHours,
		Remark:        m.Remark,
		Source:        m.Source,
		CreatedAt:     m.CreatedAt,
	}
}

// hoursRepo implements biz.HoursRepo using GORM.
type hoursRepo struct {
	data *Data
}

// NewHoursRepo creates a new HoursRepo implementation.
func NewHoursRepo(data *Data) biz.HoursRepo {
	return &hoursRepo{data: data}
}

func (r *hoursRepo) Record(ctx context.Context, h *biz.WorkHours) error {
	m := toHoursModel(h)
	return r.data.DB(ctx).Create(m).Error
}

func (r *hoursRepo) GetByOrderID(ctx context.Context, orderID int64) ([]*biz.WorkHours, error) {
	var models []hoursModel
	err := r.data.DB(ctx).Where("work_order_id = ?", orderID).Order("created_at ASC").Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("get hours by order %d: %w", orderID, err)
	}
	hours := make([]*biz.WorkHours, 0, len(models))
	for i := range models {
		hours = append(hours, toBizHours(&models[i]))
	}
	return hours, nil
}

func (r *hoursRepo) GetEmployeeMonthly(ctx context.Context, employeeID, tenantID int64, month string) ([]*biz.WorkHours, error) {
	var models []hoursModel
	err := r.data.DB(ctx).
		Where("employee_id = ? AND tenant_id = ? AND year_month = ?", employeeID, tenantID, month).
		Order("created_at ASC").
		Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("get employee monthly hours: %w", err)
	}
	hours := make([]*biz.WorkHours, 0, len(models))
	for i := range models {
		hours = append(hours, toBizHours(&models[i]))
	}
	return hours, nil
}
