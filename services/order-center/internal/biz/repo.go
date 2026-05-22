package biz

import (
	"context"
	"errors"
)

// Common business errors.
var (
	ErrOrderNotFound       = errors.New("order not found")
	ErrInvalidTransition   = errors.New("invalid state transition")
	ErrConditionNotMet     = errors.New("transition condition not met")
	ErrConcurrentModify    = errors.New("concurrent modification detected")
	ErrGrabConflict        = errors.New("order already grabbed by another user")
	ErrInvalidInput          = errors.New("invalid input")
	ErrOrderNotInPool        = errors.New("order is not available in the pool")
	ErrGrabDeadlineExceeded  = errors.New("grab deadline exceeded")
	ErrProductRouteNotFound  = errors.New("product route not found")
	ErrEquipmentPresetNotFound = errors.New("equipment preset not found")
	ErrInspectionRequired  = errors.New("inspection is required before closing")
)

// Tx represents a database transaction.
type Tx interface {
	Commit() error
	Rollback() error
}

// OrderRepo defines the repository interface for work orders.
type OrderRepo interface {
	Create(ctx context.Context, o *WorkOrder) error
	Update(ctx context.Context, o *WorkOrder) error
	FindByID(ctx context.Context, id int64) (*WorkOrder, error)
	FindByOrderNo(ctx context.Context, orderNo string) (*WorkOrder, error)
	List(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error)
	UpdateStatusAndVersion(ctx context.Context, id int64, currentStatus, targetStatus OrderStatus, currentVersion int32) (int64, error)
	BeginTx(ctx context.Context) (context.Context, Tx, error)
	IncrementGrabCount(ctx context.Context, id int64) error
	UpdateOrderFields(ctx context.Context, id int64, fields map[string]interface{}) error
	ListByRouteBatch(ctx context.Context, tenantID int64, batch string) ([]*WorkOrder, error)
}

// StatusLogRepo defines the repository interface for status change logs.
type StatusLogRepo interface {
	Insert(ctx context.Context, log *StatusLog) error
	ListByOrderID(ctx context.Context, orderID int64) ([]*StatusLog, error)
}

// OutboxRepo defines the repository interface for the transactional outbox.
type OutboxRepo interface {
	Insert(ctx context.Context, item *OutboxItem) error
	FindPending(ctx context.Context, limit int) ([]*OutboxItem, error)
	MarkPublished(ctx context.Context, id int64) error
	MarkFailed(ctx context.Context, id int64) error
}

// GrabRecordRepo defines the repository interface for grab records.
type GrabRecordRepo interface {
	Insert(ctx context.Context, record *GrabRecord) error
	FindByOrderID(ctx context.Context, orderID int64) (*GrabRecord, error)
	UpdateStatus(ctx context.Context, id int64, status int8) error
}

// InspectionRepo defines the repository interface for quality inspections.
type InspectionRepo interface {
	Create(ctx context.Context, i *Inspection) error
	FindByID(ctx context.Context, id int64) (*Inspection, error)
	ListByOrderID(ctx context.Context, orderID int64, page, pageSize int32) ([]*Inspection, int32, error)
	List(ctx context.Context, tenantID int64, page, pageSize int32, status string) ([]*Inspection, int32, error)
}

// HoursRepo defines the repository interface for work hours.
type HoursRepo interface {
	Record(ctx context.Context, h *WorkHours) error
	GetByOrderID(ctx context.Context, orderID int64) ([]*WorkHours, error)
	GetEmployeeMonthly(ctx context.Context, employeeID, tenantID int64, month string) ([]*WorkHours, error)
}

// EventBus defines the interface for publishing events to a message broker.
type EventBus interface {
	Publish(stream string, payload []byte) error
}
