package biz

import (
	"context"
	"fmt"
	"time"
)

// WorkOrder represents the core work order entity.
type WorkOrder struct {
	ID                int64       `json:"id"`
	TenantID          int64       `json:"tenant_id"`
	OrderNo           string      `json:"order_no"`
	OrderType         int8        `json:"order_type"`
	Title             string      `json:"title"`
	Description       string      `json:"description"`
	Status            OrderStatus `json:"status"`
	Priority          int8        `json:"priority"`
	ApprovedHours     float64     `json:"approved_hours"`
	ActualHours       float64     `json:"actual_hours"`
	CreditedHours     float64     `json:"credited_hours"`
	PlanStart         string      `json:"plan_start"`
	PlanEnd           string      `json:"plan_end"`
	PlanQty           int         `json:"plan_qty"`
	CompletedQty      int         `json:"completed_qty"`
	ScrappedQty       int         `json:"scrapped_qty"`
	ProductID         int64       `json:"product_id"`
	ComponentID       int64       `json:"component_id"`
	CustomerID        int64       `json:"customer_id"`
	DeptID            int64       `json:"dept_id"`
	RequireInspection bool        `json:"require_inspection"`
	AssigneeID        int64       `json:"assignee_id"`
	GrabDeadline      *time.Time  `json:"grab_deadline"`
	GrabCount         int8        `json:"grab_count"`
	ReworkCount       int8        `json:"rework_count"`
	Paused            bool       `json:"paused"`
	PauseReason       string     `json:"pause_reason"`
	PausedAt          *time.Time `json:"paused_at"`
	TotalPauseSeconds int        `json:"total_pause_seconds"`
	CreatedBy         int64       `json:"created_by"`
	Version           int32       `json:"version"`
	RouteBatchID      string      `json:"route_batch_id"`
	RouteID           int64       `json:"route_id"`
	RouteStepSeq      int         `json:"route_step_seq"`
	MachineUnitIndex  *int        `json:"machine_unit_index"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

// OrderFilter defines filter criteria for listing work orders.
type OrderFilter struct {
	Status     *OrderStatus `json:"status,omitempty"`
	OrderType  *int8        `json:"order_type,omitempty"`
	DeptID     *int64       `json:"dept_id,omitempty"`
	AssigneeID *int64       `json:"assignee_id,omitempty"`
	Keyword    string       `json:"keyword,omitempty"`
	DateFrom   string       `json:"date_from,omitempty"`
	DateTo     string       `json:"date_to,omitempty"`
}

// WorkOrderService handles work order business logic.
type WorkOrderService struct {
	repo         OrderRepo
	stateMachine *StateMachine
}

// NewWorkOrderService creates a new WorkOrderService.
func NewWorkOrderService(repo OrderRepo, sm *StateMachine) *WorkOrderService {
	return &WorkOrderService{repo: repo, stateMachine: sm}
}

// Create validates and creates a new work order with auto-generated order number.
func (s *WorkOrderService) Create(ctx context.Context, o *WorkOrder) error {
	if o.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if o.OrderType == 0 {
		return fmt.Errorf("%w: order type is required", ErrInvalidInput)
	}
	if o.PlanStart == "" || o.PlanEnd == "" {
		return fmt.Errorf("%w: plan start and end dates are required", ErrInvalidInput)
	}

	now := time.Now()
	_, totalCount, err := s.repo.List(ctx, o.TenantID, OrderFilter{}, 1, 1)
	if err != nil {
		return fmt.Errorf("failed to list orders for sequence: %w", err)
	}
	o.OrderNo = generateOrderNo(o.OrderType, now, totalCount+1)
	o.Status = StatusDraft
	o.Version = 0
	o.CreatedAt = now
	o.UpdatedAt = now

	return s.repo.Create(ctx, o)
}

// Update modifies an existing draft work order.
func (s *WorkOrderService) Update(ctx context.Context, o *WorkOrder) error {
	existing, err := s.repo.FindByID(ctx, o.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrOrderNotFound
	}
	if existing.Status != StatusDraft {
		return fmt.Errorf("%w: only draft orders can be updated", ErrInvalidTransition)
	}
	o.Version = existing.Version
	return s.repo.Update(ctx, o)
}

// Get retrieves a work order by ID.
func (s *WorkOrderService) Get(ctx context.Context, id int64) (*WorkOrder, error) {
	o, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, ErrOrderNotFound
	}
	return o, nil
}

// List retrieves work orders with filtering and pagination.
func (s *WorkOrderService) List(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.List(ctx, tenantID, filter, page, pageSize)
}

// Transition performs a state transition on a work order.
func (s *WorkOrderService) Transition(ctx context.Context, orderID, operatorID, tenantID int64, targetStatus OrderStatus, remark string) error {
	order, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}

	c := &Context{
		Order:      order,
		OperatorID: operatorID,
		TenantID:   tenantID,
		Timestamp:  time.Now(),
	}
	return s.stateMachine.Execute(ctx, c, targetStatus)
}

// GetStatusLogs delegates to StateMachine.
func (s *WorkOrderService) GetStatusLogs(ctx context.Context, orderID int64) ([]*StatusLog, error) {
	return s.stateMachine.GetStatusLogs(ctx, orderID)
}

// generateOrderNo creates a work order number in the format WO{type}{yyMMdd}{seq}.
func generateOrderNo(orderType int8, t time.Time, seq int32) string {
	dateStr := t.Format("060102")
	return fmt.Sprintf("WO%d%s%04d", orderType, dateStr, seq)
}
