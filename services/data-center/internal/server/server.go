package server

import (
	"net/http"

	"feifanMES/services/data-center/internal/conf"
	"feifanMES/services/data-center/internal/service"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewHTTPServer creates an HTTP server for the data center.
func NewHTTPServer(c *conf.Server, dashboardSvc *service.DashboardService, statsSvc *service.StatsService, reportSvc *service.ReportService, materialSvc *service.MaterialService) *khttp.Server {
	var opts = []khttp.ServerOption{
		khttp.Middleware(
			recovery.Recovery(),
		),
		khttp.Address(c.HTTP.Addr),
	}

	srv := khttp.NewServer(opts...)

	mux := http.NewServeMux()

	// Dashboard routes
	mux.HandleFunc("/api/v1/data/dashboard/summary", dashboardSvc.HandleGetDashboardSummary)
	mux.HandleFunc("/api/v1/data/dashboard/today", dashboardSvc.HandleGetTodayStats)

	// Stats routes
	mux.HandleFunc("/api/v1/data/stats/orders", statsSvc.HandleGetOrderStats)
	mux.HandleFunc("/api/v1/data/stats/order-trend", statsSvc.HandleGetOrderTrend)
	mux.HandleFunc("/api/v1/data/stats/production", statsSvc.HandleGetProductionStats)
	mux.HandleFunc("/api/v1/data/stats/dept-production", statsSvc.HandleGetDeptProduction)
	mux.HandleFunc("/api/v1/data/stats/employee-performance", statsSvc.HandleGetEmployeePerformance)
	mux.HandleFunc("/api/v1/data/stats/dept-performance", statsSvc.HandleGetDeptPerformance)
	mux.HandleFunc("/api/v1/data/stats/hours-summary", statsSvc.HandleGetHoursSummary)
	mux.HandleFunc("/api/v1/data/stats/monthly-hours", statsSvc.HandleGetMonthlyHours)

	// Report routes
	mux.HandleFunc("/api/v1/data/reports/export-orders", reportSvc.HandleExportOrderReport)

	// Material routes — single dispatcher handles both methods per path
	mux.HandleFunc("/api/v1/data/materials", materialSvc.HandleMaterials)
	mux.HandleFunc("/api/v1/data/materials/", materialSvc.HandleMaterialByID)

	srv.HandlePrefix("/", mux)

	return srv
}

// NewGRPCServer creates a gRPC server (placeholder).
func NewGRPCServer(c *conf.Server) *kgrpc.Server {
	var opts = []kgrpc.ServerOption{
		kgrpc.Address(c.GRPC.Addr),
	}
	srv := kgrpc.NewServer(opts...)
	return srv
}
