package biz

import (
	"context"
	"errors"
)

// Common business errors.
var (
	ErrInvalidInput = errors.New("invalid input")
)

// StatsRepo defines the repository interface for data center statistics.
type StatsRepo interface {
	GetDashboardSummary(ctx context.Context, tenantId int64) (*DashboardSummary, error)
	GetTodayStats(ctx context.Context, tenantId int64) (*TodayStats, error)
	GetOrderStats(ctx context.Context, tenantId int64, dateFrom, dateTo string) (*OrderStats, error)
	GetOrderTrend(ctx context.Context, tenantId int64, days int32) ([]*TrendPoint, []*TrendPoint, error)
	GetProductionStats(ctx context.Context, tenantId int64, month string) (*ProductionStats, error)
	GetDeptProduction(ctx context.Context, tenantId int64, month string, deptId int64) ([]*DeptProduction, error)
	GetEmployeePerformance(ctx context.Context, tenantId int64, month string, deptId int64, page, pageSize int32) ([]*EmployeePerformance, int32, error)
	GetDeptPerformance(ctx context.Context, tenantId int64, month string) ([]*DeptPerformance, error)
	GetHoursSummary(ctx context.Context, tenantId int64, month string) (*HoursSummary, error)
	GetMonthlyHours(ctx context.Context, tenantId int64, month string) ([]*MonthlyHours, error)
	ExportOrderReport(ctx context.Context, tenantId int64, dateFrom, dateTo string, status int32) (string, error)
}

// BOMRepo defines repository for Bill of Materials.
type BOMRepo interface {
	Create(ctx context.Context, b *BOM) error
	GetByProductID(ctx context.Context, tenantID, productID int64) ([]*BOM, error)
	List(ctx context.Context, tenantID int64, page, pageSize int32) ([]*BOM, int32, error)
}

// RoutingRepo defines repository for manufacturing routing.
type RoutingRepo interface {
	Create(ctx context.Context, r *Routing) error
	GetByProductID(ctx context.Context, tenantID, productID int64) ([]*Routing, error)
	List(ctx context.Context, tenantID int64, page, pageSize int32) ([]*Routing, int32, error)
}


// MaterialRepo defines the repository interface for materials.
type MaterialRepo interface {
	List(ctx context.Context, tenantID int64, keyword string, page, pageSize int32) ([]*Material, int32, error)
	Create(ctx context.Context, tenantID int64, m *Material) error
	Update(ctx context.Context, tenantID int64, m *Material) error
	Delete(ctx context.Context, tenantID, id int64) error
}

// DashboardSummary represents the aggregate data shown on the main dashboard.
type DashboardSummary struct {
	TotalOrders      int32
	PendingOrders    int32
	InProgressOrders int32
	TodayCompleted   int32
	TodayOutput      float64
	PoolCount        int32
	OverdueCount     int32
	MonthlyHours     float64
}

// TodayStats represents statistics for the current day.
type TodayStats struct {
	NewOrders       int32
	CompletedOrders int32
	TotalHours      float64
	QCPassCount     int32
	QCFailCount     int32
}

// OrderStats represents aggregated order statistics.
type OrderStats struct {
	Total     int32
	Completed int32
	Cancelled int32
	Rework    int32
	ByStatus  map[int32]int32
	ByType    map[int32]int32
}

// TrendPoint represents a single data point in a trend chart.
type TrendPoint struct {
	Date  string
	Count int32
}

// ProductionStats represents production-level aggregation.
type ProductionStats struct {
	TotalPlanned    float64
	TotalActual     float64
	CompletionRate  float64
	TotalOrders     int32
	CompletedOrders int32
}

// DeptProduction represents production data grouped by department.
type DeptProduction struct {
	DeptName       string
	OrderCount     int32
	TotalHours     float64
	CompletionRate float64
}

// EmployeePerformance represents an employee's performance metrics.
type EmployeePerformance struct {
	EmployeeId       int64
	EmployeeName     string
	DeptName         string
	CompletedOrders  int32
	TotalHours       float64
	AvgHoursPerOrder float64
	QCPassRate         int32
	ScrappedQty        int32
	ReworkCount        int32
	OntimeDeliveryRate int32
	PerformanceScore   float64
}

// DeptPerformance represents department-level performance.
type DeptPerformance struct {
	DeptName         string
	OrderCount       int32
	CompletionRate   float64
	AvgDurationHours float64
}

// HoursSummary represents aggregated hours data.
type HoursSummary struct {
	TotalHours        float64
	TotalWorkers      int32
	AvgHoursPerWorker float64
	OvertimeHours     float64
}

// MonthlyHours represents hours data grouped by department and month.
type MonthlyHours struct {
	DeptName    string
	TotalHours  float64
	WorkerCount int32
	AvgHours    float64
}
