package service

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"feifanMES/services/order-center/internal/biz"
)

// HoursService handles HTTP requests for work hours operations.
type HoursService struct {
	svc *biz.HoursUsecase
}

// NewHoursService creates a new HTTP HoursService.
func NewHoursService(svc *biz.HoursUsecase) *HoursService {
	return &HoursService{svc: svc}
}

// HandleRecord handles POST /api/v1/hours
func (s *HoursService) HandleRecord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EmployeeID   int64   `json:"employee_id"`
		WorkOrderID  int64   `json:"work_order_id"`
		TransType    int8    `json:"trans_type"`
		ActualHours  float64 `json:"actual_hours"`
		ApprovedHours float64 `json:"approved_hours"`
		YearMonth    string  `json:"year_month"`
		Remark       string  `json:"remark"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	h := &biz.WorkHours{
		EmployeeID:    req.EmployeeID,
		WorkOrderID:   req.WorkOrderID,
		TransType:     req.TransType,
		ActualHours:   req.ActualHours,
		ApprovedHours: req.ApprovedHours,
		YearMonth:     req.YearMonth,
		Remark:        req.Remark,
	}

	if err := s.svc.Record(r.Context(), h); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidInput || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "recorded",
		"data":    h,
	})
}

// HandleGetByOrder handles GET /api/v1/hours?order_id=xxx
func (s *HoursService) HandleGetByOrder(w http.ResponseWriter, r *http.Request) {
	orderID, _ := strconv.ParseInt(r.URL.Query().Get("order_id"), 10, 64)

	hours, err := s.svc.GetByOrderID(r.Context(), orderID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": hours})
}

// HandleEmployeeMonthly handles GET /api/v1/hours/monthly?employee_id=xxx&tenant_id=xxx&month=2026-05
func (s *HoursService) HandleEmployeeMonthly(w http.ResponseWriter, r *http.Request) {
	employeeID, _ := strconv.ParseInt(r.URL.Query().Get("employee_id"), 10, 64)
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")

	hours, err := s.svc.GetEmployeeMonthly(r.Context(), employeeID, tenantID, month)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": hours})
}

// HandleSummary handles GET /api/v1/order/hours/summary — returns aggregate hours for an employee
func (s *HoursService) HandleSummary(w http.ResponseWriter, r *http.Request) {
	employeeID, _ := strconv.ParseInt(r.URL.Query().Get("employee_id"), 10, 64)
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	records, err := s.svc.GetEmployeeMonthly(r.Context(), employeeID, tenantID, month)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	var totalHours float64
	for _, h := range records {
		totalHours += h.ActualHours
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"total_hours": totalHours,
			"record_count": len(records),
			"month":       month,
		},
	})
}

// writeJSON writes a JSON response with the given status code and data.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
