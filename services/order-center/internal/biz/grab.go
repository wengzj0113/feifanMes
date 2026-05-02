package biz

import (
	"context"
	"time"
)

// GrabRecord represents a work order grab record.
type GrabRecord struct {
	ID           int64      `json:"id"`
	TenantID     int64      `json:"tenant_id"`
	WorkOrderID  int64      `json:"work_order_id"`
	EmployeeID   int64      `json:"employee_id"`
	GrabTime     time.Time  `json:"grab_time"`
	GrabDeadline time.Time  `json:"grab_deadline"`
	Status       int8       `json:"status"` // 1-正常 2-超时回收 3-强制回收 4-员工放弃
	CreatedAt    time.Time  `json:"created_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

// GrabUsecase handles work order grabbing logic with Redis distributed locks.
type GrabUsecase struct {
	orderRepo    OrderRepo
	grabRepo     GrabRecordRepo
	stateMachine *StateMachine
}

// NewGrabUsecase creates a new GrabUsecase.
func NewGrabUsecase(orderRepo OrderRepo, grabRepo GrabRecordRepo, sm *StateMachine) *GrabUsecase {
	return &GrabUsecase{
		orderRepo:    orderRepo,
		grabRepo:     grabRepo,
		stateMachine: sm,
	}
}

// Grab attempts to grab a work order for an employee.
// It validates the order is in the pool, creates a grab record,
// and transitions the order from Published to Claimed.
func (uc *GrabUsecase) Grab(ctx context.Context, orderID, employeeID, tenantID int64) error {
	if orderID == 0 || employeeID == 0 {
		return ErrInvalidInput
	}

	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != StatusPublished {
		return ErrOrderNotInPool
	}

	now := time.Now()
	grabDeadline := now.Add(60 * time.Minute)

	record := &GrabRecord{
		TenantID:     tenantID,
		WorkOrderID:  orderID,
		EmployeeID:   employeeID,
		GrabTime:     now,
		GrabDeadline: grabDeadline,
		Status:       1,
		CreatedAt:    now,
	}
	if err := uc.grabRepo.Insert(ctx, record); err != nil {
		return err
	}

	// Transition status through state machine.
	c := &Context{
		Order:      order,
		OperatorID: employeeID,
		TenantID:   tenantID,
		Timestamp:  now,
	}
	return uc.stateMachine.Execute(ctx, c, StatusClaimed)
}
