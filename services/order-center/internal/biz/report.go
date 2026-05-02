package biz

import (
	"context"
	"fmt"
	"time"
)

// ReportUsecase handles work order completion reporting.
type ReportUsecase struct {
	orderRepo    OrderRepo
	stateMachine *StateMachine
}

// NewReportUsecase creates a new ReportUsecase.
func NewReportUsecase(orderRepo OrderRepo, sm *StateMachine) *ReportUsecase {
	return &ReportUsecase{
		orderRepo:    orderRepo,
		stateMachine: sm,
	}
}

// ReportComplete reports a work order as complete. It validates the order
// is in InProgress status and transitions it to Completed.
func (uc *ReportUsecase) ReportComplete(ctx context.Context, orderID, operatorID, tenantID int64, completedQty int) error {
	if orderID == 0 || operatorID == 0 {
		return fmt.Errorf("%w: order_id and operator_id are required", ErrInvalidInput)
	}

	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != StatusInProgress {
		return fmt.Errorf("%w: order must be in progress to report completion", ErrInvalidTransition)
	}

	if completedQty > 0 {
		if completedQty > order.PlanQty {
			return fmt.Errorf("%w: completed quantity (%d) exceeds planned quantity (%d)", ErrInvalidInput, completedQty, order.PlanQty)
		}
		order.CompletedQty = completedQty
	}

	now := time.Now()
	c := &Context{
		Order:      order,
		OperatorID: operatorID,
		TenantID:   tenantID,
		Timestamp:  now,
	}
	return uc.stateMachine.Execute(ctx, c, StatusCompleted)
}
