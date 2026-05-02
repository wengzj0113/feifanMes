package biz

import (
	"context"
	"math"
)

// PerformanceService handles employee and department performance analysis.
type PerformanceService struct {
	repo StatsRepo
}

// NewPerformanceService creates a new PerformanceService.
func NewPerformanceService(repo StatsRepo) *PerformanceService {
	return &PerformanceService{repo: repo}
}

// GetEmployeePerformance retrieves employee performance data with pagination.
func (s *PerformanceService) GetEmployeePerformance(ctx context.Context, tenantId int64, month string, deptId int64, page, pageSize int32) ([]*EmployeePerformance, int32, error) {
	employees, total, err := s.repo.GetEmployeePerformance(ctx, tenantId, month, deptId, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	// Calculate performance scores
	for _, emp := range employees {
		emp.PerformanceScore = calculatePerformanceScore(emp)
	}
	return employees, total, nil
}

// GetDeptPerformance retrieves department-level performance data.
func (s *PerformanceService) GetDeptPerformance(ctx context.Context, tenantId int64, month string) ([]*DeptPerformance, error) {
	return s.repo.GetDeptPerformance(ctx, tenantId, month)
}

// calculatePerformanceScore computes a composite performance score (0-100).
// PRD 11A.2: 6-KPI weighted formula.
// K1: 完工数量 (25%), K2: 工时效率 (25%), K3: 质量合格率 (20%),
// K4: 报废率 (15%), K5: 准时交付率 (10%), K6: 返工率 (5%).
// Missing KPIs (K4, K5, K6) default to 100 until the EmployeePerformance
// struct gains the required fields (CompletedQty, ScrappedQty,
// OntimeDeliveryRate, ReworkCount).
func calculatePerformanceScore(emp *EmployeePerformance) float64 {
	const (
		targetOrders  = 30.0 // baseline monthly target
		standardHours = 8.0  // standard hours per order
	)

	// K1: Completed orders (weight 0.25)
	k1 := math.Min(float64(emp.CompletedOrders)/targetOrders, 1.0) * 100

	// K2: Efficiency — lower avg hours is better (weight 0.25)
	var k2 float64
	if emp.AvgHoursPerOrder > 0 {
		k2 = math.Max(0, 1.0-emp.AvgHoursPerOrder/standardHours) * 100
	} else {
		k2 = 100
	}

	// K3: QC pass rate (weight 0.20)
	k3 := float64(emp.QCPassRate)

	// K4: Scrap rate (lower is better, weight 0.15)
	k4 := 100.0
	if emp.CompletedOrders > 0 && emp.ScrappedQty > 0 {
		scrapRate := float64(emp.ScrappedQty) / float64(emp.CompletedOrders+emp.ScrappedQty)
		k4 = math.Max(0, 1.0-scrapRate) * 100
	}

	// K5: On-time delivery rate (weight 0.10) — default 85 until full order-level data available
	k5 := 85.0
	if emp.OntimeDeliveryRate > 0 {
		k5 = float64(emp.OntimeDeliveryRate)
	}

	// K6: Rework rate (lower is better, weight 0.05)
	k6 := 100.0
	if emp.ReworkCount > 0 && emp.CompletedOrders > 0 {
		reworkRate := float64(emp.ReworkCount) / float64(emp.CompletedOrders)
		k6 = math.Max(0, 1.0-reworkRate) * 100
	}

	score := k1*0.25 + k2*0.25 + k3*0.20 + k4*0.15 + k5*0.10 + k6*0.05
	return math.Round(score*100) / 100
}
