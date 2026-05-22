package service

import (
	"encoding/json"
	"net/http"
	"strconv"

	"feifanMES/services/data-center/internal/biz"
)

// DashboardService handles HTTP requests for dashboard operations.
type DashboardService struct {
	svc *biz.DashboardService
}

// NewDashboardService creates a new HTTP DashboardService.
func NewDashboardService(svc *biz.DashboardService) *DashboardService {
	return &DashboardService{svc: svc}
}

// HandleGetDashboardSummary handles GET /api/v1/data/dashboard/summary
func (s *DashboardService) HandleGetDashboardSummary(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	summary, err := s.svc.GetDashboardSummary(r.Context(), tenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": summary,
	})
}

// HandleGetTodayStats handles GET /api/v1/data/dashboard/today
func (s *DashboardService) HandleGetTodayStats(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	stats, err := s.svc.GetTodayStats(r.Context(), tenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
