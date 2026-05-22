package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"feifanMES/services/process-engine/internal/conf"
	"feifanMES/services/process-engine/internal/service"
)

// HTTPServer wraps an http.Server.
type HTTPServer struct {
	srv *http.Server
}

// NewHTTPServer creates the HTTP server with all routes registered.
func NewHTTPServer(c *conf.Server, processSvc *service.ProcessService) *HTTPServer {
	mux := http.NewServeMux()

	// Process engine endpoints
	mux.HandleFunc("POST /api/v1/process/checkin", processSvc.HandleCheckin)
	mux.HandleFunc("POST /api/v1/process/start", processSvc.HandleStart)
	mux.HandleFunc("POST /api/v1/process/complete", processSvc.HandleComplete)
	mux.HandleFunc("POST /api/v1/process/ng", processSvc.HandleNG)
	mux.HandleFunc("GET /api/v1/process/status", processSvc.HandleGetStatus)

	// Health
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		encodeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	var handler http.Handler = mux
	handler = corsMiddleware(handler)
	handler = recoveryMiddleware(handler)

	addr := ":8005"
	if c.HTTP != nil && c.HTTP.Addr != "" {
		addr = c.HTTP.Addr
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

func encodeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func encodeError(w http.ResponseWriter, status int, message string) {
	encodeJSON(w, status, map[string]string{"error": message})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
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
