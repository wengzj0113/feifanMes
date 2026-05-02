package middleware

import (
	"context"
	"errors"
	"testing"
	"time"

	"feifanMES/services/api-gateway/internal/biz"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/golang-jwt/jwt/v5"
)

// ---------- Mock transport types ----------

type mockHeader struct {
	values map[string]string
}

func (h *mockHeader) Get(key string) string         { return h.values[key] }
func (h *mockHeader) Set(key, value string)          { h.values[key] = value }
func (h *mockHeader) Add(key, value string)          { h.values[key] = value }
func (h *mockHeader) Keys() []string {
	keys := make([]string, 0, len(h.values))
	for k := range h.values {
		keys = append(keys, k)
	}
	return keys
}
func (h *mockHeader) Values(key string) []string {
	if v, ok := h.values[key]; ok {
		return []string{v}
	}
	return nil
}

type mockTransport struct {
	operation     string
	requestHeader *mockHeader
}

func (m *mockTransport) Kind() transport.Kind           { return transport.KindHTTP }
func (m *mockTransport) Endpoint() string                { return "" }
func (m *mockTransport) Operation() string               { return m.operation }
func (m *mockTransport) RequestBody() interface{}        { return nil }
func (m *mockTransport) PathTemplate() string            { return "" }
func (m *mockTransport) RequestHeader() transport.Header { return m.requestHeader }
func (m *mockTransport) ReplyHeader() transport.Header {
	return &mockHeader{values: make(map[string]string)}
}

// ---------- mockRepo for the AuthUseCase used in middleware tests ----------

type mockRepo struct {
	isBlacklisted func(ctx context.Context, token string) bool
}

func (m *mockRepo) FindUserByUsername(_ context.Context, _, _ string) (*biz.User, error) {
	panic("unexpected call")
}
func (m *mockRepo) FindUserByID(_ context.Context, _, _ int64) (*biz.User, error) {
	panic("unexpected call")
}
func (m *mockRepo) SaveRefreshToken(_ context.Context, _ int64, _ string, _ time.Duration) error {
	panic("unexpected call")
}
func (m *mockRepo) ConsumeRefreshToken(_ context.Context, _ string) (int64, error) {
	panic("unexpected call")
}
func (m *mockRepo) AddToBlacklist(_ context.Context, _ string, _ time.Duration) error {
	panic("unexpected call")
}
func (m *mockRepo) IsBlacklisted(ctx context.Context, token string) bool {
	if m.isBlacklisted == nil {
		return false
	}
	return m.isBlacklisted(ctx, token)
}
func (m *mockRepo) FindTenantByCode(_ context.Context, _ string) (*biz.Tenant, error) {
	panic("unexpected call")
}
func (m *mockRepo) FindUserRoles(_ context.Context, _, _ int64) ([]string, error) {
	panic("unexpected call")
}
func (m *mockRepo) FindUserPermissions(_ context.Context, _, _ int64) ([]string, error) {
	panic("unexpected call")
}

// ---------- Helpers ----------

const (
	mwTestSecret = "middleware-test-secret"
)

func mwUseCase(blacklisted bool) *biz.AuthUseCase {
	return biz.NewAuthUseCase(&mockRepo{
		isBlacklisted: func(_ context.Context, _ string) bool {
			return blacklisted
		},
	}, mwTestSecret, time.Hour, 24*time.Hour)
}

// signAccessToken creates a signed JWT for test purposes.
func signAccessToken(t *testing.T, uid, tid int64) string {
	t.Helper()
	claims := &biz.CustomClaims{
		UserID:   uid,
		TenantID: tid,
		Roles:    []string{"admin"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "feifan-mes",
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(mwTestSecret))
	if err != nil {
		t.Fatalf("sign access token: %v", err)
	}
	return token
}

// ---------- Tests ----------

func TestNewAuthContext(t *testing.T) {
	claims := &biz.CustomClaims{UserID: 42, TenantID: 7}
	ctx := NewAuthContext(context.Background(), claims)

	got := ClaimsFromContext(ctx)
	if got == nil {
		t.Fatal("ClaimsFromContext returned nil")
	}
	if got.UserID != 42 {
		t.Errorf("UserID = %d, want 42", got.UserID)
	}
	if got.TenantID != 7 {
		t.Errorf("TenantID = %d, want 7", got.TenantID)
	}
}

func TestClaimsFromContext_NoClaims(t *testing.T) {
	got := ClaimsFromContext(context.Background())
	if got != nil {
		t.Fatal("ClaimsFromContext should return nil when no claims are stored")
	}
}

func TestClaimsFromContext_WrongType(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxKeyClaims{}, "not-a-claims-pointer")
	got := ClaimsFromContext(ctx)
	if got != nil {
		t.Fatal("ClaimsFromContext should return nil for non-*CustomClaims value")
	}
}

func TestAuth(t *testing.T) {
	validToken := signAccessToken(t, 1, 10)

	// successHandler is a test handler that returns a sentinel value.
	// It verifies claims are injected on authenticated requests.
	successHandler := func(ctx context.Context, req interface{}) (interface{}, error) {
		claims := ClaimsFromContext(ctx)
		if claims == nil {
			return nil, errors.New("claims missing from context")
		}
		return "passed", nil
	}

	// simpleHandler does not check claims — used when auth is skipped intentionally.
	simpleHandler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "passed", nil
	}

	type testCase struct {
		name       string
		uc         *biz.AuthUseCase
		blacklistFn BlacklistChecker
		whitelist  []string
		transport  *mockTransport
		handler    func(ctx context.Context, req interface{}) (interface{}, error)
		wantResp   interface{}
		wantErr    error
	}

	tests := []testCase{
		{
			name:       "whitelisted path skips auth",
			uc:         mwUseCase(false),
			whitelist:  []string{"/api/v1/auth/login"},
			transport: &mockTransport{
				operation: "/api/v1/auth/login",
			},
			handler:  simpleHandler,
			wantResp: "passed",
			wantErr:  nil,
		},
		{
			name:       "valid token passes auth",
			uc:         mwUseCase(false),
			whitelist:  nil,
			transport: &mockTransport{
				operation: "/api/v1/auth/me",
				requestHeader: &mockHeader{values: map[string]string{
					"Authorization": "Bearer " + validToken,
				}},
			},
			handler:  successHandler,
			wantResp: "passed",
			wantErr:  nil,
		},
		{
			name:      "blacklisted token rejected",
			uc:        mwUseCase(false),
			whitelist: nil,
			blacklistFn: func(_ context.Context, _ string) bool {
				return true
			},
			transport: &mockTransport{
				operation: "/api/v1/auth/me",
				requestHeader: &mockHeader{values: map[string]string{
					"Authorization": "Bearer " + validToken,
				}},
			},
			handler:  simpleHandler,
			wantResp: nil,
			wantErr:  biz.ErrTokenExpired,
		},
		{
			name:       "missing authorization header",
			uc:         mwUseCase(false),
			whitelist:  nil,
			transport: &mockTransport{
				operation:     "/api/v1/auth/me",
				requestHeader: &mockHeader{values: map[string]string{}},
			},
			handler:  simpleHandler,
			wantResp: nil,
			wantErr:  biz.ErrTokenInvalid,
		},
		{
			name:       "malformed Bearer prefix",
			uc:         mwUseCase(false),
			whitelist:  nil,
			transport: &mockTransport{
				operation: "/api/v1/auth/me",
				requestHeader: &mockHeader{values: map[string]string{
					"Authorization": "NotBearer token",
				}},
			},
			handler:  simpleHandler,
			wantResp: nil,
			wantErr:  biz.ErrTokenInvalid,
		},
		{
			name:       "invalid token signature",
			uc:         mwUseCase(false),
			whitelist:  nil,
			transport: &mockTransport{
				operation: "/api/v1/auth/me",
				requestHeader: &mockHeader{values: map[string]string{
					"Authorization": "Bearer invalid-token-here",
				}},
			},
			handler:  simpleHandler,
			wantResp: nil,
			wantErr:  biz.ErrTokenInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mw := Auth(tt.uc, tt.blacklistFn, tt.whitelist...)
			handler := mw(tt.handler)

			ctx := transport.NewServerContext(context.Background(), tt.transport)
			resp, err := handler(ctx, nil)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if err != tt.wantErr {
					t.Errorf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp != tt.wantResp {
				t.Errorf("resp = %v, want %v", resp, tt.wantResp)
			}
		})
	}
}

func TestAuth_BlacklistCheckerIntegration(t *testing.T) {
	// Test that a custom BlacklistChecker function is called and honoured.
	validToken := signAccessToken(t, 1, 1)
	var capturedToken string

	blacklistFn := func(ctx context.Context, token string) bool {
		capturedToken = token
		return false // not blacklisted -> allowed
	}

	uc := mwUseCase(false)
	mw := Auth(uc, blacklistFn)
	handler := mw(func(ctx context.Context, req interface{}) (interface{}, error) {
		return "ok", nil
	})

	tr := &mockTransport{
		operation: "/api/v1/auth/me",
		requestHeader: &mockHeader{values: map[string]string{
			"Authorization": "Bearer " + validToken,
		}},
	}
	ctx := transport.NewServerContext(context.Background(), tr)
	resp, err := handler(ctx, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "ok" {
		t.Errorf("resp = %v, want ok", resp)
	}
	if capturedToken != validToken {
		t.Errorf("blacklistFn received token = %q, want %q", capturedToken, validToken)
	}
}
