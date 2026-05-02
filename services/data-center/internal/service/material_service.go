package service

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"feifanMES/services/data-center/internal/biz"
)

// MaterialService handles HTTP requests for material operations.
type MaterialService struct {
	svc *biz.MaterialService
}

// NewMaterialService creates a new HTTP MaterialService.
func NewMaterialService(svc *biz.MaterialService) *MaterialService {
	return &MaterialService{svc: svc}
}

// HandleMaterials dispatches GET/POST for /api/v1/data/materials
func (s *MaterialService) HandleMaterials(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleList(w, r)
	case http.MethodPost:
		s.handleCreate(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

// HandleMaterialByID dispatches PUT/DELETE for /api/v1/data/materials/{id}
func (s *MaterialService) HandleMaterialByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPut:
		s.handleUpdate(w, r)
	case http.MethodDelete:
		s.handleDelete(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *MaterialService) handleList(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	keyword := r.URL.Query().Get("keyword")

	materials, total, err := s.svc.List(r.Context(), tenantID, keyword, int32(page), int32(pageSize))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  materials,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (s *MaterialService) handleCreate(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)

	var req struct {
		Code     string `json:"code"`
		Name     string `json:"name"`
		Spec     string `json:"spec"`
		Unit     string `json:"unit"`
		Category string `json:"category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	m := &biz.Material{
		Code:     req.Code,
		Name:     req.Name,
		Spec:     req.Spec,
		Unit:     req.Unit,
		Category: req.Category,
	}

	if err := s.svc.Create(r.Context(), tenantID, m); err != nil {
		code := http.StatusInternalServerError
		if strings.Contains(err.Error(), "invalid input") {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "created",
		"data":    m,
	})
}

func (s *MaterialService) handleUpdate(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/data/materials/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid material id"})
		return
	}

	var req struct {
		Code     string `json:"code"`
		Name     string `json:"name"`
		Spec     string `json:"spec"`
		Unit     string `json:"unit"`
		Category string `json:"category"`
		Status   int8   `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	m := &biz.Material{
		ID:       id,
		Code:     req.Code,
		Name:     req.Name,
		Spec:     req.Spec,
		Unit:     req.Unit,
		Category: req.Category,
		Status:   req.Status,
	}

	if err := s.svc.Update(r.Context(), tenantID, m); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

func (s *MaterialService) handleDelete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/data/materials/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid material id"})
		return
	}

	if err := s.svc.Delete(r.Context(), tenantID, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}
