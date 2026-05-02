package middleware

import (
	"context"

	"feifanMES/services/api-gateway/internal/biz"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

// ctxKeyClaims is the context key for storing parsed CustomClaims.
type ctxKeyClaims struct{}

// NewAuthContext stores CustomClaims into context.
func NewAuthContext(ctx context.Context, claims *biz.CustomClaims) context.Context {
	return context.WithValue(ctx, ctxKeyClaims{}, claims)
}

// ClaimsFromContext retrieves CustomClaims from context.
func ClaimsFromContext(ctx context.Context) *biz.CustomClaims {
	if v, ok := ctx.Value(ctxKeyClaims{}).(*biz.CustomClaims); ok {
		return v
	}
	return nil
}

// BlacklistChecker is a function that returns true if the token is blacklisted.
type BlacklistChecker func(ctx context.Context, token string) bool

// Auth returns a Kratos middleware that validates Bearer JWT tokens.
//
// whitelist contains operation paths that skip authentication.
// blacklistFn checks whether a token has been revoked (may be nil).
func Auth(uc *biz.AuthUseCase, blacklistFn BlacklistChecker, whitelist ...string) middleware.Middleware {
	skip := make(map[string]bool, len(whitelist))
	for _, p := range whitelist {
		skip[p] = true
	}

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// Skip auth for whitelisted paths.
			if tr, ok := transport.FromServerContext(ctx); ok {
				if skip[tr.Operation()] {
					return handler(ctx, req)
				}
			}

			// Extract Bearer token.
			var tokenStr string
			if tr, ok := transport.FromServerContext(ctx); ok {
				authHeader := tr.RequestHeader().Get("Authorization")
				if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
					tokenStr = authHeader[7:]
				}
			}

			if tokenStr == "" {
				return nil, biz.ErrTokenInvalid
			}

			// Validate JWT signature and expiry.
			claims, err := uc.ValidateToken(tokenStr)
			if err != nil {
				return nil, err
			}

			// Check blacklist if a checker is provided.
			if blacklistFn != nil {
				if blacklistFn(ctx, tokenStr) {
					return nil, biz.ErrTokenExpired
				}
			}

			// Inject claims into context.
			ctx = NewAuthContext(ctx, claims)
			return handler(ctx, req)
		}
	}
}
