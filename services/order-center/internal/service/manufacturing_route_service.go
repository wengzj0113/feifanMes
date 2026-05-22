package service

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"feifanMES/services/order-center/internal/biz"
)

// ManufacturingRouteService exposes REST for product_route templates & generation wizard.
type ManufacturingRouteService struct {
	uc *biz.ManufacturingUsecase
}

// NewManufacturingRouteService builds the HTTP facade.
func NewManufacturingRouteService(uc *biz.ManufacturingUsecase) *ManufacturingRouteService {
	return &ManufacturingRouteService{uc: uc}
}

// HandleListRoutes GET /api/v1/order/manufacturing-routes
func (s *ManufacturingRouteService) HandleListRoutes(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	matStr := r.URL.Query().Get("material_id")
	var mat *int64
	if matStr != "" {
		mid, _ := strconv.ParseInt(matStr, 10, 64)
		if mid > 0 {
			mat = &mid
		}
	}
	activeOnly := r.URL.Query().Get("active_only") == "1" || r.URL.Query().Get("active_only") == "true"
	eq := strings.TrimSpace(r.URL.Query().Get("equipment_type_code"))
	list, err := s.uc.ListRoutes(r.Context(), tenantID, mat, eq, activeOnly)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": list})
}

// HandleCreateRoute POST /api/v1/order/manufacturing-routes
func (s *ManufacturingRouteService) HandleCreateRoute(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TenantID            int64  `json:"tenant_id"`
		MaterialID          int64  `json:"material_id"`
		EquipmentTypeCode   string `json:"equipment_type_code"` // empty = universal
		Name                string `json:"name"`
		Remark              string `json:"remark"`
		IsActive            bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	pr, err := s.uc.CreateRoute(r.Context(), req.TenantID, req.MaterialID, req.EquipmentTypeCode, req.Name, req.Remark, req.IsActive)
	if err != nil {
		code := http.StatusBadRequest
		if err != biz.ErrInvalidInput {
			code = http.StatusInternalServerError
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": pr})
}

// HandleGetRoute GET /api/v1/order/manufacturing-routes/{id}
func (s *ManufacturingRouteService) HandleGetRoute(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tid, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	if id <= 0 || tid <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id and tenant_id required"})
		return
	}
	pr, err := s.uc.GetRoute(r.Context(), id, tid)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if pr == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": pr})
}

// HandleUpdateRoute PUT /api/v1/order/manufacturing-routes/{id}
func (s *ManufacturingRouteService) HandleUpdateRoute(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		TenantID          int64   `json:"tenant_id"`
		Name              string  `json:"name"`
		Remark            string  `json:"remark"`
		IsActive          *bool   `json:"is_active"`
		EquipmentTypeCode *string `json:"equipment_type_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if id <= 0 || req.TenantID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id and tenant_id required"})
		return
	}
	existing, err := s.uc.GetRoute(r.Context(), id, req.TenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if existing == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
		return
	}
	if req.Name != "" {
		existing.Name = req.Name
	}
	existing.Remark = req.Remark
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	if req.EquipmentTypeCode != nil {
		existing.EquipmentTypeCode = strings.TrimSpace(*req.EquipmentTypeCode)
	}
	if err := s.uc.UpdateRoute(r.Context(), existing); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

// HandleGetSteps GET /api/v1/order/manufacturing-routes/{id}/steps
func (s *ManufacturingRouteService) HandleGetSteps(w http.ResponseWriter, r *http.Request) {
	rid, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tid, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	if rid <= 0 || tid <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id and tenant_id required"})
		return
	}
	pr, err := s.uc.GetRoute(r.Context(), rid, tid)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if pr == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
		return
	}
	steps, err := s.uc.Steps(r.Context(), rid)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": steps})
}

type replaceStepsBody struct {
	TenantID int64                   `json:"tenant_id"`
	Steps    []*biz.ProductRouteStep `json:"steps"`
}

// HandleReplaceSteps PUT /api/v1/order/manufacturing-routes/{id}/steps
func (s *ManufacturingRouteService) HandleReplaceSteps(w http.ResponseWriter, r *http.Request) {
	rid, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var body replaceStepsBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if rid <= 0 || body.TenantID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id and tenant_id required"})
		return
	}
	if err := s.uc.ReplaceSteps(r.Context(), rid, body.TenantID, body.Steps); err != nil {
		code := http.StatusBadRequest
		if err == biz.ErrProductRouteNotFound {
			code = http.StatusNotFound
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "steps replaced"})
}

// HandleApplyEquipmentPreset POST /api/v1/order/manufacturing-routes/{id}/apply-equipment-preset
func (s *ManufacturingRouteService) HandleApplyEquipmentPreset(w http.ResponseWriter, r *http.Request) {
	rid, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		TenantID          int64 `json:"tenant_id"`
		TenantIDCamel     int64 `json:"tenantId"`
		DefaultDeptID     int64 `json:"default_dept_id"`
		DefaultDeptIDCamel int64 `json:"defaultDeptId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	tid := req.TenantID
	if tid == 0 {
		tid = req.TenantIDCamel
	}
	deptID := req.DefaultDeptID
	if deptID == 0 {
		deptID = req.DefaultDeptIDCamel
	}
	if rid <= 0 || tid <= 0 || deptID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id, tenant_id and default_dept_id required"})
		return
	}
	if err := s.uc.ApplyEquipmentPresetSteps(r.Context(), rid, tid, deptID); err != nil {
		switch {
		case errors.Is(err, biz.ErrProductRouteNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case errors.Is(err, biz.ErrEquipmentPresetNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case errors.Is(err, biz.ErrInvalidInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "preset steps applied"})
}

// HandleGenerate POST /api/v1/order/manufacturing-routes/{id}/generate-work-orders
func (s *ManufacturingRouteService) HandleGenerateWorkOrders(w http.ResponseWriter, r *http.Request) {
	rid, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		TenantID          int64  `json:"tenant_id"`
		MaterialID        int64  `json:"material_id"`
		ContractLabel     string `json:"contract_label"`
		TotalUnits        int    `json:"total_units"`
		StartUnit         int    `json:"start_unit"`
		EndUnit           int    `json:"end_unit"`
		PlanStart         string `json:"plan_start"`
		PlanEnd           string `json:"plan_end"`
		Priority          int8   `json:"priority"`
		CreatedBy         int64  `json:"created_by"`
		ClientBatchID     string `json:"client_batch_id"`
		ExtraDescription  string `json:"extra_description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if rid <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid route id"})
		return
	}
	if req.StartUnit <= 0 {
		req.StartUnit = 1
	}
	gen := &biz.GenerateFromRouteReq{
		TenantID:          req.TenantID,
		RouteID:           rid,
		MaterialID:        req.MaterialID,
		ContractLabel:     req.ContractLabel,
		TotalUnits:        req.TotalUnits,
		StartUnit:         req.StartUnit,
		EndUnit:           req.EndUnit,
		PlanStart:         req.PlanStart,
		PlanEnd:           req.PlanEnd,
		Priority:          req.Priority,
		CreatedBy:         req.CreatedBy,
		ClientBatchID:     req.ClientBatchID,
		ExtraDescription:  req.ExtraDescription,
	}
	if gen.EndUnit == 0 && gen.TotalUnits >= gen.StartUnit {
		gen.EndUnit = gen.TotalUnits
	}
	created, err := s.uc.GenerateWorkOrders(r.Context(), gen)
	if err != nil {
		code := http.StatusBadRequest
		if err == biz.ErrProductRouteNotFound {
			code = http.StatusNotFound
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message":     "generated",
		"batch_id":    firstBatchID(created),
		"work_orders": created,
	})
}

func firstBatchID(orders []*biz.WorkOrder) string {
	for _, o := range orders {
		if o.RouteBatchID != "" {
			return o.RouteBatchID
		}
	}
	return ""
}
