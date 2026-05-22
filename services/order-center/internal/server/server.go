package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"feifanMES/services/order-center/internal/conf"
	"feifanMES/services/order-center/internal/service"
)

// HTTPServer wraps an http.Server.
type HTTPServer struct {
	srv *http.Server
}

func NewHTTPServer(
	c *conf.Server,
	orderSvc *service.WorkOrderService,
	inspectionSvc *service.InspectionService,
	hoursSvc *service.HoursService,
	scanSvc *service.ScanService,
) *HTTPServer {
	mux := http.NewServeMux()

	// Work orders — each handler parses its own path params
	mux.HandleFunc("POST /api/v1/order/orders", orderSvc.HandleCreate)
	mux.HandleFunc("GET /api/v1/order/orders", orderSvc.HandleList)
	mux.HandleFunc("GET /api/v1/order/orders/pool", orderSvc.HandlePool)
	mux.HandleFunc("GET /api/v1/order/orders/", orderSvc.HandleGet)
	mux.HandleFunc("PUT /api/v1/order/orders/", orderSvc.HandleUpdate)
	mux.HandleFunc("POST /api/v1/order/orders/", orderSvc.HandleTransition)
	mux.HandleFunc("DELETE /api/v1/order/orders/", orderSvc.HandleDelete)
	mux.HandleFunc("POST /api/v1/order/orders/{id}/grab", orderSvc.HandleGrab)
	mux.HandleFunc("GET /api/v1/order/orders/{id}/status-logs", orderSvc.HandleStatusLogs)
	mux.HandleFunc("POST /api/v1/order/orders/report", orderSvc.HandleSimpleReport)
	mux.HandleFunc("POST /api/v1/order/orders/report/batch", orderSvc.HandleBatchReport)
	mux.HandleFunc("POST /api/v1/order/orders/{id}/report", orderSvc.HandleReport)

	// H5/PC my-orders
	mux.HandleFunc("GET /api/v1/order/orders/my", orderSvc.HandleMyOrders)
	mux.HandleFunc("GET /api/v1/order/orders/my-orders", orderSvc.HandleMyOrders)

	// H5 start/rework
	mux.HandleFunc("POST /api/v1/order/orders/{id}/start", orderSvc.HandleStart)
	mux.HandleFunc("POST /api/v1/order/orders/{id}/rework", orderSvc.HandleRework)

	// Scan routes
	mux.HandleFunc("GET /api/v1/order/scan/{code}", scanSvc.HandleValidate)
	mux.HandleFunc("POST /api/v1/order/scan/{code}/start", scanSvc.HandleStartByScan)

	// Inspections
	mux.HandleFunc("POST /api/v1/order/inspections", inspectionSvc.HandleCreate)
	mux.HandleFunc("GET /api/v1/order/inspections", inspectionSvc.HandleList)
	// Wildcard paths so URLs match handlers that parse …/inspections/{id}/qc-pass (see inspection_service path trimming).
	mux.HandleFunc("POST /api/v1/order/inspections/{id}/qc-pass", inspectionSvc.HandleQCPass)
	mux.HandleFunc("POST /api/v1/order/inspections/{id}/qc-fail", inspectionSvc.HandleQCFail)
	mux.HandleFunc("POST /api/v1/order/inspections/{id}/admin-review", inspectionSvc.HandleAdminReview)
	mux.HandleFunc("POST /api/v1/order/inspections/{id}/inspect", inspectionSvc.HandleInspect)
	mux.HandleFunc("POST /api/v1/order/inspections/{id}/review", inspectionSvc.HandleReview)

	// Hours
	mux.HandleFunc("POST /api/v1/order/hours", hoursSvc.HandleRecord)
	mux.HandleFunc("GET /api/v1/order/hours", hoursSvc.HandleGetByOrder)
	mux.HandleFunc("GET /api/v1/order/hours/monthly", hoursSvc.HandleEmployeeMonthly)
	mux.HandleFunc("GET /api/v1/order/hours/summary", hoursSvc.HandleSummary)

	// Health
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		encodeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	var handler http.Handler = mux
	handler = corsMiddleware(handler)
	handler = recoveryMiddleware(handler)

	addr := ":8002"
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

func parseInt64(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

// Extracts the trailing ID from a path like /api/v1/order/orders/123 or /api/v1/order/orders/123/transition
func extractID(path string) int64 {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" && parts[i] != "qc-pass" && parts[i] != "qc-fail" && parts[i] != "admin-review" {
			return parseInt64(parts[i])
		}
	}
	return 0
}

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
