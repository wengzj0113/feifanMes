package service

import (
	"fmt"
	"strconv"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// TenantService handles HTTP requests for tenant management.
type TenantService struct {
	uc *biz.TenantUseCase
}

// NewTenantService creates a new TenantService.
func NewTenantService(uc *biz.TenantUseCase) *TenantService {
	return &TenantService{uc: uc}
}

// CreateTenantRequest is the request body for creating a tenant.
type CreateTenantRequest struct {
	TenantCode string `json:"tenant_code"`
	TenantName string `json:"tenant_name"`
	Contact    string `json:"contact"`
	Phone      string `json:"phone"`
}

// CreateTenantResponse is the response for creating a tenant.
type CreateTenantResponse struct {
	ID         int64  `json:"id"`
	TenantCode string `json:"tenant_code"`
	TenantName string `json:"tenant_name"`
	Contact    string `json:"contact"`
	Phone      string `json:"phone"`
	Status     int32  `json:"status"`
}

// Create handles POST /api/v1/tenants
func (s *TenantService) Create(ctx http.Context) error {
	req := new(CreateTenantRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	t := &biz.Tenant{
		TenantCode: req.TenantCode,
		TenantName: req.TenantName,
		Contact:    req.Contact,
		Phone:      req.Phone,
		Status:     1,
	}

	if err := s.uc.Create(ctx, t); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, &CreateTenantResponse{
		ID:         t.ID,
		TenantCode: t.TenantCode,
		TenantName: t.TenantName,
		Contact:    t.Contact,
		Phone:      t.Phone,
		Status:     t.Status,
	})
}

// UpdateTenantRequest is the request body for updating a tenant.
type UpdateTenantRequest struct {
	ID         int64  `json:"id"`
	TenantName string `json:"tenant_name"`
	Contact    string `json:"contact"`
	Phone      string `json:"phone"`
	Status     int32  `json:"status"`
}

// Update handles PUT /api/v1/tenants/:id
func (s *TenantService) Update(ctx http.Context) error {
	req := new(UpdateTenantRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	t := &biz.Tenant{
		ID:         id,
		TenantName: req.TenantName,
		Contact:    req.Contact,
		Phone:      req.Phone,
		Status:     req.Status,
	}

	if err := s.uc.Update(ctx, t); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "tenant updated successfully",
	})
}

// Get handles GET /api/v1/tenants/:id
func (s *TenantService) Get(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	t, err := s.uc.Get(ctx, id)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, t)
}

// ListTenantRequest is the query parameters for listing tenants.
type ListTenantRequest struct {
	Page     int32 `json:"page"`
	PageSize int32 `json:"page_size"`
}

// List handles GET /api/v1/tenants
func (s *TenantService) List(ctx http.Context) error {
	pageStr := ctx.Query().Get("page")
	pageSizeStr := ctx.Query().Get("page_size")

	page := int32(1)
	pageSize := int32(20)

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = int32(p)
	}
	if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
		pageSize = int32(ps)
	}

	tenants, total, err := s.uc.List(ctx, page, pageSize)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"total":   total,
		"page":    page,
		"limit":   pageSize,
		"tenants": tenants,
	})
}
