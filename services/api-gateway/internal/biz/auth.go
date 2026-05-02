package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ---------- Business errors ----------

// BizError is a domain-level error with an HTTP status code and a user-facing message.
type BizError struct {
	Code    int
	Reason  string
	Message string
}

func (e *BizError) Error() string {
	return fmt.Sprintf("[%d] %s: %s", e.Code, e.Reason, e.Message)
}

// NewError creates a BizError.
func NewError(code int, reason, message string) *BizError {
	return &BizError{Code: code, Reason: reason, Message: message}
}

// Sentinel business errors.
var (
	ErrInvalidCredentials = NewError(401, "INVALID_CREDENTIALS", "用户名或密码错误")
	ErrTokenExpired       = NewError(401, "TOKEN_EXPIRED", "Token已过期")
	ErrTokenInvalid       = NewError(401, "TOKEN_INVALID", "Token无效")
	ErrUserNotFound       = NewError(404, "USER_NOT_FOUND", "用户不存在")
	ErrTenantNotFound     = NewError(404, "TENANT_NOT_FOUND", "租户不存在")
	ErrRefreshUsed        = NewError(401, "REFRESH_TOKEN_USED", "RefreshToken已被使用")
	ErrRateLimited        = NewError(429, "RATE_LIMITED", "请求过于频繁，请稍后重试")
)

// IsBizError reports whether err is a BizError.
func IsBizError(err error) bool {
	var be *BizError
	return errors.As(err, &be)
}

// ---------- Value objects ----------

// LoginVO carries the token pair returned after a successful login or refresh.
type LoginVO struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// UserVO carries the user profile returned by Me().
type UserVO struct {
	UserID      int64    `json:"user_id"`
	Username    string   `json:"username"`
	Nickname    string   `json:"nickname"`
	TenantID    int64    `json:"tenant_id"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// ---------- JWT claims ----------

// CustomClaims extends the standard JWT claims with MES-specific fields.
type CustomClaims struct {
	UserID   int64    `json:"user_id"`
	TenantID int64    `json:"tenant_id"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

// ---------- Use case ----------

// AuthUseCase orchestrates authentication business logic.
type AuthUseCase struct {
	repo   AuthRepo
	secret []byte
	atTTL  time.Duration
	rtTTL  time.Duration
}

// NewAuthUseCase returns a new AuthUseCase.
func NewAuthUseCase(repo AuthRepo, secret string, atTTL, rtTTL time.Duration) *AuthUseCase {
	return &AuthUseCase{
		repo:   repo,
		secret: []byte(secret),
		atTTL:  atTTL,
		rtTTL:  rtTTL,
	}
}

// Login authenticates a user and returns a token pair.
func (uc *AuthUseCase) Login(ctx context.Context, username, password, tenantCode string) (*LoginVO, error) {
	// 1. Resolve tenant.
	tenant, err := uc.repo.FindTenantByCode(ctx, tenantCode)
	if err != nil {
		return nil, ErrTenantNotFound
	}
	if tenant.Status != 1 {
		return nil, NewError(403, "TENANT_DISABLED", "租户已被禁用")
	}

	// 2. Look up user.
	user, err := uc.repo.FindUserByUsername(ctx, tenantCode, username)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// 3. Verify password (bcrypt).
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// 4. Load roles.
	roles, err := uc.repo.FindUserRoles(ctx, tenant.ID, user.ID)
	if err != nil {
		roles = []string{}
	}

	// 5. Generate tokens.
	return uc.GenerateTokenPair(ctx, user.ID, tenant.ID, roles)
}

// Refresh validates a refresh token and issues a new pair (rotation).
func (uc *AuthUseCase) Refresh(ctx context.Context, refreshToken string) (*LoginVO, error) {
	// 1. Consume the old token (atomic Redis LUA ensures single-use).
	userID, err := uc.repo.ConsumeRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, ErrRefreshUsed
	}

	// 2. Look up the user with a zero tenantID placeholder; the real tenantID is
	//    stored alongside the token. We derive it from the user record.
	user, err := uc.repo.FindUserByID(ctx, 0, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 3. Refresh roles.
	roles, err := uc.repo.FindUserRoles(ctx, user.TenantID, user.ID)
	if err != nil {
		roles = []string{}
	}

	// 4. Issue new pair.
	return uc.GenerateTokenPair(ctx, user.ID, user.TenantID, roles)
}

// Logout adds the access token to a Redis blacklist for the remaining TTL.
func (uc *AuthUseCase) Logout(ctx context.Context, accessToken string, expiresIn int64) error {
	return uc.repo.AddToBlacklist(ctx, accessToken, time.Duration(expiresIn)*time.Second)
}

// Me returns the user profile, roles, and permissions.
func (uc *AuthUseCase) Me(ctx context.Context, userID, tenantID int64) (*UserVO, error) {
	user, err := uc.repo.FindUserByID(ctx, tenantID, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	roles, err := uc.repo.FindUserRoles(ctx, tenantID, userID)
	if err != nil {
		roles = []string{}
	}

	permissions, err := uc.repo.FindUserPermissions(ctx, tenantID, userID)
	if err != nil {
		permissions = []string{}
	}

	return &UserVO{
		UserID:      user.ID,
		Username:    user.Username,
		Nickname:    user.Nickname,
		TenantID:    user.TenantID,
		Roles:       roles,
		Permissions: permissions,
	}, nil
}

// GenerateTokenPair creates a new access + refresh token pair.
func (uc *AuthUseCase) GenerateTokenPair(ctx context.Context, userID, tenantID int64, roles []string) (*LoginVO, error) {
	now := time.Now()

	// Access token.
	accessClaims := &CustomClaims{
		UserID:   userID,
		TenantID: tenantID,
		Roles:    roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(uc.atTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "feifan-mes",
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(uc.secret)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	// Refresh token.
	refreshClaims := &jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(now.Add(uc.rtTTL)),
		IssuedAt:  jwt.NewNumericDate(now),
		ID:        fmt.Sprintf("rt_%d_%d", userID, now.UnixNano()),
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(uc.secret)
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	// Persist refresh token for rotation.
	if err := uc.repo.SaveRefreshToken(ctx, userID, refreshToken, uc.rtTTL); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return &LoginVO{
		Token:        accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(uc.atTTL.Seconds()),
	}, nil
}

// ValidateToken parses and validates a JWT access token, returning claims.
func (uc *AuthUseCase) ValidateToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrTokenInvalid
		}
		return uc.secret, nil
	})
	if err != nil {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}
