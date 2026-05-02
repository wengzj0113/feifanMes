package service

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"feifanMES/services/order-center/internal/biz"
)

// InspectionService handles HTTP requests for quality inspection operations.
type InspectionService struct {
	svc *biz.InspectionUsecase
}

// NewInspectionService creates a new HTTP InspectionService.
func NewInspectionService(svc *biz.InspectionUsecase) *InspectionService {
	return &InspectionService{svc: svc}
}

// API path constants.
const (
	inspectionPathPrefix = "/api/v1/order/inspections/"
)

// HandleCreate handles POST /api/v1/order/inspections
func (s *InspectionService) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WorkOrderID    int64  `json:"work_order_id"`
		InspectorID    int64  `json:"inspector_id"`
		InspectionType int8   `json:"inspection_type"`
		RejectionReason string `json:"rejection_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	insp := &biz.Inspection{
		WorkOrderID:     req.WorkOrderID,
		InspectorID:     req.InspectorID,
		InspectionType:  req.InspectionType,
		RejectionReason: req.RejectionReason,
	}

	if err := s.svc.Create(r.Context(), insp); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidInput || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "created",
		"data":    insp,
	})
}

// HandleList handles GET /api/v1/order/inspections?order_id=xxx
func (s *InspectionService) HandleList(w http.ResponseWriter, r *http.Request) {
	orderID, _ := strconv.ParseInt(r.URL.Query().Get("order_id"), 10, 64)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)

	inspections, total, err := s.svc.ListByOrderID(r.Context(), orderID, int32(page), int32(pageSize))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  inspections,
		"total": total,
	})
}

// HandleQCPass handles POST /api/v1/order/inspections/{orderId}/qc-pass
func (s *InspectionService) HandleQCPass(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, inspectionPathPrefix)
	path = strings.TrimSuffix(path, "/qc-pass")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		InspectorID int64  `json:"inspector_id"`
		Remark      string `json:"remark"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.svc.QCPass(r.Context(), orderID, req.InspectorID, req.Remark); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidTransition || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "qc passed"})
}

// HandleQCFail handles POST /api/v1/order/inspections/{orderId}/qc-fail
func (s *InspectionService) HandleQCFail(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, inspectionPathPrefix)
	path = strings.TrimSuffix(path, "/qc-fail")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		InspectorID int64  `json:"inspector_id"`
		Remark      string `json:"remark"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.svc.QCFail(r.Context(), orderID, req.InspectorID, req.Remark); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidTransition || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "qc failed, order sent to rework"})
}

// HandleAdminReview handles POST /api/v1/order/inspections/{orderId}/admin-review
func (s *InspectionService) HandleAdminReview(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, inspectionPathPrefix)
	path = strings.TrimSuffix(path, "/admin-review")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		InspectorID int64  `json:"inspector_id"`
		Action      string `json:"action"` // "scrap" or "concession"
		Remark      string `json:"remark"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.svc.AdminReviewFinalize(r.Context(), orderID, req.InspectorID, req.Action, req.Remark); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidTransition || err == biz.ErrOrderNotFound || err == biz.ErrInvalidInput {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "admin review completed"})
}

// HandleInspect handles POST /api/v1/order/inspections/{orderId}/inspect
// Frontend sends {result, remark}. result=1→pass, result=2→fail
func (s *InspectionService) HandleInspect(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, inspectionPathPrefix)
	path = strings.TrimSuffix(path, "/inspect")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		InspectorID int64  `json:"inspector_id"`
		Result      int8   `json:"result"` // 1=pass, 2=fail
		Remark      string `json:"remark"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	var bizErr error
	switch req.Result {
	case 1:
		bizErr = s.svc.QCPass(r.Context(), orderID, req.InspectorID, req.Remark)
	case 2:
		bizErr = s.svc.QCFail(r.Context(), orderID, req.InspectorID, req.Remark)
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid result value"})
		return
	}

	if bizErr != nil {
		code := http.StatusInternalServerError
		if bizErr == biz.ErrInvalidTransition || bizErr == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": bizErr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "inspection completed"})
}

// HandleReview handles POST /api/v1/order/inspections/{orderId}/review
// Admin review for scrap/concession decisions. Maps to AdminReviewFinalize.
func (s *InspectionService) HandleReview(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, inspectionPathPrefix)
	path = strings.TrimSuffix(path, "/review")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		InspectorID int64  `json:"inspector_id"`
		Action      string `json:"action"` // "scrap" or "concession"
		Remark      string `json:"remark"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.svc.AdminReviewFinalize(r.Context(), orderID, req.InspectorID, req.Action, req.Remark); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidTransition || err == biz.ErrOrderNotFound || err == biz.ErrInvalidInput {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "review completed"})
}
