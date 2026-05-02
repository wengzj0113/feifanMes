package service

import (
	"encoding/json"
	"net/http"

	"feifanMES/services/notification-center/internal/biz"
)

// TemplateService handles HTTP requests for template operations.
type TemplateService struct {
	svc *biz.TemplateService
}

// NewTemplateService creates a new HTTP TemplateService.
func NewTemplateService(svc *biz.TemplateService) *TemplateService {
	return &TemplateService{svc: svc}
}

// HandleCreate handles POST /api/v1/notification/templates
func (s *TemplateService) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TenantId     int64    `json:"tenant_id"`
		TemplateCode string   `json:"template_code"`
		TemplateName string   `json:"template_name"`
		EventType    string   `json:"event_type"`
		TitleTpl     string   `json:"title_tpl"`
		ContentTpl   string   `json:"content_tpl"`
		Channels     []string `json:"channels"`
		Status       int32    `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	t := &biz.Template{
		TenantId:     req.TenantId,
		TemplateCode: req.TemplateCode,
		TemplateName: req.TemplateName,
		EventType:    req.EventType,
		TitleTpl:     req.TitleTpl,
		ContentTpl:   req.ContentTpl,
		Channels:     req.Channels,
		Status:       req.Status,
	}
	if err := s.svc.Create(r.Context(), t); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "created"})
}

// HandleUpdate handles PUT /api/v1/notification/templates
func (s *TemplateService) HandleUpdate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Id           int64    `json:"id"`
		TemplateName string   `json:"template_name"`
		EventType    string   `json:"event_type"`
		TitleTpl     string   `json:"title_tpl"`
		ContentTpl   string   `json:"content_tpl"`
		Channels     []string `json:"channels"`
		Status       int32    `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	t := &biz.Template{
		Id:           req.Id,
		TemplateName: req.TemplateName,
		EventType:    req.EventType,
		TitleTpl:     req.TitleTpl,
		ContentTpl:   req.ContentTpl,
		Channels:     req.Channels,
		Status:       req.Status,
	}
	if err := s.svc.Update(r.Context(), t); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

// HandleList handles GET /api/v1/notification/templates
func (s *TemplateService) HandleList(w http.ResponseWriter, r *http.Request) {
	tenantId := int64(0) // from query param
	page := int32(1)
	pageSize := int32(20)

	templates, total, err := s.svc.List(r.Context(), tenantId, page, pageSize)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  templates,
		"total": total,
	})
}
