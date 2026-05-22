package biz

import (
	"context"
	"fmt"
	"time"
)

// Inspection represents a quality inspection record.
type Inspection struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	WorkOrderID     int64     `json:"work_order_id"`
	OrderNo         string    `json:"order_no"`
	InspectorID     int64     `json:"inspector_id"`
	InspectionType  int8      `json:"inspection_type"`
	Status          int8      `json:"status"`
	Result          int8      `json:"result"`
	RejectionReason string    `json:"rejection_reason"`
	IsAdminIntervene bool     `json:"is_admin_intervene"`
	InterveneReason string    `json:"intervene_reason"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Inspection result constants.
const (
	InspectionResultPending  = 0
	InspectionResultPass     = 1
	InspectionResultFail     = 2
	InspectionResultConcession = 3
	InspectionResultScrap    = 4
)

// InspectionStatus constants.
const (
	InspectionStatusPending = 1
	InspectionStatusDone    = 2
	InspectionStatusAdmin   = 3
)

// InspectionUsecase handles quality inspection business logic.
type InspectionUsecase struct {
	inspectionRepo InspectionRepo
	orderRepo      OrderRepo
	stateMachine   *StateMachine
	hoursUsecase   *HoursUsecase // injected for QC pass → hours calculation (fulfills P1 from v2.0/v2.1 report)
}

// NewInspectionUsecase creates a new InspectionUsecase.
func NewInspectionUsecase(repo InspectionRepo, orderRepo OrderRepo, sm *StateMachine, hoursUC *HoursUsecase) *InspectionUsecase {
	return &InspectionUsecase{
		inspectionRepo: repo,
		orderRepo:      orderRepo,
		stateMachine:   sm,
		hoursUsecase:   hoursUC,
	}
}

// Create creates a new inspection record.
func (uc *InspectionUsecase) Create(ctx context.Context, i *Inspection) error {
	if i.WorkOrderID == 0 || i.InspectorID == 0 {
		return fmt.Errorf("%w: work_order_id and inspector_id are required", ErrInvalidInput)
	}
	order, err := uc.orderRepo.FindByID(ctx, i.WorkOrderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	i.OrderNo = order.OrderNo
	i.TenantID = order.TenantID
	i.Status = InspectionStatusPending
	i.CreatedAt = time.Now()
	return uc.inspectionRepo.Create(ctx, i)
}

// List lists all inspections with optional status filter.
func (uc *InspectionUsecase) List(ctx context.Context, tenantID int64, page, pageSize int32, status string) ([]*Inspection, int32, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return uc.inspectionRepo.List(ctx, tenantID, page, pageSize, status)
}

// ListByOrderID lists inspections for a work order.
func (uc *InspectionUsecase) ListByOrderID(ctx context.Context, orderID int64, page, pageSize int32) ([]*Inspection, int32, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return uc.inspectionRepo.ListByOrderID(ctx, orderID, page, pageSize)
}

// FindByID returns an inspection by its ID.
func (uc *InspectionUsecase) FindByID(ctx context.Context, id int64) (*Inspection, error) {
	return uc.inspectionRepo.FindByID(ctx, id)
}

// QCPass handles QC pass: creates a pass inspection record and transitions
// the order from Completed to Closed. Triggers hours calculation per PRD.
func (uc *InspectionUsecase) QCPass(ctx context.Context, orderID, inspectorID int64, remark string) error {
	if err := uc.inspect(ctx, orderID, inspectorID, remark, InspectionResultPass, false, ""); err != nil {
		return err
	}
	// Trigger credited_hours calculation after successful QC pass (PRD D.2 & QC通过触发)
	return uc.recordHoursForQC(ctx, orderID, inspectorID, remark)
}

// QCFail handles QC fail: creates a fail inspection record and transitions
// the order from Completed to Rework.
func (uc *InspectionUsecase) QCFail(ctx context.Context, orderID, inspectorID int64, remark string) error {
	return uc.inspect(ctx, orderID, inspectorID, remark, InspectionResultFail, false, "")
}

// AdminReviewFinalize handles admin final decision: scrap or concession.
// action: "scrap" -> StatusClosed, "concession" -> StatusCompleted
func (uc *InspectionUsecase) AdminReviewFinalize(ctx context.Context, orderID, inspectorID int64, action, remark string) error {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}

	var targetStatus OrderStatus
	var result int8

	switch action {
	case "scrap":
		targetStatus = StatusClosed
		result = InspectionResultScrap
	case "concession":
		targetStatus = StatusCompleted
		result = InspectionResultConcession
	default:
		return fmt.Errorf("%w: action must be 'scrap' or 'concession'", ErrInvalidInput)
	}

	inspection := &Inspection{
		WorkOrderID:      orderID,
		InspectorID:      inspectorID,
		TenantID:         order.TenantID,
		OrderNo:          order.OrderNo,
		InspectionType:   3, // completion inspection
		Status:           InspectionStatusAdmin,
		Result:           result,
		RejectionReason:  remark,
		IsAdminIntervene: true,
		InterveneReason:  remark,
		CreatedAt:        time.Now(),
	}
	if err := uc.inspectionRepo.Create(ctx, inspection); err != nil {
		return err
	}

	now := time.Now()
	c := &Context{
		Order:      order,
		OperatorID: inspectorID,
		TenantID:   order.TenantID,
		Timestamp:  now,
	}
	if err := uc.stateMachine.Execute(ctx, c, targetStatus); err != nil {
		return err
	}

	// Trigger hours calculation on successful close (PRD: QC通过时触发工时计算)
	if targetStatus == StatusClosed {
		return uc.recordHoursForQC(ctx, orderID, inspectorID, remark)
	}
	return nil
}

// recordHoursForQC records work hours after successful QC pass/close (PRD D.2).
// This directly addresses the "QC通过未触发工时计算" P1 item from v2.0/v2.1 reports.
func (uc *InspectionUsecase) recordHoursForQC(ctx context.Context, orderID, inspectorID int64, remark string) error {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil || order == nil || order.AssigneeID == 0 {
		return nil // non-blocking
	}

	h := &WorkHours{
		WorkOrderID:   orderID,
		EmployeeID:    order.AssigneeID,
		ActualHours:   order.ActualHours,
		ApprovedHours: order.ApprovedHours,
		TransType:     HoursTypeNormal,
		Remark:        "QC Pass - " + remark,
		Source:        "qc_pass",
	}

	if uc.hoursUsecase != nil {
		_ = uc.hoursUsecase.Record(ctx, h) // non-blocking: hours failure must not block QC pass
	}
	return nil
}


// inspect performs an inspection and transitions the order accordingly.
func (uc *InspectionUsecase) inspect(ctx context.Context, orderID, inspectorID int64, remark string, result int8, adminIntervene bool, interveneReason string) error {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != StatusCompleted {
		return fmt.Errorf("%w: order must be completed to perform QC", ErrInvalidTransition)
	}

	now := time.Now()

	inspection := &Inspection{
		WorkOrderID:      orderID,
		InspectorID:      inspectorID,
		TenantID:         order.TenantID,
		OrderNo:          order.OrderNo,
		InspectionType:   3, // completion inspection
		Status:           InspectionStatusDone,
		Result:           result,
		RejectionReason:  remark,
		IsAdminIntervene: adminIntervene,
		InterveneReason:  interveneReason,
		CreatedAt:        now,
	}
	if err := uc.inspectionRepo.Create(ctx, inspection); err != nil {
		return err
	}

	var targetStatus OrderStatus
	if result == InspectionResultPass || result == InspectionResultConcession {
		targetStatus = StatusClosed
	} else {
		targetStatus = StatusRework
	}

	c := &Context{
		Order:      order,
		OperatorID: inspectorID,
		TenantID:   order.TenantID,
		Timestamp:  now,
	}
	return uc.stateMachine.Execute(ctx, c, targetStatus)
}
