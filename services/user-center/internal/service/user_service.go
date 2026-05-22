package service

import (
	"fmt"
	"strconv"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// UserService handles HTTP requests for user management.
type UserService struct {
	uc *biz.UserUseCase
}

// NewUserService creates a new UserService.
func NewUserService(uc *biz.UserUseCase) *UserService {
	return &UserService{uc: uc}
}

// CreateUserRequest is the request body for creating a user.
type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	TenantId int64  `json:"tenant_id"`
	DeptId   int64  `json:"dept_id"`
}

// CreateUserResponse is the response for creating a user.
type CreateUserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	TenantId int64  `json:"tenant_id"`
	DeptId   int64  `json:"dept_id"`
	Status   int32  `json:"status"`
}

// Create handles POST /api/v1/users
func (s *UserService) Create(ctx http.Context) error {
	req := new(CreateUserRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	u := &biz.User{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
		Phone:    req.Phone,
		Email:    req.Email,
		TenantId: req.TenantId,
		DeptId:   req.DeptId,
		Status:   1,
	}

	if err := s.uc.Create(ctx, u); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, &CreateUserResponse{
		ID:       u.ID,
		Username: u.Username,
		Nickname: u.Nickname,
		Phone:    u.Phone,
		Email:    u.Email,
		TenantId: u.TenantId,
		DeptId:   u.DeptId,
		Status:   u.Status,
	})
}

// UpdateUserRequest is the request body for updating a user.
type UpdateUserRequest struct {
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Status   int32  `json:"status"`
	DeptId   int64  `json:"dept_id"`
}

// Update handles PUT /api/v1/users/:id
func (s *UserService) Update(ctx http.Context) error {
	req := new(UpdateUserRequest)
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

	u := &biz.User{
		ID:       id,
		Nickname: req.Nickname,
		Phone:    req.Phone,
		Email:    req.Email,
		Status:   req.Status,
		DeptId:   req.DeptId,
	}

	if err := s.uc.Update(ctx, u); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "user updated successfully",
	})
}

// Get handles GET /api/v1/users/:id
func (s *UserService) Get(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	u, err := s.uc.Get(ctx, id)
	if err != nil {
		return toHTTPError(err)
	}

	// Never expose password hash
	u.Password = ""

	return ctx.Result(200, u)
}

// List handles GET /api/v1/users
func (s *UserService) List(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	deptIdStr := ctx.Query().Get("dept_id")
	pageStr := ctx.Query().Get("page")
	pageSizeStr := ctx.Query().Get("page_size")

	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)
	deptId, _ := strconv.ParseInt(deptIdStr, 10, 64)
	page := int32(1)
	pageSize := int32(20)

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = int32(p)
	}
	if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
		pageSize = int32(ps)
	}

	users, total, err := s.uc.List(ctx, tenantId, deptId, page, pageSize)
	if err != nil {
		return toHTTPError(err)
	}

	// Never expose password hashes
	for _, u := range users {
		u.Password = ""
	}

	return ctx.Result(200, map[string]interface{}{
		"code":    0,
		"message": "",
		"data": map[string]interface{}{
			"data":  users,
			"total": total,
			"page":  page,
			"limit": pageSize,
		},
	})
}

// ResetPasswordRequest is the request body for resetting a user's password.
type ResetPasswordRequest struct {
	Password string `json:"password"`
}

// ResetPassword handles PUT /api/v1/users/:id/reset-password
func (s *UserService) ResetPassword(ctx http.Context) error {
	req := new(ResetPasswordRequest)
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

	if err := s.uc.ResetPassword(ctx, id, req.Password); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "password reset successfully",
	})
}
