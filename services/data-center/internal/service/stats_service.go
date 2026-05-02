package service

import (
	"net/http"
	"strconv"

	"feifanMES/services/data-center/internal/biz"
)

// StatsService handles HTTP requests for statistics operations.
type StatsService struct {
	svc *biz.StatsService
}

// NewStatsService creates a new HTTP StatsService.
func NewStatsService(svc *biz.StatsService) *StatsService {
	return &StatsService{svc: svc}
}

// HandleGetOrderStats handles GET /api/v1/data/stats/orders
func (s *StatsService) HandleGetOrderStats(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	dateFrom := r.URL.Query().Get("date_from")
	dateTo := r.URL.Query().Get("date_to")

	stats, err := s.svc.GetOrderStats(r.Context(), tenantID, dateFrom, dateTo)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// HandleGetOrderTrend handles GET /api/v1/data/stats/order-trend
func (s *StatsService) HandleGetOrderTrend(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	days, _ := strconv.ParseInt(r.URL.Query().Get("days"), 10, 32)
	if days <= 0 {
		days = 30
	}

	created, completed, err := s.svc.GetOrderTrend(r.Context(), tenantID, int32(days))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"created":   created,
		"completed": completed,
	})
}

// HandleGetProductionStats handles GET /api/v1/data/stats/production
func (s *StatsService) HandleGetProductionStats(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")

	stats, err := s.svc.GetProductionStats(r.Context(), tenantID, month)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// HandleGetDeptProduction handles GET /api/v1/data/stats/dept-production
func (s *StatsService) HandleGetDeptProduction(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")
	deptID, _ := strconv.ParseInt(r.URL.Query().Get("dept_id"), 10, 64)

	data, err := s.svc.GetDeptProduction(r.Context(), tenantID, month, deptID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": data})
}

// HandleGetEmployeePerformance handles GET /api/v1/data/stats/employee-performance
func (s *StatsService) HandleGetEmployeePerformance(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")
	deptID, _ := strconv.ParseInt(r.URL.Query().Get("dept_id"), 10, 64)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	data, total, err := s.svc.GetEmployeePerformance(r.Context(), tenantID, month, deptID, int32(page), int32(pageSize))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  data,
		"total": total,
	})
}

// HandleGetDeptPerformance handles GET /api/v1/data/stats/dept-performance
func (s *StatsService) HandleGetDeptPerformance(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")

	data, err := s.svc.GetDeptPerformance(r.Context(), tenantID, month)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": data})
}

// HandleGetHoursSummary handles GET /api/v1/data/stats/hours-summary
func (s *StatsService) HandleGetHoursSummary(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")

	summary, err := s.svc.GetHoursSummary(r.Context(), tenantID, month)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

// HandleGetMonthlyHours handles GET /api/v1/data/stats/monthly-hours
func (s *StatsService) HandleGetMonthlyHours(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")

	data, err := s.svc.GetMonthlyHours(r.Context(), tenantID, month)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": data})
}
