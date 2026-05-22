package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/order-center/internal/biz"

	"gorm.io/gorm"
)

// ---- Status Log ----

// statusLogModel is the GORM model for the work_order_status_log table.
type statusLogModel struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID    int64     `gorm:"column:tenant_id;type:bigint;not null;index:idx_order"`
	WorkOrderID int64     `gorm:"column:work_order_id;type:bigint;not null;index:idx_order"`
	FromStatus  int8      `gorm:"column:from_status;type:tinyint;not null"`
	ToStatus    int8      `gorm:"column:to_status;type:tinyint;not null"`
	OperatorID  int64     `gorm:"column:operator_id;type:bigint;not null"`
	Remark      string    `gorm:"column:remark;type:varchar(200)"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime;autoCreateTime"`
}

func (statusLogModel) TableName() string {
	return "work_order_status_log"
}

func toStatusLogModel(l *biz.StatusLog) *statusLogModel {
	return &statusLogModel{
		ID:          l.ID,
		TenantID:    l.TenantID,
		WorkOrderID: l.WorkOrderID,
		FromStatus:  int8(l.FromStatus),
		ToStatus:    int8(l.ToStatus),
		OperatorID:  l.OperatorID,
		Remark:      l.Remark,
		CreatedAt:   l.CreatedAt,
	}
}

func toBizStatusLog(m *statusLogModel) *biz.StatusLog {
	return &biz.StatusLog{
		ID:          m.ID,
		TenantID:    m.TenantID,
		WorkOrderID: m.WorkOrderID,
		FromStatus:  biz.OrderStatus(m.FromStatus),
		ToStatus:    biz.OrderStatus(m.ToStatus),
		OperatorID:  m.OperatorID,
		Remark:      m.Remark,
		CreatedAt:   m.CreatedAt,
	}
}

// statusLogRepo implements biz.StatusLogRepo using GORM.
type statusLogRepo struct {
	data *Data
}

// NewStatusLogRepo creates a new StatusLogRepo implementation.
func NewStatusLogRepo(data *Data) biz.StatusLogRepo {
	return &statusLogRepo{data: data}
}

func (r *statusLogRepo) Insert(ctx context.Context, l *biz.StatusLog) error {
	m := toStatusLogModel(l)
	return r.data.DB(ctx).Create(m).Error
}

func (r *statusLogRepo) ListByOrderID(ctx context.Context, orderID int64) ([]*biz.StatusLog, error) {
	var models []statusLogModel
	err := r.data.DB(ctx).Where("work_order_id = ?", orderID).Order("created_at ASC").Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("list status logs for order %d: %w", orderID, err)
	}
	logs := make([]*biz.StatusLog, 0, len(models))
	for i := range models {
		logs = append(logs, toBizStatusLog(&models[i]))
	}
	return logs, nil
}

// ---- Outbox ----

// outboxModel is the GORM model for the message_outbox table.
type outboxModel struct {
	ID            int64      `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID      int64      `gorm:"column:tenant_id;type:bigint;not null;index:idx_pending;index:idx_aggregate"`
	AggregateID   int64      `gorm:"column:aggregate_id;type:bigint;not null;index:idx_aggregate"`
	AggregateType string     `gorm:"column:aggregate_type;type:varchar(64);not null;default:'work_order';index:idx_aggregate"`
	EventType     string     `gorm:"column:event_type;type:varchar(64);not null"`
	StreamName    string     `gorm:"column:stream_name;type:varchar(64);not null"`
	Payload       string     `gorm:"column:payload;type:json;not null"`
	Status        string     `gorm:"column:status;type:tinyint;default:0;index:idx_pending"`
	RetryCount    int8       `gorm:"column:retry_count;type:tinyint;default:0"`
	ErrorMessage  string     `gorm:"column:error_message;type:varchar(1000)"`
	PublishedAt   *time.Time `gorm:"column:published_at;type:datetime"`
	CreatedAt     time.Time  `gorm:"column:created_at;type:datetime;autoCreateTime;index:idx_pending"`
}

func (outboxModel) TableName() string {
	return "message_outbox"
}

func toOutboxModel(item *biz.OutboxItem) *outboxModel {
	return &outboxModel{
		ID:            item.ID,
		TenantID:      item.TenantID,
		AggregateID:   item.AggregateID,
		AggregateType: item.AggregateType,
		EventType:     item.EventType,
		StreamName:    item.StreamName,
		Payload:       item.Payload,
		Status:        item.Status,
		RetryCount:    item.RetryCount,
		ErrorMessage:  item.ErrorMessage,
		PublishedAt:   item.PublishedAt,
		CreatedAt:     item.CreatedAt,
	}
}

func toBizOutboxItem(m *outboxModel) *biz.OutboxItem {
	return &biz.OutboxItem{
		ID:            m.ID,
		TenantID:      m.TenantID,
		AggregateID:   m.AggregateID,
		AggregateType: m.AggregateType,
		EventType:     m.EventType,
		StreamName:    m.StreamName,
		Payload:       m.Payload,
		Status:        m.Status,
		RetryCount:    m.RetryCount,
		ErrorMessage:  m.ErrorMessage,
		PublishedAt:   m.PublishedAt,
		CreatedAt:     m.CreatedAt,
	}
}

// outboxRepo implements biz.OutboxRepo using GORM.
type outboxRepo struct {
	data *Data
}

// NewOutboxRepo creates a new OutboxRepo implementation.
func NewOutboxRepo(data *Data) biz.OutboxRepo {
	return &outboxRepo{data: data}
}

func (r *outboxRepo) Insert(ctx context.Context, item *biz.OutboxItem) error {
	m := toOutboxModel(item)
	return r.data.DB(ctx).Create(m).Error
}

func (r *outboxRepo) FindPending(ctx context.Context, limit int) ([]*biz.OutboxItem, error) {
	var models []outboxModel
	err := r.data.DB(ctx).Where("status = ?", biz.OutboxStatusPending).
		Order("created_at ASC").
		Limit(limit).
		Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("find pending outbox items: %w", err)
	}
	items := make([]*biz.OutboxItem, 0, len(models))
	for i := range models {
		items = append(items, toBizOutboxItem(&models[i]))
	}
	return items, nil
}

func (r *outboxRepo) MarkPublished(ctx context.Context, id int64) error {
	now := time.Now()
	return r.data.DB(ctx).Model(&outboxModel{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":       biz.OutboxStatusPublished,
		"published_at": &now,
	}).Error
}

func (r *outboxRepo) MarkFailed(ctx context.Context, id int64) error {
	return r.data.DB(ctx).Model(&outboxModel{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status": biz.OutboxStatusFailed,
	}).Error
}

// ---- Grab Record ----

// grabRecordModel is the GORM model for the work_order_grab table.
type grabRecordModel struct {
	ID           int64      `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID     int64      `gorm:"column:tenant_id;type:bigint;not null;index:idx_order;index:idx_employee;index:idx_deadline"`
	WorkOrderID  int64      `gorm:"column:work_order_id;type:bigint;not null;index:idx_order"`
	EmployeeID   int64      `gorm:"column:employee_id;type:bigint;not null;index:idx_employee"`
	GrabTime     time.Time  `gorm:"column:grab_time;type:datetime;not null"`
	GrabDeadline time.Time  `gorm:"column:grab_deadline;type:datetime;not null;index:idx_deadline"`
	Status       int8       `gorm:"column:status;type:tinyint;default:1;index:idx_deadline"`
	Version      int32      `gorm:"column:version;type:int;default:0"`
	CreatedAt    time.Time  `gorm:"column:created_at;type:datetime;autoCreateTime"`
}

func (grabRecordModel) TableName() string {
	return "work_order_grab"
}

func toGrabRecordModel(r *biz.GrabRecord) *grabRecordModel {
	return &grabRecordModel{
		ID:           r.ID,
		TenantID:     r.TenantID,
		WorkOrderID:  r.WorkOrderID,
		EmployeeID:   r.EmployeeID,
		GrabTime:     r.GrabTime,
		GrabDeadline: r.GrabDeadline,
		Status:       r.Status,
		CreatedAt:    r.CreatedAt,
	}
}

func toBizGrabRecord(m *grabRecordModel) *biz.GrabRecord {
	return &biz.GrabRecord{
		ID:           m.ID,
		TenantID:     m.TenantID,
		WorkOrderID:  m.WorkOrderID,
		EmployeeID:   m.EmployeeID,
		GrabTime:     m.GrabTime,
		GrabDeadline: m.GrabDeadline,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
	}
}

// grabRecordRepo implements biz.GrabRecordRepo using GORM.
type grabRecordRepo struct {
	data *Data
}

// NewGrabRecordRepo creates a new GrabRecordRepo implementation.
func NewGrabRecordRepo(data *Data) biz.GrabRecordRepo {
	return &grabRecordRepo{data: data}
}

func (r *grabRecordRepo) Insert(ctx context.Context, record *biz.GrabRecord) error {
	m := toGrabRecordModel(record)
	return r.data.DB(ctx).Create(m).Error
}

func (r *grabRecordRepo) FindByOrderID(ctx context.Context, orderID int64) (*biz.GrabRecord, error) {
	var m grabRecordModel
	err := r.data.DB(ctx).Where("work_order_id = ?", orderID).Order("created_at DESC").First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find grab record by order %d: %w", orderID, err)
	}
	return toBizGrabRecord(&m), nil
}

func (r *grabRecordRepo) UpdateStatus(ctx context.Context, id int64, status int8) error {
	return r.data.DB(ctx).Model(&grabRecordModel{}).Where("id = ?", id).UpdateColumn("status", status).Error
}
