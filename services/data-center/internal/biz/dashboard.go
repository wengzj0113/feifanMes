package biz

import (
	"context"
	"fmt"
)

// DashboardService handles dashboard summary business logic.
type DashboardService struct {
	repo StatsRepo
}

// NewDashboardService creates a new DashboardService.
func NewDashboardService(repo StatsRepo) *DashboardService {
	return &DashboardService{repo: repo}
}

// GetDashboardSummary retrieves the aggregated dashboard summary for a tenant.
func (s *DashboardService) GetDashboardSummary(ctx context.Context, tenantId int64) (*DashboardSummary, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetDashboardSummary(ctx, tenantId)
}

// GetTodayStats retrieves today's statistics for a tenant.
func (s *DashboardService) GetTodayStats(ctx context.Context, tenantId int64) (*TodayStats, error) {
	if tenantId <= 0 {
		return nil, fmt.Errorf("invalid tenant_id")
	}
	return s.repo.GetTodayStats(ctx, tenantId)
}
