package service

import (
	"fmt"
	"strconv"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// DeptService handles HTTP requests for department management.
type DeptService struct {
	uc *biz.DeptUseCase
}

// NewDeptService creates a new DeptService.
func NewDeptService(uc *biz.DeptUseCase) *DeptService {
	return &DeptService{uc: uc}
}

// CreateDeptRequest is the request body for creating a department.
type CreateDeptRequest struct {
	DeptName     string `json:"dept_name"`
	DeptCode     string `json:"dept_code"`
	ParentId     int64  `json:"parent_id"`
	DeptLevel    int32  `json:"dept_level"`
	DeptType     int32  `json:"dept_type"`
	SortOrder    int32  `json:"sort_order"`
	HeadUserId   int64  `json:"head_user_id"`
	ContactPhone string `json:"contact_phone"`
	Location     string `json:"location"`
	TenantId     int64  `json:"tenant_id"`
}

// Create handles POST /api/v1/depts
func (s *DeptService) Create(ctx http.Context) error {
	req := new(CreateDeptRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	d := &biz.Dept{
		DeptName:     req.DeptName,
		DeptCode:     req.DeptCode,
		ParentId:     req.ParentId,
		DeptLevel:    req.DeptLevel,
		DeptType:     req.DeptType,
		SortOrder:    req.SortOrder,
		HeadUserId:   req.HeadUserId,
		ContactPhone: req.ContactPhone,
		Location:     req.Location,
		TenantId:     req.TenantId,
		Status:       1,
	}

	if err := s.uc.Create(ctx, d); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, d)
}

// UpdateDeptRequest is the request body for updating a department.
type UpdateDeptRequest struct {
	DeptName     string `json:"dept_name"`
	DeptCode     string `json:"dept_code"`
	ParentId     int64  `json:"parent_id"`
	DeptLevel    int32  `json:"dept_level"`
	DeptType     int32  `json:"dept_type"`
	SortOrder    int32  `json:"sort_order"`
	Status       int32  `json:"status"`
	HeadUserId   int64  `json:"head_user_id"`
	ContactPhone string `json:"contact_phone"`
	Location     string `json:"location"`
}

// Update handles PUT /api/v1/depts/:id
func (s *DeptService) Update(ctx http.Context) error {
	req := new(UpdateDeptRequest)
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

	d := &biz.Dept{
		ID:           id,
		DeptName:     req.DeptName,
		DeptCode:     req.DeptCode,
		ParentId:     req.ParentId,
		DeptLevel:    req.DeptLevel,
		DeptType:     req.DeptType,
		SortOrder:    req.SortOrder,
		Status:       req.Status,
		HeadUserId:   req.HeadUserId,
		ContactPhone: req.ContactPhone,
		Location:     req.Location,
	}

	if err := s.uc.Update(ctx, d); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "department updated successfully",
	})
}

// Delete handles DELETE /api/v1/depts/:id
func (s *DeptService) Delete(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	if err := s.uc.Delete(ctx, id); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "department deleted successfully",
	})
}

// Get handles GET /api/v1/depts/:id
func (s *DeptService) Get(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	d, err := s.uc.Get(ctx, id)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, d)
}

// List handles GET /api/v1/depts
func (s *DeptService) List(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)

	depts, err := s.uc.List(ctx, tenantId)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"departments": depts,
	})
}

// Tree handles GET /api/v1/depts/tree?tenant_id=X
func (s *DeptService) Tree(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)

	tree, err := s.uc.Tree(ctx, tenantId)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"tree": tree,
	})
}
