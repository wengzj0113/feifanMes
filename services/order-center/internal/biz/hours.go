package biz

import (
	"context"
	"fmt"
	"math"
	"time"
)

// WorkHours represents a work hours transaction record.
type WorkHours struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	EmployeeID    int64     `json:"employee_id"`
	WorkOrderID   int64     `json:"work_order_id"`
	OrderNo       string    `json:"order_no"`
	YearMonth     string    `json:"year_month"`
	TransType     int8      `json:"trans_type"`
	ApprovedHours float64   `json:"approved_hours"`
	ActualHours   float64   `json:"actual_hours"`
	CreditedHours float64   `json:"credited_hours"`
	PenaltyHours  float64   `json:"penalty_hours"`
	Remark        string    `json:"remark"`
	Source        string    `json:"source"`
	CreatedAt     time.Time `json:"created_at"`
}

// Hours trans type constants.
const (
	HoursTypeNormal  = 1
	HoursTypeOvertime = 2
	HoursTypeDeduction = 3
	HoursTypeBonus   = 4
	HoursTypePenalty = 5
)

// calculateCreditedHours implements PRD D.2 formula.
// A = approved_hours (核定工时), B = actual_hours (实际工时)
// C = A if B ≤ A
//   = 2*A - B if A < B ≤ 1.5*A
//   = 0 if B > 1.5*A
// Returns value rounded to 0.1 hour precision (ROUND(x, 1)).
func calculateCreditedHours(approved, actual float64) float64 {
	if approved <= 0 || actual <= 0 {
		return 0
	}
	if actual <= approved {
		return math.Round(approved*10) / 10
	}
	if actual <= approved*1.5 {
		credited := 2*approved - actual
		return math.Round(credited*10) / 10
	}
	return 0
}

// HoursUsecase handles work hours recording and querying.
type HoursUsecase struct {
	hoursRepo HoursRepo
	orderRepo OrderRepo
}

// NewHoursUsecase creates a new HoursUsecase.
func NewHoursUsecase(repo HoursRepo, orderRepo OrderRepo) *HoursUsecase {
	return &HoursUsecase{
		hoursRepo: repo,
		orderRepo: orderRepo,
	}
}

// Record records work hours for an employee on a work order.
func (uc *HoursUsecase) Record(ctx context.Context, h *WorkHours) error {
	if h.EmployeeID == 0 || h.WorkOrderID == 0 {
		return fmt.Errorf("%w: employee_id and work_order_id are required", ErrInvalidInput)
	}
	if h.ActualHours <= 0 {
		return fmt.Errorf("%w: actual_hours must be positive", ErrInvalidInput)
	}

	order, err := uc.orderRepo.FindByID(ctx, h.WorkOrderID)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}

	h.TenantID = order.TenantID
	h.OrderNo = order.OrderNo
	if h.YearMonth == "" {
		h.YearMonth = time.Now().Format("2006-01")
	}
	if h.Source == "" {
		h.Source = "report"
	}

	// PRD D.2: Calculate credited_hours = f(approved_hours, actual_hours).
	// Only auto-calculate if not explicitly provided by caller.
	// Uses order.ApprovedHours when available; falls back for compatibility.
	if h.CreditedHours == 0 {
		if order.ApprovedHours > 0 {
			h.CreditedHours = calculateCreditedHours(order.ApprovedHours, h.ActualHours)
		} else {
			// Fallback for tests/orders without approved_hours (maintains existing behavior)
			h.CreditedHours = h.ActualHours
		}
	}
	h.CreatedAt = time.Now()

	return uc.hoursRepo.Record(ctx, h)
}

// GetByOrderID returns all work hours recorded for a work order.
func (uc *HoursUsecase) GetByOrderID(ctx context.Context, orderID int64) ([]*WorkHours, error) {
	return uc.hoursRepo.GetByOrderID(ctx, orderID)
}

// GetEmployeeMonthly returns all work hours for an employee in a given month.
func (uc *HoursUsecase) GetEmployeeMonthly(ctx context.Context, employeeID, tenantID int64, month string) ([]*WorkHours, error) {
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	return uc.hoursRepo.GetEmployeeMonthly(ctx, employeeID, tenantID, month)
}
