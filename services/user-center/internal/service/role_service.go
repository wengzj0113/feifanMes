package service

import (
	"fmt"
	"strconv"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// RoleService handles HTTP requests for role management and RBAC.
type RoleService struct {
	uc *biz.RoleUseCase
}

// NewRoleService creates a new RoleService.
func NewRoleService(uc *biz.RoleUseCase) *RoleService {
	return &RoleService{uc: uc}
}

// CreateRoleRequest is the request body for creating a role.
type CreateRoleRequest struct {
	RoleCode    string   `json:"role_code"`
	RoleName    string   `json:"role_name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
	TenantId    int64    `json:"tenant_id"`
}

// Create handles POST /api/v1/roles
func (s *RoleService) Create(ctx http.Context) error {
	req := new(CreateRoleRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	r := &biz.Role{
		RoleCode:    req.RoleCode,
		RoleName:    req.RoleName,
		Description: req.Description,
		Permissions: biz.Permissions(req.Permissions),
		TenantId:    req.TenantId,
		Status:      1,
	}

	if err := s.uc.Create(ctx, r); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, r)
}

// UpdateRoleRequest is the request body for updating a role.
type UpdateRoleRequest struct {
	RoleName    string   `json:"role_name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
	Status      int32    `json:"status"`
}

// Update handles PUT /api/v1/roles/:id
func (s *RoleService) Update(ctx http.Context) error {
	req := new(UpdateRoleRequest)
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

	r := &biz.Role{
		ID:          id,
		RoleName:    req.RoleName,
		Description: req.Description,
		Permissions: biz.Permissions(req.Permissions),
		Status:      req.Status,
	}

	if err := s.uc.Update(ctx, r); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "role updated successfully",
	})
}

// Get handles GET /api/v1/roles/:tenantId/:roleCode
func (s *RoleService) Get(ctx http.Context) error {
	tenantIdStr := ctx.Vars()["tenantId"]
	roleCode := ctx.Vars()["roleCode"]

	if len(tenantIdStr) == 0 {
		return fmt.Errorf("missing tenantId")
	}
	tenantId, err := strconv.ParseInt(tenantIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	if len(roleCode) == 0 {
		return fmt.Errorf("missing roleCode")
	}
	r, err := s.uc.Get(ctx, tenantId, roleCode[0])
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, r)
}

// Delete handles DELETE /api/v1/roles/:id
func (s *RoleService) Delete(ctx http.Context) error {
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
		"message": "role deleted successfully",
	})
}

// List handles GET /api/v1/roles
func (s *RoleService) List(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	pageStr := ctx.Query().Get("page")
	pageSizeStr := ctx.Query().Get("page_size")

	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)
	page := int32(1)
	pageSize := int32(20)

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = int32(p)
	}
	if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
		pageSize = int32(ps)
	}

	roles, total, err := s.uc.List(ctx, tenantId, page, pageSize)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"total": total,
		"page":  page,
		"limit": pageSize,
		"roles": roles,
	})
}

// AssignRoleRequest is the request body for assigning a role to a user.
type AssignRoleRequest struct {
	UserId   int64  `json:"user_id"`
	RoleCode string `json:"role_code"`
	TenantId int64  `json:"tenant_id"`
}

// AssignRole handles POST /api/v1/roles/assign
func (s *RoleService) AssignRole(ctx http.Context) error {
	req := new(AssignRoleRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	if err := s.uc.AssignRole(ctx, req.UserId, req.RoleCode, req.TenantId); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "role assigned successfully",
	})
}

// RevokeRole handles POST /api/v1/roles/revoke
func (s *RoleService) RevokeRole(ctx http.Context) error {
	req := new(AssignRoleRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	if err := s.uc.RevokeRole(ctx, req.UserId, req.RoleCode, req.TenantId); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "role revoked successfully",
	})
}

// GetUserRoles handles GET /api/v1/roles/user/:userId
func (s *RoleService) GetUserRoles(ctx http.Context) error {
	userIdStr := ctx.Vars()["userId"]
	if len(userIdStr) == 0 {
		return fmt.Errorf("missing userId")
	}
	userId, err := strconv.ParseInt(userIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	roles, err := s.uc.FindUserRoles(ctx, userId)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"user_id": userId,
		"roles":   roles,
	})
}

// BindDeptRoleRequest is the request body for binding a role to a department.
type BindDeptRoleRequest struct {
	TenantId int64  `json:"tenant_id"`
	DeptId   int64  `json:"dept_id"`
	RoleCode string `json:"role_code"`
}

// BindDeptRole handles POST /api/v1/roles/dept-bind
func (s *RoleService) BindDeptRole(ctx http.Context) error {
	req := new(BindDeptRoleRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	if err := s.uc.BindDeptRole(ctx, req.TenantId, req.DeptId, req.RoleCode); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "department role bound successfully",
	})
}

// UnbindDeptRole handles DELETE /api/v1/roles/dept-bind
func (s *RoleService) UnbindDeptRole(ctx http.Context) error {
	req := new(BindDeptRoleRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	if err := s.uc.UnbindDeptRole(ctx, req.TenantId, req.DeptId, req.RoleCode); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "department role unbound successfully",
	})
}

// ListDeptRoles handles GET /api/v1/roles/dept/:deptId
func (s *RoleService) ListDeptRoles(ctx http.Context) error {
	deptIdStr := ctx.Vars()["deptId"]
	if len(deptIdStr) == 0 {
		return fmt.Errorf("missing deptId")
	}
	deptId, err := strconv.ParseInt(deptIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	roles, err := s.uc.ListDeptRoles(ctx, deptId)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"dept_id": deptId,
		"roles":   roles,
	})
}
