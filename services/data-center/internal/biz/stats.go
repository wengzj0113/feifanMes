package biz

import (
	"context"
	"fmt"
)

// StatsService handles order statistics business logic.
type StatsService struct {
	repo StatsRepo
}

// NewStatsService creates a new StatsService.
func NewStatsService(repo StatsRepo) *StatsService {
	return &StatsService{repo: repo}
}

// GetOrderStats retrieves order statistics within a date range.
func (s *StatsService) GetOrderStats(ctx context.Context, tenantId int64, dateFrom, dateTo string) (*OrderStats, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetOrderStats(ctx, tenantId, dateFrom, dateTo)
}

// GetOrderTrend retrieves order count trends for a specified number of days.
func (s *StatsService) GetOrderTrend(ctx context.Context, tenantId int64, days int32) ([]*TrendPoint, []*TrendPoint, error) {
	if tenantId <= 0 {
		return nil, nil, fmt.Errorf("invalid tenant_id")
	}
	if days <= 0 {
		days = 30
	}
	return s.repo.GetOrderTrend(ctx, tenantId, days)
}

// GetProductionStats retrieves production statistics for a month.
func (s *StatsService) GetProductionStats(ctx context.Context, tenantId int64, month string) (*ProductionStats, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetProductionStats(ctx, tenantId, month)
}

// GetDeptProduction retrieves department-level production data.
func (s *StatsService) GetDeptProduction(ctx context.Context, tenantId int64, month string, deptId int64) ([]*DeptProduction, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetDeptProduction(ctx, tenantId, month, deptId)
}

// GetEmployeePerformance retrieves employee performance data with pagination.
func (s *StatsService) GetEmployeePerformance(ctx context.Context, tenantId int64, month string, deptId int64, page, pageSize int32) ([]*EmployeePerformance, int32, error) {
	if tenantId <= 0 {
		return nil, 0, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetEmployeePerformance(ctx, tenantId, month, deptId, page, pageSize)
}

// GetDeptPerformance retrieves department-level performance data.
func (s *StatsService) GetDeptPerformance(ctx context.Context, tenantId int64, month string) ([]*DeptPerformance, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetDeptPerformance(ctx, tenantId, month)
}

// GetHoursSummary retrieves a summary of hours worked.
func (s *StatsService) GetHoursSummary(ctx context.Context, tenantId int64, month string) (*HoursSummary, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetHoursSummary(ctx, tenantId, month)
}

// GetMonthlyHours retrieves monthly hours data grouped by department.
func (s *StatsService) GetMonthlyHours(ctx context.Context, tenantId int64, month string) ([]*MonthlyHours, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetMonthlyHours(ctx, tenantId, month)
}
