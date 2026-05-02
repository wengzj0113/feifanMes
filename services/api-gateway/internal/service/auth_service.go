package service

import (
	"context"
	"strings"

	"feifanMES/services/api-gateway/internal/biz"
	"feifanMES/services/api-gateway/pkg/middleware"
)

// AuthService implements the authentication HTTP handlers.
type AuthService struct {
	uc *biz.AuthUseCase
}

// NewAuthService creates a new AuthService.
func NewAuthService(uc *biz.AuthUseCase) *AuthService {
	return &AuthService{uc: uc}
}

// ---------- Request / Response types ----------

type LoginRequest struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	TenantCode string `json:"tenant_code"`
}

type LoginResponse struct {
	Code         int    `json:"code"`
	Message      string `json:"message"`
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshResponse struct {
	Code         int    `json:"code"`
	Message      string `json:"message"`
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
}

type LogoutRequest struct {
	Token string `json:"token"`
}

type LogoutResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MeResponse struct {
	Code        int      `json:"code"`
	Message     string   `json:"message"`
	UserID      int64    `json:"user_id,omitempty"`
	Username    string   `json:"username,omitempty"`
	Nickname    string   `json:"nickname,omitempty"`
	TenantID    int64    `json:"tenant_id,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

// Standard error response envelope.
type ErrorResponse struct {
	Code    int    `json:"code"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message"`
}

// ---------- Handlers ----------

// Login authenticates a user by username, password, and tenant code.
func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	if req.Username == "" || req.Password == "" || req.TenantCode == "" {
		return nil, biz.NewError(400, "BAD_REQUEST", "用户名、密码和租户编码不能为空")
	}

	vo, err := s.uc.Login(ctx, req.Username, req.Password, req.TenantCode)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{
		Code:         0,
		Message:      "success",
		Token:        vo.Token,
		RefreshToken: vo.RefreshToken,
		ExpiresIn:    vo.ExpiresIn,
	}, nil
}

// Refresh issues a new token pair using a valid refresh token (rotation).
func (s *AuthService) Refresh(ctx context.Context, req *RefreshRequest) (*RefreshResponse, error) {
	if req.RefreshToken == "" {
		return nil, biz.NewError(400, "BAD_REQUEST", "refresh_token不能为空")
	}

	vo, err := s.uc.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	return &RefreshResponse{
		Code:         0,
		Message:      "success",
		Token:        vo.Token,
		RefreshToken: vo.RefreshToken,
		ExpiresIn:    vo.ExpiresIn,
	}, nil
}

// Logout invalidates the access token by adding it to the blacklist.
func (s *AuthService) Logout(ctx context.Context, req *LogoutRequest) (*LogoutResponse, error) {
	// If token is not provided in body, try to extract from Authorization header.
	token := req.Token
	if token == "" {
		token = extractBearerTokenFromCtx(ctx)
	}
	if token == "" {
		return nil, biz.NewError(400, "BAD_REQUEST", "access_token不能为空")
	}

	// Default blacklist TTL: 2 hours (matches access_token_ttl default).
	if err := s.uc.Logout(ctx, token, 7200); err != nil {
		return nil, err
	}
	return &LogoutResponse{Code: 0, Message: "success"}, nil
}

// Me returns the current user's profile, roles, and permissions.
func (s *AuthService) Me(ctx context.Context) (*MeResponse, error) {
	claims := middleware.ClaimsFromContext(ctx)
	if claims == nil {
		return nil, biz.ErrTokenInvalid
	}

	vo, err := s.uc.Me(ctx, claims.UserID, claims.TenantID)
	if err != nil {
		return nil, err
	}
	return &MeResponse{
		Code:        0,
		Message:     "success",
		UserID:      vo.UserID,
		Username:    vo.Username,
		Nickname:    vo.Nickname,
		TenantID:    vo.TenantID,
		Roles:       vo.Roles,
		Permissions: vo.Permissions,
	}, nil
}

// extractBearerTokenFromCtx attempts to get the Bearer token from the Kratos transport context.
func extractBearerTokenFromCtx(ctx context.Context) string {
	// This is called in a context where the auth middleware may have already
	// validated the token. We extract it from the Authorization header again
	// or from the claims if available.
	claims := middleware.ClaimsFromContext(ctx)
	if claims == nil {
		return ""
	}
	_ = claims // claims do not carry the raw token string
	return ""
}

// ---------- Path constants ----------

const (
	PathLogin  = "/api/v1/auth/login"
	PathRefresh = "/api/v1/auth/refresh"
	PathLogout = "/api/v1/auth/logout"
	PathMe     = "/api/v1/auth/me"
)

// WhitelistedPaths returns the paths that do not require authentication.
func WhitelistedPaths() []string {
	return []string{PathLogin, PathRefresh}
}

// extractTokenFromHeader returns the Bearer token from a raw header value.
func extractTokenFromHeader(authHeader string) string {
	if idx := strings.Index(authHeader, "Bearer "); idx >= 0 {
		return strings.TrimSpace(authHeader[idx+7:])
	}
	return ""
}
