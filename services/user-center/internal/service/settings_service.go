package service

import (
	"strconv"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// SettingsService handles HTTP requests for user settings (profile, tenant, password).
type SettingsService struct {
	userUC   *biz.UserUseCase
	tenantUC *biz.TenantUseCase
}

// NewSettingsService creates a new SettingsService.
func NewSettingsService(userUC *biz.UserUseCase, tenantUC *biz.TenantUseCase) *SettingsService {
	return &SettingsService{userUC: userUC, tenantUC: tenantUC}
}

// GetTenant handles GET /api/v1/settings/tenant — returns the tenant info for the current tenant.
func (s *SettingsService) GetTenant(ctx http.Context) error {
	tenantIDStr := ctx.Query().Get("tenant_id")
	tenantID, _ := strconv.ParseInt(tenantIDStr, 10, 64)
	if tenantID <= 0 {
		return ctx.Result(400, map[string]string{"error": "invalid tenant_id"})
	}

	t, err := s.tenantUC.Get(ctx, tenantID)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, t)
}

// UpdateTenant handles PUT /api/v1/settings/tenant — updates the current tenant.
func (s *SettingsService) UpdateTenant(ctx http.Context) error {
	tenantIDStr := ctx.Query().Get("tenant_id")
	tenantID, _ := strconv.ParseInt(tenantIDStr, 10, 64)

	var req struct {
		TenantName string `json:"tenant_name"`
		Contact    string `json:"contact"`
		Phone      string `json:"phone"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}

	t := &biz.Tenant{
		ID:         tenantID,
		TenantName: req.TenantName,
		Contact:    req.Contact,
		Phone:      req.Phone,
	}

	if err := s.tenantUC.Update(ctx, t); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "tenant updated successfully",
	})
}

// UpdateProfile handles PUT /api/v1/settings/profile — updates the current user's profile.
func (s *SettingsService) UpdateProfile(ctx http.Context) error {
	var req struct {
		UserID   int64  `json:"user_id"`
		Nickname string `json:"nickname"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}

	u := &biz.User{
		ID:       req.UserID,
		Nickname: req.Nickname,
		Phone:    req.Phone,
		Email:    req.Email,
	}

	if err := s.userUC.Update(ctx, u); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "profile updated successfully",
	})
}

// ChangePassword handles POST /api/v1/settings/change-password — changes the current user's password.
// Verifies old password before setting new one.
func (s *SettingsService) ChangePassword(ctx http.Context) error {
	var req struct {
		UserID      int64  `json:"user_id"`
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := ctx.Bind(&req); err != nil {
		return err
	}

	if err := s.userUC.ChangePassword(ctx, req.UserID, req.OldPassword, req.NewPassword); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "password changed successfully",
	})
}
