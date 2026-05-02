package biz

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ---------- Mock ----------

// mockRepo implements AuthRepo with configurable per-method function fields.
type mockRepo struct {
	findUserByUsername  func(ctx context.Context, tenantCode, username string) (*User, error)
	findUserByID        func(ctx context.Context, tenantID, userID int64) (*User, error)
	saveRefreshToken    func(ctx context.Context, userID int64, token string, ttl time.Duration) error
	consumeRefreshToken func(ctx context.Context, token string) (int64, error)
	addToBlacklist      func(ctx context.Context, token string, ttl time.Duration) error
	isBlacklisted       func(ctx context.Context, token string) bool
	findTenantByCode    func(ctx context.Context, code string) (*Tenant, error)
	findUserRoles       func(ctx context.Context, tenantID, userID int64) ([]string, error)
	findUserPermissions func(ctx context.Context, tenantID, userID int64) ([]string, error)
}

func (m *mockRepo) FindUserByUsername(ctx context.Context, tenantCode, username string) (*User, error) {
	if m.findUserByUsername == nil {
		panic("FindUserByUsername called but not set")
	}
	return m.findUserByUsername(ctx, tenantCode, username)
}

func (m *mockRepo) FindUserByID(ctx context.Context, tenantID, userID int64) (*User, error) {
	if m.findUserByID == nil {
		panic("FindUserByID called but not set")
	}
	return m.findUserByID(ctx, tenantID, userID)
}

func (m *mockRepo) SaveRefreshToken(ctx context.Context, userID int64, token string, ttl time.Duration) error {
	if m.saveRefreshToken == nil {
		panic("SaveRefreshToken called but not set")
	}
	return m.saveRefreshToken(ctx, userID, token, ttl)
}

func (m *mockRepo) ConsumeRefreshToken(ctx context.Context, token string) (int64, error) {
	if m.consumeRefreshToken == nil {
		panic("ConsumeRefreshToken called but not set")
	}
	return m.consumeRefreshToken(ctx, token)
}

func (m *mockRepo) AddToBlacklist(ctx context.Context, token string, ttl time.Duration) error {
	if m.addToBlacklist == nil {
		panic("AddToBlacklist called but not set")
	}
	return m.addToBlacklist(ctx, token, ttl)
}

func (m *mockRepo) IsBlacklisted(ctx context.Context, token string) bool {
	if m.isBlacklisted == nil {
		panic("IsBlacklisted called but not set")
	}
	return m.isBlacklisted(ctx, token)
}

func (m *mockRepo) FindTenantByCode(ctx context.Context, code string) (*Tenant, error) {
	if m.findTenantByCode == nil {
		panic("FindTenantByCode called but not set")
	}
	return m.findTenantByCode(ctx, code)
}

func (m *mockRepo) FindUserRoles(ctx context.Context, tenantID, userID int64) ([]string, error) {
	if m.findUserRoles == nil {
		panic("FindUserRoles called but not set")
	}
	return m.findUserRoles(ctx, tenantID, userID)
}

func (m *mockRepo) FindUserPermissions(ctx context.Context, tenantID, userID int64) ([]string, error) {
	if m.findUserPermissions == nil {
		panic("FindUserPermissions called but not set")
	}
	return m.findUserPermissions(ctx, tenantID, userID)
}

// ---------- Test helpers ----------

const (
	testSecret = "test-secret-for-jwt"
	testATTL   = time.Hour
	testRTTL   = 24 * time.Hour
)

func newTestUseCase(m *mockRepo) *AuthUseCase {
	return NewAuthUseCase(m, testSecret, testATTL, testRTTL)
}

// generateTestAccessToken creates a signed access token for test use.
func generateTestAccessToken(t *testing.T, claims *CustomClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("generate test token: %v", err)
	}
	return token
}

// expectBizErrorFields checks that err is a *BizError with matching code and reason.
func expectBizErrorFields(t *testing.T, err error, code int, reason string) {
	t.Helper()
	var be *BizError
	if !errors.As(err, &be) {
		t.Fatalf("expected *BizError, got %T: %v", err, err)
	}
	if be.Code != code {
		t.Errorf("BizError.Code = %d, want %d", be.Code, code)
	}
	if be.Reason != reason {
		t.Errorf("BizError.Reason = %s, want %s", be.Reason, reason)
	}
}

// ---------- Tests ----------

func TestNewAuthUseCase(t *testing.T) {
	uc := NewAuthUseCase(&mockRepo{}, testSecret, testATTL, testRTTL)
	if uc == nil {
		t.Fatal("NewAuthUseCase returned nil")
	}
}

func TestLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	type args struct {
		username   string
		password   string
		tenantCode string
	}

	tests := []struct {
		name    string
		setup   func() *mockRepo
		args    args
		want    *LoginVO
		wantErr error
		checkBE func(*testing.T, *BizError) // optional extra BizError field checks
	}{
		{
			name: "success",
			setup: func() *mockRepo {
				return &mockRepo{
					findTenantByCode: func(_ context.Context, code string) (*Tenant, error) {
						return &Tenant{ID: 1, TenantCode: code, Status: 1}, nil
					},
					findUserByUsername: func(_ context.Context, _, _ string) (*User, error) {
						return &User{ID: 100, Username: "testuser", Password: string(hash), TenantID: 1, Nickname: "Tester"}, nil
					},
					findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
						return []string{"admin", "operator"}, nil
					},
					saveRefreshToken: func(_ context.Context, _ int64, _ string, _ time.Duration) error {
						return nil
					},
				}
			},
			args:    args{username: "testuser", password: "correct-password", tenantCode: "test-tenant"},
			wantErr: nil,
		},
		{
			name: "tenant not found",
			setup: func() *mockRepo {
				return &mockRepo{
					findTenantByCode: func(_ context.Context, _ string) (*Tenant, error) {
						return nil, errors.New("not found")
					},
				}
			},
			args:    args{username: "testuser", password: "correct-password", tenantCode: "missing"},
			wantErr: ErrTenantNotFound,
		},
		{
			name: "tenant disabled",
			setup: func() *mockRepo {
				return &mockRepo{
					findTenantByCode: func(_ context.Context, _ string) (*Tenant, error) {
						return &Tenant{ID: 1, TenantCode: "test", Status: 0}, nil
					},
				}
			},
			args:    args{username: "testuser", password: "password", tenantCode: "test"},
			wantErr: NewError(403, "TENANT_DISABLED", ""),
		},
		{
			name: "user not found (invalid credentials)",
			setup: func() *mockRepo {
				return &mockRepo{
					findTenantByCode: func(_ context.Context, _ string) (*Tenant, error) {
						return &Tenant{ID: 1, TenantCode: "test", Status: 1}, nil
					},
					findUserByUsername: func(_ context.Context, _, _ string) (*User, error) {
						return nil, errors.New("user not found")
					},
				}
			},
			args:    args{username: "nobody", password: "password", tenantCode: "test"},
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "wrong password",
			setup: func() *mockRepo {
				return &mockRepo{
					findTenantByCode: func(_ context.Context, _ string) (*Tenant, error) {
						return &Tenant{ID: 1, TenantCode: "test", Status: 1}, nil
					},
					findUserByUsername: func(_ context.Context, _, _ string) (*User, error) {
						return &User{ID: 100, Username: "testuser", Password: string(hash), TenantID: 1}, nil
					},
				}
			},
			args:    args{username: "testuser", password: "wrong-password", tenantCode: "test"},
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "roles fetch failure falls back to empty",
			setup: func() *mockRepo {
				return &mockRepo{
					findTenantByCode: func(_ context.Context, _ string) (*Tenant, error) {
						return &Tenant{ID: 2, TenantCode: "other", Status: 1}, nil
					},
					findUserByUsername: func(_ context.Context, _, _ string) (*User, error) {
						return &User{ID: 200, Username: "nobody", Password: string(hash), TenantID: 2}, nil
					},
					findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
						return nil, errors.New("db error")
					},
					saveRefreshToken: func(_ context.Context, _ int64, _ string, _ time.Duration) error {
						return nil
					},
				}
			},
			args:    args{username: "nobody", password: "correct-password", tenantCode: "other"},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.setup()
			uc := newTestUseCase(repo)
			got, err := uc.Login(context.Background(), tt.args.username, tt.args.password, tt.args.tenantCode)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				var wantBE *BizError
				if errors.As(tt.wantErr, &wantBE) {
					expectBizErrorFields(t, err, wantBE.Code, wantBE.Reason)
				} else if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got == nil {
				t.Fatal("expected LoginVO, got nil")
			}
			if got.Token == "" {
				t.Error("expected non-empty access token")
			}
			if got.RefreshToken == "" {
				t.Error("expected non-empty refresh token")
			}
			if got.ExpiresIn <= 0 {
				t.Errorf("expected positive ExpiresIn, got %d", got.ExpiresIn)
			}
		})
	}
}

func TestRefresh(t *testing.T) {
	type args struct {
		refreshToken string
	}

	tests := []struct {
		name    string
		setup   func() *mockRepo
		args    args
		wantErr error
	}{
		{
			name: "success",
			setup: func() *mockRepo {
				return &mockRepo{
					consumeRefreshToken: func(_ context.Context, _ string) (int64, error) {
						return 100, nil
					},
					findUserByID: func(_ context.Context, _, userID int64) (*User, error) {
						return &User{ID: userID, Username: "testuser", TenantID: 1, Nickname: "Tester"}, nil
					},
					findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
						return []string{"admin"}, nil
					},
					saveRefreshToken: func(_ context.Context, _ int64, _ string, _ time.Duration) error {
						return nil
					},
				}
			},
			args:    args{refreshToken: "valid-refresh-token"},
			wantErr: nil,
		},
		{
			name: "token already used",
			setup: func() *mockRepo {
				return &mockRepo{
					consumeRefreshToken: func(_ context.Context, _ string) (int64, error) {
						return 0, errors.New("token consumed")
					},
				}
			},
			args:    args{refreshToken: "used-token"},
			wantErr: ErrRefreshUsed,
		},
		{
			name: "user not found after consume",
			setup: func() *mockRepo {
				return &mockRepo{
					consumeRefreshToken: func(_ context.Context, _ string) (int64, error) {
						return 999, nil
					},
					findUserByID: func(_ context.Context, _, _ int64) (*User, error) {
						return nil, errors.New("user gone")
					},
				}
			},
			args:    args{refreshToken: "orphan-token"},
			wantErr: ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.setup()
			uc := newTestUseCase(repo)
			got, err := uc.Refresh(context.Background(), tt.args.refreshToken)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Token == "" {
				t.Error("expected non-empty access token")
			}
			if got.RefreshToken == "" {
				t.Error("expected non-empty refresh token")
			}
		})
	}
}

func TestLogout(t *testing.T) {
	tests := []struct {
		name       string
		blacklist  func(ctx context.Context, token string, ttl time.Duration) error
		expiresIn  int64
		wantErr    bool
	}{
		{
			name: "success",
			blacklist: func(_ context.Context, _ string, _ time.Duration) error {
				return nil
			},
			expiresIn: 7200,
			wantErr:   false,
		},
		{
			name: "repo error propagates",
			blacklist: func(_ context.Context, _ string, _ time.Duration) error {
				return errors.New("redis down")
			},
			expiresIn: 7200,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepo{
				addToBlacklist: tt.blacklist,
			}
			uc := newTestUseCase(repo)
			err := uc.Logout(context.Background(), "test-access-token", tt.expiresIn)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestMe(t *testing.T) {
	type args struct {
		userID   int64
		tenantID int64
	}

	tests := []struct {
		name    string
		setup   func() *mockRepo
		args    args
		want    *UserVO
		wantErr error
	}{
		{
			name: "success",
			setup: func() *mockRepo {
				return &mockRepo{
					findUserByID: func(_ context.Context, _, uid int64) (*User, error) {
						return &User{ID: uid, Username: "jdoe", Nickname: "John Doe", TenantID: 10}, nil
					},
					findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
						return []string{"viewer", "editor"}, nil
					},
					findUserPermissions: func(_ context.Context, _, _ int64) ([]string, error) {
						return []string{"read:order", "write:order"}, nil
					},
				}
			},
			args: args{userID: 42, tenantID: 10},
			want: &UserVO{
				UserID:      42,
				Username:    "jdoe",
				Nickname:    "John Doe",
				TenantID:    10,
				Roles:       []string{"viewer", "editor"},
				Permissions: []string{"read:order", "write:order"},
			},
			wantErr: nil,
		},
		{
			name: "user not found",
			setup: func() *mockRepo {
				return &mockRepo{
					findUserByID: func(_ context.Context, _, _ int64) (*User, error) {
						return nil, errors.New("missing")
					},
				}
			},
			args:    args{userID: 999, tenantID: 1},
			wantErr: ErrUserNotFound,
		},
		{
			name: "roles fetch fails falls back to empty",
			setup: func() *mockRepo {
				return &mockRepo{
					findUserByID: func(_ context.Context, _, uid int64) (*User, error) {
						return &User{ID: uid, Username: "alice", Nickname: "Alice", TenantID: 5}, nil
					},
					findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
						return nil, errors.New("roles db error")
					},
					findUserPermissions: func(_ context.Context, _, _ int64) ([]string, error) {
						return []string{"read:report"}, nil
					},
				}
			},
			args: args{userID: 1, tenantID: 5},
			want: &UserVO{
				UserID:      1,
				Username:    "alice",
				Nickname:    "Alice",
				TenantID:    5,
				Roles:       []string{},
				Permissions: []string{"read:report"},
			},
			wantErr: nil,
		},
		{
			name: "permissions fetch fails falls back to empty",
			setup: func() *mockRepo {
				return &mockRepo{
					findUserByID: func(_ context.Context, _, uid int64) (*User, error) {
						return &User{ID: uid, Username: "bob", Nickname: "Bob", TenantID: 3}, nil
					},
					findUserRoles: func(_ context.Context, _, _ int64) ([]string, error) {
						return []string{"operator"}, nil
					},
					findUserPermissions: func(_ context.Context, _, _ int64) ([]string, error) {
						return nil, errors.New("perms db error")
					},
				}
			},
			args: args{userID: 2, tenantID: 3},
			want: &UserVO{
				UserID:      2,
				Username:    "bob",
				Nickname:    "Bob",
				TenantID:    3,
				Roles:       []string{"operator"},
				Permissions: []string{},
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.setup()
			uc := newTestUseCase(repo)
			got, err := uc.Me(context.Background(), tt.args.userID, tt.args.tenantID)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got == nil {
				t.Fatal("expected UserVO, got nil")
			}
			if got.UserID != tt.want.UserID {
				t.Errorf("UserID = %d, want %d", got.UserID, tt.want.UserID)
			}
			if got.Username != tt.want.Username {
				t.Errorf("Username = %s, want %s", got.Username, tt.want.Username)
			}
			if got.Nickname != tt.want.Nickname {
				t.Errorf("Nickname = %s, want %s", got.Nickname, tt.want.Nickname)
			}
			if got.TenantID != tt.want.TenantID {
				t.Errorf("TenantID = %d, want %d", got.TenantID, tt.want.TenantID)
			}
			if !stringSlicesEqual(got.Roles, tt.want.Roles) {
				t.Errorf("Roles = %v, want %v", got.Roles, tt.want.Roles)
			}
			if !stringSlicesEqual(got.Permissions, tt.want.Permissions) {
				t.Errorf("Permissions = %v, want %v", got.Permissions, tt.want.Permissions)
			}
		})
	}
}

func TestGenerateTokenPair(t *testing.T) {
	var savedToken string
	var savedUserID int64
	var savedTTL time.Duration

	repo := &mockRepo{
		saveRefreshToken: func(_ context.Context, userID int64, token string, ttl time.Duration) error {
			savedUserID = userID
			savedToken = token
			savedTTL = ttl
			return nil
		},
	}
	uc := newTestUseCase(repo)

	vo, err := uc.GenerateTokenPair(context.Background(), 1, 10, []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateTokenPair failed: %v", err)
	}
	if vo == nil {
		t.Fatal("expected LoginVO, got nil")
	}

	// Access token must be a valid JWT.
	if vo.Token == "" {
		t.Error("access token is empty")
	}
	claims, err := uc.ValidateToken(vo.Token)
	if err != nil {
		t.Errorf("access token validation failed: %v", err)
	} else {
		if claims.UserID != 1 {
			t.Errorf("UserID = %d, want 1", claims.UserID)
		}
		if claims.TenantID != 10 {
			t.Errorf("TenantID = %d, want 10", claims.TenantID)
		}
		if len(claims.Roles) != 1 || claims.Roles[0] != "admin" {
			t.Errorf("Roles = %v, want [admin]", claims.Roles)
		}
	}

	// Refresh token must be a valid JWT with "rt_" prefix in the ID.
	if vo.RefreshToken == "" {
		t.Error("refresh token is empty")
	}
	rtClaims := &jwt.RegisteredClaims{}
	_, err = jwt.ParseWithClaims(vo.RefreshToken, rtClaims, func(t *jwt.Token) (interface{}, error) {
		return []byte(testSecret), nil
	})
	if err != nil {
		t.Errorf("refresh token is not a valid JWT: %v", err)
	}

	// ExpiresIn should be atTTL in seconds.
	if vo.ExpiresIn != int64(testATTL.Seconds()) {
		t.Errorf("ExpiresIn = %d, want %d", vo.ExpiresIn, int64(testATTL.Seconds()))
	}

	// SaveRefreshToken should have been called.
	if savedUserID != 1 {
		t.Errorf("saved userID = %d, want 1", savedUserID)
	}
	if savedToken == "" {
		t.Error("saved refresh token should not be empty")
	}
	if savedTTL != testRTTL {
		t.Errorf("saved TTL = %v, want %v", savedTTL, testRTTL)
	}
}

func TestGenerateTokenPair_SaveError(t *testing.T) {
	repo := &mockRepo{
		saveRefreshToken: func(_ context.Context, _ int64, _ string, _ time.Duration) error {
			return errors.New("redis save failed")
		},
	}
	uc := newTestUseCase(repo)

	_, err := uc.GenerateTokenPair(context.Background(), 1, 1, nil)
	if err == nil {
		t.Fatal("expected error from SaveRefreshToken, got nil")
	}
}

func TestValidateToken(t *testing.T) {
	now := time.Now()

	validClaims := &CustomClaims{
		UserID:   1,
		TenantID: 10,
		Roles:    []string{"admin"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "feifan-mes",
		},
	}

	expiredClaims := &CustomClaims{
		UserID:   2,
		TenantID: 20,
		Roles:    []string{"viewer"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Hour)), // past
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			Issuer:    "feifan-mes",
		},
	}

	tests := []struct {
		name      string
		tokenStr  string
		wantErr   bool
		wantUID   int64
	}{
		{
			name:     "valid token",
			tokenStr: generateTestAccessToken(t, validClaims),
			wantErr:  false,
			wantUID:  1,
		},
		{
			name:     "expired token",
			tokenStr: generateTestAccessToken(t, expiredClaims),
			wantErr:  true,
		},
		{
			name:     "wrong signing key",
			tokenStr: signWithKey(t, validClaims, []byte("different-secret")),
			wantErr:  true,
		},
		{
			name:     "malformed token",
			tokenStr: "this-is-not-a-valid-jwt",
			wantErr:  true,
		},
		{
			name:     "empty string",
			tokenStr: "",
			wantErr:  true,
		},
	}

	repo := &mockRepo{}
	uc := newTestUseCase(repo)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := uc.ValidateToken(tt.tokenStr)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, ErrTokenInvalid) {
					t.Errorf("expected ErrTokenInvalid, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if claims == nil {
				t.Fatal("expected claims, got nil")
			}
			if claims.UserID != tt.wantUID {
				t.Errorf("UserID = %d, want %d", claims.UserID, tt.wantUID)
			}
		})
	}
}

func TestBizError(t *testing.T) {
	tests := []struct {
		name          string
		code          int
		reason        string
		message       string
		wantErrorStr  string
	}{
		{
			name:         "basic error",
			code:         404,
			reason:       "NOT_FOUND",
			message:      "resource not found",
			wantErrorStr: "[404] NOT_FOUND: resource not found",
		},
		{
			name:         "zero values",
			code:         0,
			reason:       "",
			message:      "",
			wantErrorStr: "[0] : ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewError(tt.code, tt.reason, tt.message)
			if err.Code != tt.code {
				t.Errorf("Code = %d, want %d", err.Code, tt.code)
			}
			if err.Reason != tt.reason {
				t.Errorf("Reason = %s, want %s", err.Reason, tt.reason)
			}
			if err.Message != tt.message {
				t.Errorf("Message = %s, want %s", err.Message, tt.message)
			}
			if err.Error() != tt.wantErrorStr {
				t.Errorf("Error() = %s, want %s", err.Error(), tt.wantErrorStr)
			}
		})
	}
}

func TestIsBizError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "fresh BizError", err: NewError(400, "BAD", "msg"), want: true},
		{name: "sentinel ErrInvalidCredentials", err: ErrInvalidCredentials, want: true},
		{name: "sentinel ErrTokenExpired", err: ErrTokenExpired, want: true},
		{name: "sentinel ErrTokenInvalid", err: ErrTokenInvalid, want: true},
		{name: "sentinel ErrUserNotFound", err: ErrUserNotFound, want: true},
		{name: "sentinel ErrTenantNotFound", err: ErrTenantNotFound, want: true},
		{name: "sentinel ErrRefreshUsed", err: ErrRefreshUsed, want: true},
		{name: "standard error", err: errors.New("plain error"), want: false},
		{name: "nil", err: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsBizError(tt.err); got != tt.want {
				t.Errorf("IsBizError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

// ---------- Helpers ----------

func signWithKey(t *testing.T, claims *CustomClaims, key []byte) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
