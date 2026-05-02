package service

import (
	"encoding/json"
	"net/http"
	"strings"

	"feifanMES/services/order-center/internal/biz"
)

// ScanService handles HTTP requests for scan operations.
type ScanService struct {
	svc *biz.ScanUsecase
}

// NewScanService creates a new HTTP ScanService.
func NewScanService(svc *biz.ScanUsecase) *ScanService {
	return &ScanService{svc: svc}
}

// HandleValidate handles GET /api/v1/order/scan/{code}
func (s *ScanService) HandleValidate(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/api/v1/order/scan/")
	code = strings.TrimSuffix(code, "/")
	if code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "scan code is required"})
		return
	}

	result, err := s.svc.Validate(r.Context(), code)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": result})
}

// HandleStartByScan handles POST /api/v1/order/scan/{code}/start
func (s *ScanService) HandleStartByScan(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/order/scan/")
	code := strings.TrimSuffix(path, "/start")
	code = strings.TrimSuffix(code, "/")
	if code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "scan code is required"})
		return
	}

	var req struct {
		EmployeeID int64 `json:"employee_id"`
		TenantID   int64 `json:"tenant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	orderID, err := s.svc.StartByScan(r.Context(), code, req.EmployeeID, req.TenantID)
	if err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound || err == biz.ErrOrderNotInPool || err == biz.ErrInvalidInput {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "started",
		"data":    map[string]int64{"orderId": orderID},
	})
}
