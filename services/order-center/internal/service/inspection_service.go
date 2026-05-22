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

// resolveOrderID looks up an inspection by ID from the URL path and returns
// the associated order ID. This fixes the mismatch between frontend sending
// inspection IDs in the URL vs handlers treating them as order IDs.
func (s *InspectionService) resolveOrderID(r *http.Request) (int64, int64, error) {
	path := strings.TrimPrefix(r.URL.Path, inspectionPathPrefix)
	// Remove known suffixes to extract the raw ID segment
	for _, suffix := range []string{"/qc-pass", "/qc-fail", "/admin-review", "/inspect", "/review"} {
		if strings.HasSuffix(path, suffix) {
			path = strings.TrimSuffix(path, suffix)
			break
		}
	}
	inspectionID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	insp, err := s.svc.FindByID(r.Context(), inspectionID)
	if err != nil {
		return 0, 0, err
	}
	if insp == nil {
		return 0, 0, biz.ErrOrderNotFound
	}
	return insp.WorkOrderID, insp.InspectorID, nil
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

// apiInspection is the JSON response matching frontend's Inspection type.
type apiInspection struct {
	ID             int64  `json:"id"`
	OrderID        int64  `json:"orderId"`
	OrderNo        string `json:"orderNo,omitempty"`
	OrderTitle     string `json:"orderTitle,omitempty"`
	InspectionType int8   `json:"inspectionType"`
	Status         int8   `json:"status"`
	Result         int8   `json:"result,omitempty"`
	InspectorName  string `json:"inspectorName,omitempty"`
	Remark         string `json:"remark,omitempty"`
	CreatedAt      string `json:"createdAt"`
}

func toAPIInspection(i *biz.Inspection) apiInspection {
	return apiInspection{
		ID:             i.ID,
		OrderID:        i.WorkOrderID,
		OrderNo:        i.OrderNo,
		InspectionType: i.InspectionType,
		Status:         i.Status,
		Result:         i.Result,
		Remark:         i.RejectionReason,
		CreatedAt:      i.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func toAPIInspections(items []*biz.Inspection) []apiInspection {
	result := make([]apiInspection, 0, len(items))
	for _, item := range items {
		result = append(result, toAPIInspection(item))
	}
	return result
}

// writeResult writes a standard API response envelope.
func writeResult(w http.ResponseWriter, code int, data interface{}) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"code":    code,
		"message": "",
		"data":    data,
	})
}

// HandleList handles GET /api/v1/order/inspections?order_id=xxx
func (s *InspectionService) HandleList(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	orderID, _ := strconv.ParseInt(r.URL.Query().Get("order_id"), 10, 64)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	status := r.URL.Query().Get("status")

	var inspections []*biz.Inspection
	var total int32
	var err error

	if orderID > 0 {
		inspections, total, err = s.svc.ListByOrderID(r.Context(), orderID, int32(page), int32(pageSize))
	} else {
		inspections, total, err = s.svc.List(r.Context(), tenantID, int32(page), int32(pageSize), status)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeResult(w, 0, map[string]interface{}{
		"data":  toAPIInspections(inspections),
		"total": total,
	})
}

// HandleQCPass handles POST /api/v1/order/inspections/{id}/qc-pass
func (s *InspectionService) HandleQCPass(w http.ResponseWriter, r *http.Request) {
	orderID, _, err := s.resolveOrderID(r)
	if err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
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

// HandleQCFail handles POST /api/v1/order/inspections/{id}/qc-fail
func (s *InspectionService) HandleQCFail(w http.ResponseWriter, r *http.Request) {
	orderID, _, err := s.resolveOrderID(r)
	if err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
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

// HandleAdminReview handles POST /api/v1/order/inspections/{id}/admin-review
func (s *InspectionService) HandleAdminReview(w http.ResponseWriter, r *http.Request) {
	orderID, _, err := s.resolveOrderID(r)
	if err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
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

// HandleInspect handles POST /api/v1/order/inspections/{id}/inspect
// Frontend sends {result, remark}. result=1→pass, result=2→fail
func (s *InspectionService) HandleInspect(w http.ResponseWriter, r *http.Request) {
	orderID, _, err := s.resolveOrderID(r)
	if err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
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

// HandleReview handles POST /api/v1/order/inspections/{id}/review
// Admin review for scrap/concession decisions. Maps to AdminReviewFinalize.
func (s *InspectionService) HandleReview(w http.ResponseWriter, r *http.Request) {
	orderID, _, err := s.resolveOrderID(r)
	if err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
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
