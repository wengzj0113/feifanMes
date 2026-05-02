package biz

import (
	"context"
	"fmt"
	"time"
)

// ScanUsecase handles scan-based work order operations.
type ScanUsecase struct {
	orderRepo    OrderRepo
	grabSvc      *GrabUsecase
	stateMachine *StateMachine
}

// NewScanUsecase creates a new ScanUsecase.
func NewScanUsecase(orderRepo OrderRepo, grabSvc *GrabUsecase, sm *StateMachine) *ScanUsecase {
	return &ScanUsecase{
		orderRepo:    orderRepo,
		grabSvc:      grabSvc,
		stateMachine: sm,
	}
}

// ScanResult represents the result of a scan validation.
type ScanResult struct {
	OrderNo string      `json:"orderNo"`
	OrderID int64       `json:"orderId"`
	Title   string      `json:"title"`
	Status  OrderStatus `json:"status"`
	Valid   bool        `json:"valid"`
	Message string      `json:"message,omitempty"`
}

// Validate checks if a scan code (order number) corresponds to a valid order.
func (uc *ScanUsecase) Validate(ctx context.Context, code string) (*ScanResult, error) {
	order, err := uc.orderRepo.FindByOrderNo(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("find order by code: %w", err)
	}
	if order == nil {
		return &ScanResult{
			OrderNo: code,
			Valid:   false,
			Message: "未找到该工单",
		}, nil
	}

	result := &ScanResult{
		OrderNo: order.OrderNo,
		OrderID: order.ID,
		Title:   order.Title,
		Status:  order.Status,
		Valid:   order.Status == StatusPublished,
	}
	if !result.Valid {
		result.Message = "该工单不在可领取状态"
	}
	return result, nil
}

// StartByScan validates the code, finds the order, and starts it.
func (uc *ScanUsecase) StartByScan(ctx context.Context, code string, employeeID, tenantID int64) (int64, error) {
	order, err := uc.orderRepo.FindByOrderNo(ctx, code)
	if err != nil {
		return 0, fmt.Errorf("find order by code: %w", err)
	}
	if order == nil {
		return 0, ErrOrderNotFound
	}
	if order.Status != StatusPublished {
		return 0, ErrOrderNotInPool
	}

	// First grab the order, then transition to InProgress
	if err := uc.grabSvc.Grab(ctx, order.ID, employeeID, tenantID); err != nil {
		return 0, err
	}

	// Reload order after grab
	order, err = uc.orderRepo.FindByID(ctx, order.ID)
	if err != nil {
		return 0, err
	}

	c := &Context{
		Order:      order,
		OperatorID: employeeID,
		TenantID:   tenantID,
		Timestamp:  time.Now(),
	}
	if err := uc.stateMachine.Execute(ctx, c, StatusInProgress); err != nil {
		return 0, err
	}

	return order.ID, nil
}
