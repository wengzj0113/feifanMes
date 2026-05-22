package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"feifanMES/services/api-gateway/internal/biz"
	"feifanMES/services/api-gateway/internal/conf"
	"feifanMES/services/api-gateway/internal/service"
	"feifanMES/services/api-gateway/pkg/middleware"
)

// HTTPServer wraps an http.Server with Kratos-compatible Start/Stop.
type HTTPServer struct {
	srv *http.Server
}

// NewHTTPServer creates, configures, and returns an HTTPServer.
func NewHTTPServer(
	cfg *conf.Server,
	authService *service.AuthService,
	authUC *biz.AuthUseCase,
	authRepo biz.AuthRepo,
	rl *middleware.RateLimiter,
) *HTTPServer {
	mux := http.NewServeMux()

	authMW := authMiddleware(authUC, authRepo, service.WhitelistedPaths()...)

	registerAuthRoutes(mux, authService, rl, authMW)
	registerProxyRoutes(mux, authMW)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		encodeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	var handler http.Handler = mux
	handler = corsMiddleware(handler)
	handler = recoveryMiddleware(handler)

	addr := ":8000"
	if cfg.HTTP != nil && cfg.HTTP.Addr != "" {
		addr = cfg.HTTP.Addr
	}

	return &HTTPServer{
		srv: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

func (s *HTTPServer) Start(ctx context.Context) error { return s.srv.ListenAndServe() }
func (s *HTTPServer) Stop(ctx context.Context) error  { return s.srv.Shutdown(ctx) }

func registerAuthRoutes(
	mux *http.ServeMux,
	svc *service.AuthService,
	rl *middleware.RateLimiter,
	authMW func(http.Handler) http.Handler,
) {
	loginHandler := rl.HTTPRateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleJSONRequest(w, r, func(ctx context.Context, req *service.LoginRequest) (interface{}, error) {
			return svc.Login(ctx, req)
		})
	}))
	mux.Handle("POST /api/v1/auth/login", loginHandler)

	refreshHandler := rl.HTTPRateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleJSONRequest(w, r, func(ctx context.Context, req *service.RefreshRequest) (interface{}, error) {
			return svc.Refresh(ctx, req)
		})
	}))
	mux.Handle("POST /api/v1/auth/refresh", refreshHandler)

	logoutHandler := authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleJSONRequest(w, r, func(ctx context.Context, req *service.LogoutRequest) (interface{}, error) {
			return svc.Logout(ctx, req)
		})
	}))
	mux.Handle("POST /api/v1/auth/logout", logoutHandler)

	meHandler := authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp, err := svc.Me(r.Context())
		if err != nil {
			encodeError(w, err)
			return
		}
		encodeJSON(w, http.StatusOK, resp)
	}))
	mux.Handle("GET /api/v1/auth/me", meHandler)
}

type proxyRoute struct {
	Pattern      string
	Target       string
	PathRewrite  string
	InjectTenant bool
}

func registerProxyRoutes(mux *http.ServeMux, authMW func(http.Handler) http.Handler) {
	routes := []proxyRoute{
		// user-center (8001)
		{Pattern: "/api/v1/users", Target: "localhost:8001", InjectTenant: true},
		{Pattern: "/api/v1/roles", Target: "localhost:8001", InjectTenant: true},
		{Pattern: "/api/v1/departments", Target: "localhost:8001", PathRewrite: "/api/v1/depts", InjectTenant: true},
		{Pattern: "/api/v1/tenants", Target: "localhost:8001"},
		{Pattern: "/api/v1/dicts", Target: "localhost:8001", InjectTenant: true},
		// order-center (8002)
		{Pattern: "/api/v1/work-orders", Target: "localhost:8002", PathRewrite: "/api/v1/order/orders", InjectTenant: true},
		{Pattern: "/api/v1/inspections", Target: "localhost:8002", PathRewrite: "/api/v1/order/inspections", InjectTenant: true},
		{Pattern: "/api/v1/work-hours", Target: "localhost:8002", PathRewrite: "/api/v1/order/hours", InjectTenant: true},
		// notification-center (8003)
		// notification templates - must come before the catch-all /api/v1/notifications route
		{Pattern: "/api/v1/notifications/templates", Target: "localhost:8003", PathRewrite: "/api/v1/notification/templates", InjectTenant: true},
		{Pattern: "/api/v1/notifications/list", Target: "localhost:8003", PathRewrite: "/api/v1/notification/messages/list", InjectTenant: true},
		{Pattern: "/api/v1/notifications/unread-count", Target: "localhost:8003", PathRewrite: "/api/v1/notification/messages/unread-count", InjectTenant: true},
		{Pattern: "/api/v1/notifications/read-all", Target: "localhost:8003", PathRewrite: "/api/v1/notification/messages/read-all", InjectTenant: true},
		{Pattern: "/api/v1/notifications", Target: "localhost:8003", PathRewrite: "/api/v1/notification/messages", InjectTenant: true},
		// dashboard recent-orders — proxy to order-center (must come before /api/v1/dashboard)
		{Pattern: "/api/v1/dashboard/recent-orders", Target: "localhost:8002", PathRewrite: "/api/v1/order/orders/my-orders", InjectTenant: true},
		// data-center (8004)
		{Pattern: "/api/v1/dashboard", Target: "localhost:8004", PathRewrite: "/api/v1/data/dashboard", InjectTenant: true},
		// settings — routes to user-center (8001)
		{Pattern: "/api/v1/settings/tenant", Target: "localhost:8001", PathRewrite: "/api/v1/settings/tenant/"},
		{Pattern: "/api/v1/settings/profile", Target: "localhost:8001", PathRewrite: "/api/v1/settings/profile/"},
		{Pattern: "/api/v1/settings/change-password", Target: "localhost:8001", PathRewrite: "/api/v1/settings/change-password/"},
		// PC materials (8004)
		{Pattern: "/api/v1/materials", Target: "localhost:8004", PathRewrite: "/api/v1/data/materials", InjectTenant: true},
		// H5 orders (8002)
		{Pattern: "/api/v1/orders", Target: "localhost:8002", PathRewrite: "/api/v1/order/orders", InjectTenant: true},
		// H5 hours (8002)
		{Pattern: "/api/v1/hours", Target: "localhost:8002", PathRewrite: "/api/v1/order/hours", InjectTenant: true},
		// PC report my-orders (8002)
		{Pattern: "/api/v1/report/my-orders", Target: "localhost:8002", PathRewrite: "/api/v1/order/orders/my-orders", InjectTenant: true},
		// PC batch report — must come before /api/v1/report to avoid prefix match interception
		{Pattern: "/api/v1/report/batch", Target: "localhost:8002", PathRewrite: "/api/v1/order/orders/report/batch", InjectTenant: true},
		// PC report (8002)
		{Pattern: "/api/v1/report", Target: "localhost:8002", PathRewrite: "/api/v1/order/orders/report", InjectTenant: true},
		// H5 scan (8002)
		{Pattern: "/api/v1/scan", Target: "localhost:8002", PathRewrite: "/api/v1/order/scan", InjectTenant: true},
	}

	for _, r := range routes {
		proxy := newReverseProxy(r.Target, r.Pattern, r.PathRewrite, r.InjectTenant)
		authProxy := authMW(proxy)
		mux.Handle(r.Pattern+"/", authProxy)
		mux.Handle(r.Pattern, authProxy)
	}
}

func newReverseProxy(target, pattern, pathRewrite string, injectTenant bool) *httputil.ReverseProxy {
	targetURL, err := url.Parse("http://" + target)
	if err != nil {
		panic("invalid proxy target: " + target)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	origDirector := proxy.Director

	proxy.Director = func(req *http.Request) {
		origDirector(req)

		if pathRewrite != "" {
			req.URL.Path = strings.Replace(req.URL.Path, pattern, pathRewrite, 1)
		}

		if injectTenant {
			if claims := middleware.ClaimsFromContext(req.Context()); claims != nil && claims.TenantID > 0 {
				q := req.URL.Query()
				q.Set("tenant_id", strconv.FormatInt(claims.TenantID, 10))
				req.URL.RawQuery = q.Encode()
			}
		}

		// Convert common camelCase query params to snake_case for backend compatibility
		q := req.URL.Query()
		paramMap := map[string]string{
			"pageSize":   "page_size",
			"pageNumber": "page_number",
			"orderBy":    "order_by",
			"sortOrder":  "sort_order",
			"createdAt":  "created_at",
			"updatedAt":  "updated_at",
		}
		for camel, snake := range paramMap {
			if v := q.Get(camel); v != "" {
				q.Del(camel)
				if q.Get(snake) == "" {
					q.Set(snake, v)
				}
			}
		}
		req.URL.RawQuery = q.Encode()
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		encodeJSON(w, http.StatusBadGateway, map[string]interface{}{
			"code":    502,
			"reason":  "BAD_GATEWAY",
			"message": "服务暂不可用",
		})
	}

	return proxy
}

func handleJSONRequest[Req any, Resp any](w http.ResponseWriter, r *http.Request, fn func(context.Context, *Req) (Resp, error)) {
	ctx := r.Context()

	var req Req
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			encodeError(w, biz.NewError(400, "BAD_REQUEST", "请求体格式错误"))
			return
		}
	}

	resp, err := fn(ctx, &req)
	if err != nil {
		encodeError(w, err)
		return
	}
	encodeJSON(w, http.StatusOK, resp)
}

func encodeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func encodeError(w http.ResponseWriter, err error) {
	var be *biz.BizError
	if biz.IsBizError(err) {
		be = err.(*biz.BizError)
	} else {
		be = biz.NewError(http.StatusInternalServerError, "INTERNAL", "服务器内部错误")
	}

	body := map[string]interface{}{
		"code":    be.Code,
		"reason":  be.Reason,
		"message": be.Message,
	}
	encodeJSON(w, be.Code, body)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Requested-With")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				encodeJSON(w, http.StatusInternalServerError, map[string]interface{}{
					"code":    500,
					"reason":  "PANIC",
					"message": "服务器内部错误",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func authMiddleware(uc *biz.AuthUseCase, authRepo biz.AuthRepo, whitelist ...string) func(http.Handler) http.Handler {
	skip := make(map[string]bool, len(whitelist))
	for _, p := range whitelist {
		skip[p] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := strings.TrimSuffix(r.URL.Path, "/")
			if skip[path] {
				next.ServeHTTP(w, r)
				return
			}

			authHeader := r.Header.Get("Authorization")
			tokenStr := extractToken(authHeader)
			if tokenStr == "" {
				encodeError(w, biz.ErrTokenInvalid)
				return
			}

			claims, err := uc.ValidateToken(tokenStr)
			if err != nil {
				encodeError(w, err)
				return
			}

			if authRepo.IsBlacklisted(r.Context(), tokenStr) {
				encodeError(w, biz.ErrTokenExpired)
				return
			}

			ctx := middleware.NewAuthContext(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractToken(authHeader string) string {
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	return ""
}
