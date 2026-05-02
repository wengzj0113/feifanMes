package biz

import "context"

// ReportService handles report-related business logic.
type ReportService struct {
	repo StatsRepo
}

// NewReportService creates a new ReportService.
func NewReportService(repo StatsRepo) *ReportService {
	return &ReportService{repo: repo}
}

// ExportOrderReport exports order data as a CSV string.
func (s *ReportService) ExportOrderReport(ctx context.Context, tenantId int64, dateFrom, dateTo string, status int32) (string, error) {
	return s.repo.ExportOrderReport(ctx, tenantId, dateFrom, dateTo, status)
}
