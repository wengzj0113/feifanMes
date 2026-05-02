package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"feifanMES/services/api-gateway/internal/biz"
	"feifanMES/services/api-gateway/pkg/middleware"

	"golang.org/x/crypto/bcrypt"
)

// ---------- Mock repo ----------

type mockRepo struct {
	findUserByUsername  func(ctx context.Context, tenantCode, username string) (*biz.User, error)
	findUserByID        func(ctx context.Context, tenantID, userID int64) (*biz.User, error)
	saveRefreshToken    func(ctx context.Context, userID int64, token string, ttl time.Duration) error
	consumeRefreshToken func(ctx context.Context, token string) (int64, error)
	addToBlacklist      func(ctx context.Context, token string, ttl time.Duration) error
	isBlacklisted       func(ctx context.Context, token string) bool
	findTenantByCode    func(ctx context.Context, code string) (*biz.Tenant, error)
	findUserRoles       func(ctx context.Context, tenantID, userID int64) ([]string, error)
	findUserPermissions func(ctx context.Context, tenantID, userID int64) ([]string, error)
}

func (m *mockRepo) FindUserByUsername(ctx context.Context, tenantCode, username string) (*biz.User, error) {
	if m.findUserByUsername == nil {
		panic("unexpected call to FindUserByUsername")
	}
	return m.findUserByUsername(ctx, tenantCode, username)
}
func (m *mockRepo) FindUserByID(ctx context.Context, tenantID, userID int64) (*biz.User, error) {
	if m.findUserByID == nil {
		panic("unexpected call to FindUserByID")
	}
	return m.findUserByID(ctx, tenantID, userID)
}
func (m *mockRepo) SaveRefreshToken(ctx context.Context, userID int64, token string, ttl time.Duration) error {
	if m.saveRefreshToken == nil {
		panic("unexpected call to SaveRefreshToken")
	}
	return m.saveRefreshToken(ctx, userID, token, ttl)
}
func (m *mockRepo) ConsumeRefreshToken(ctx context.Context, token string) (int64, error) {
	if m.consumeRefreshToken == nil {
		panic("unexpected call to ConsumeRefreshToken")
	}
	return m.consumeRefreshToken(ctx, token)
}
func (m *mockRepo) AddToBlacklist(ctx context.Context, token string, ttl time.Duration) error {
	if m.addToBlacklist == nil {
		panic("unexpected call to AddToBlacklist")
	}
	return m.addToBlacklist(ctx, token, ttl)
}
func (m *mockRepo) IsBlacklisted(ctx context.Context, token string) bool {
	if m.isBlacklisted == nil {
		return false
	}
	return m.isBlacklisted(ctx, token)
}
func (m *mockRepo) FindTenantByCode(ctx context.Context, code string) (*biz.Tenant, error) {
	if m.findTenantByCode == nil {
		panic("unexpected call to FindTenantByCode")
	}
	return m.findTenantByCode(ctx, code)
}
func (m *mockRepo) FindUserRoles(ctx context.Context, tenantID, userID int64) ([]string, error) {
	if m.findUserRoles == nil {
		panic("unexpected call to FindUserRoles")
	}
	return m.findUserRoles(ctx, tenantID, userID)
}
func (m *mockRepo) FindUserPermissions(ctx context.Context, tenantID, userID int64) ([]string, error) {
	if m.findUserPermissions == nil {
		panic("unexpected call to FindUserPermissions")
	}
	return m.findUserPermissions(ctx, tenantID, userID)
}

// ---------- Helpers ----------

const testSecret = "service-test-secret"

func svcUseCase(m *mockRepo) *biz.AuthUseCase {
	return biz.NewAuthUseCase(m, testSecret, time.Hour, 24*time.Hour)
}

func expectedBizError(t *testing.T, err error, code int, reason string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected BizError(%d, %s), got nil", code, reason)
	}
	var be *biz.BizError
	if !errors.As(err, &be) {
		t.Fatalf("expected *biz.BizError, got %T: %v", err, err)
	}
	if be.Code != code {
		t.Errorf("BizError.Code = %d, want %d", be.Code, code)
	}
	if be.Reason != reason {
		t.Errorf("BizError.Reason = %s, want %s", be.Reason, reason)
	}
}

// ---------- Tests ----------

func TestLogin_EmptyFields(t *testing.T) {
	svc := NewAuthService(svcUseCase(&mockRepo{}))

	tests := []struct {
		name string
		req  *LoginRequest
	}{
		{
			name: "all fields empty",
			req:  &LoginRequest{Username: "", Password: "", TenantCode: ""},
		},
		{
			name: "empty username",
			req:  &LoginRequest{Username: "", Password: "pass", TenantCode: "tenant"},
		},
		{
			name: "empty password",
			req:  &LoginRequest{Username: "user", Password: "", TenantCode: "tenant"},
		},
		{
			name: "empty tenant code",
			req:  &LoginRequest{Username: "user", Password: "pass", TenantCode: ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Login(context.Background(), tt.req)
			expectedBizError(t, err, 400, "BAD_REQUEST")
		})
	}
}

func TestLogin_Success(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	repo := &mockRepo{
		findTenantByCode: func(_ context.Context, code string) (*biz.Tenant, error) {
			return &biz.Tenant{ID: 1, TenantCode: code, Status: 1}, nil
		},
		findUserByUsername: func(_ context.Context, _, _ string) (*biz.User, error) {
			return &biz.User{ID: 100, Username: "jane", Password: string(hash), TenantID: 1, Nickname: "Jane"}, nil
		},
		findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
			return []string{"admin"}, nil
		},
		saveRefreshToken: func(_ context.Context, _ int64, _ string, _ time.Duration) error {
			return nil
		},
	}
	svc := NewAuthService(svcUseCase(repo))

	resp, err := svc.Login(context.Background(), &LoginRequest{
		Username: "jane", Password: "secret", TenantCode: "test",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("Code = %d, want 0", resp.Code)
	}
	if resp.Message != "success" {
		t.Errorf("Message = %s, want success", resp.Message)
	}
	if resp.Token == "" {
		t.Error("Token must not be empty")
	}
	if resp.RefreshToken == "" {
		t.Error("RefreshToken must not be empty")
	}
}

func TestLogin_BizErrorPropagation(t *testing.T) {
	repo := &mockRepo{
		findTenantByCode: func(_ context.Context, _ string) (*biz.Tenant, error) {
			return nil, errors.New("not found")
		},
	}
	svc := NewAuthService(svcUseCase(repo))

	_, err := svc.Login(context.Background(), &LoginRequest{
		Username: "x", Password: "y", TenantCode: "missing",
	})
	expectedBizError(t, err, 404, "TENANT_NOT_FOUND")
}

func TestRefresh_EmptyToken(t *testing.T) {
	svc := NewAuthService(svcUseCase(&mockRepo{}))

	_, err := svc.Refresh(context.Background(), &RefreshRequest{RefreshToken: ""})
	expectedBizError(t, err, 400, "BAD_REQUEST")
}

func TestRefresh_Success(t *testing.T) {
	repo := &mockRepo{
		consumeRefreshToken: func(_ context.Context, _ string) (int64, error) {
			return 100, nil
		},
		findUserByID: func(_ context.Context, _, uid int64) (*biz.User, error) {
			return &biz.User{ID: uid, Username: "jane", TenantID: 1, Nickname: "Jane"}, nil
		},
		findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
			return []string{"admin"}, nil
		},
		saveRefreshToken: func(_ context.Context, _ int64, _ string, _ time.Duration) error {
			return nil
		},
	}
	svc := NewAuthService(svcUseCase(repo))

	resp, err := svc.Refresh(context.Background(), &RefreshRequest{RefreshToken: "some-valid-token"})
	if err != nil {
		t.Fatalf("Refresh failed: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("Code = %d, want 0", resp.Code)
	}
	if resp.Token == "" {
		t.Error("Token must not be empty")
	}
	if resp.RefreshToken == "" {
		t.Error("RefreshToken must not be empty")
	}
}

func TestLogout_EmptyToken(t *testing.T) {
	svc := NewAuthService(svcUseCase(&mockRepo{}))

	_, err := svc.Logout(context.Background(), &LogoutRequest{Token: ""})
	expectedBizError(t, err, 400, "BAD_REQUEST")
}

func TestLogout_Success(t *testing.T) {
	var blacklistedToken string
	repo := &mockRepo{
		addToBlacklist: func(_ context.Context, token string, _ time.Duration) error {
			blacklistedToken = token
			return nil
		},
	}
	svc := NewAuthService(svcUseCase(repo))

	resp, err := svc.Logout(context.Background(), &LogoutRequest{Token: "my-access-token"})
	if err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("Code = %d, want 0", resp.Code)
	}
	if resp.Message != "success" {
		t.Errorf("Message = %s, want success", resp.Message)
	}
	if blacklistedToken != "my-access-token" {
		t.Errorf("token blacklisted = %q, want %q", blacklistedToken, "my-access-token")
	}
}

func TestLogout_RepoError(t *testing.T) {
	repo := &mockRepo{
		addToBlacklist: func(_ context.Context, _ string, _ time.Duration) error {
			return errors.New("redis down")
		},
	}
	svc := NewAuthService(svcUseCase(repo))

	_, err := svc.Logout(context.Background(), &LogoutRequest{Token: "token"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMe_WithoutClaims(t *testing.T) {
	svc := NewAuthService(svcUseCase(&mockRepo{}))

	_, err := svc.Me(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, biz.ErrTokenInvalid) {
		t.Errorf("expected ErrTokenInvalid, got %v", err)
	}
}

func TestMe_Success(t *testing.T) {
	repo := &mockRepo{
		findUserByID: func(_ context.Context, _, uid int64) (*biz.User, error) {
			return &biz.User{
				ID: uid, Username: "john", Nickname: "John Doe", TenantID: 5,
			}, nil
		},
		findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
			return []string{"viewer"}, nil
		},
		findUserPermissions: func(_ context.Context, _, _ int64) ([]string, error) {
			return []string{"read:order"}, nil
		},
	}
	svc := NewAuthService(svcUseCase(repo))

	// Simulate an authenticated context with claims.
	ctx := middleware.NewAuthContext(context.Background(), &biz.CustomClaims{
		UserID: 42, TenantID: 5, Roles: []string{"viewer"},
	})

	resp, err := svc.Me(ctx)
	if err != nil {
		t.Fatalf("Me failed: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("Code = %d, want 0", resp.Code)
	}
	if resp.Message != "success" {
		t.Errorf("Message = %s, want success", resp.Message)
	}
	if resp.UserID != 42 {
		t.Errorf("UserID = %d, want 42", resp.UserID)
	}
	if resp.Username != "john" {
		t.Errorf("Username = %s, want john", resp.Username)
	}
	if resp.Nickname != "John Doe" {
		t.Errorf("Nickname = %s, want John Doe", resp.Nickname)
	}
	if resp.TenantID != 5 {
		t.Errorf("TenantID = %d, want 5", resp.TenantID)
	}
	if len(resp.Roles) != 1 || resp.Roles[0] != "viewer" {
		t.Errorf("Roles = %v, want [viewer]", resp.Roles)
	}
	if len(resp.Permissions) != 1 || resp.Permissions[0] != "read:order" {
		t.Errorf("Permissions = %v, want [read:order]", resp.Permissions)
	}
}

func TestMe_UserNotFound(t *testing.T) {
	repo := &mockRepo{
		findUserByID: func(_ context.Context, _, _ int64) (*biz.User, error) {
			return nil, errors.New("user deleted")
		},
	}
	svc := NewAuthService(svcUseCase(repo))

	ctx := middleware.NewAuthContext(context.Background(), &biz.CustomClaims{
		UserID: 999, TenantID: 1,
	})

	_, err := svc.Me(ctx)
	expectedBizError(t, err, 404, "USER_NOT_FOUND")
}

func TestExtractTokenFromHeader(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   string
	}{
		{name: "valid Bearer", header: "Bearer mytoken123", want: "mytoken123"},
		{name: "lowercase bearer", header: "bearer mytoken", want: ""},
		{name: "no prefix", header: "Basic dXNlcjpwYXNz", want: ""},
		{name: "empty string", header: "", want: ""},
		{name: "extra spaces", header: "Bearer   spaced-token  ", want: "spaced-token"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractTokenFromHeader(tt.header)
			if got != tt.want {
				t.Errorf("extractTokenFromHeader(%q) = %q, want %q", tt.header, got, tt.want)
			}
		})
	}
}

func TestWhitelistedPaths(t *testing.T) {
	paths := WhitelistedPaths()
	expected := []string{PathLogin, PathRefresh}
	if len(paths) != len(expected) {
		t.Fatalf("len(paths) = %d, want %d", len(paths), len(expected))
	}
	for i, p := range expected {
		if paths[i] != p {
			t.Errorf("paths[%d] = %q, want %q", i, paths[i], p)
		}
	}
}
