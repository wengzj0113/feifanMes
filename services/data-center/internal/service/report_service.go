package service

import (
	"net/http"
	"strconv"

	"feifanMES/services/data-center/internal/biz"
)

// ReportService handles HTTP requests for report operations.
type ReportService struct {
	svc *biz.ReportService
}

// NewReportService creates a new HTTP ReportService.
func NewReportService(svc *biz.ReportService) *ReportService {
	return &ReportService{svc: svc}
}

// HandleExportOrderReport handles GET /api/v1/data/reports/export-orders
func (s *ReportService) HandleExportOrderReport(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	dateFrom := r.URL.Query().Get("date_from")
	dateTo := r.URL.Query().Get("date_to")
	status, _ := strconv.ParseInt(r.URL.Query().Get("status"), 10, 32)

	csv, err := s.svc.ExportOrderReport(r.Context(), tenantID, dateFrom, dateTo, int32(status))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=order_report.csv")
	w.Write([]byte(csv))
}
