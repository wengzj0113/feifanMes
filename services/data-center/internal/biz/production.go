package biz

import "context"

// ProductionService handles production data analysis business logic.
type ProductionService struct {
	repo StatsRepo
}

// NewProductionService creates a new ProductionService.
func NewProductionService(repo StatsRepo) *ProductionService {
	return &ProductionService{repo: repo}
}

// GetProductionStats retrieves production statistics for a given month.
func (s *ProductionService) GetProductionStats(ctx context.Context, tenantId int64, month string) (*ProductionStats, error) {
	return s.repo.GetProductionStats(ctx, tenantId, month)
}

// GetDeptProduction retrieves department-level production data.
func (s *ProductionService) GetDeptProduction(ctx context.Context, tenantId int64, month string, deptId int64) ([]*DeptProduction, error) {
	return s.repo.GetDeptProduction(ctx, tenantId, month, deptId)
}

// GetOrderTrend retrieves trend data for orders over a specified number of days.
func (s *ProductionService) GetOrderTrend(ctx context.Context, tenantId int64, days int32) ([]*TrendPoint, []*TrendPoint, error) {
	return s.repo.GetOrderTrend(ctx, tenantId, days)
}
