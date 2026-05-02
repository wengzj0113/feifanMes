package biz

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Mock repos
// ---------------------------------------------------------------------------

type mockStatsRepo struct {
	getDashboardSummaryFunc      func(ctx context.Context, tenantId int64) (*DashboardSummary, error)
	getTodayStatsFunc            func(ctx context.Context, tenantId int64) (*TodayStats, error)
	getOrderStatsFunc            func(ctx context.Context, tenantId int64, dateFrom, dateTo string) (*OrderStats, error)
	getOrderTrendFunc            func(ctx context.Context, tenantId int64, days int32) ([]*TrendPoint, []*TrendPoint, error)
	getProductionStatsFunc       func(ctx context.Context, tenantId int64, month string) (*ProductionStats, error)
	getDeptProductionFunc        func(ctx context.Context, tenantId int64, month string, deptId int64) ([]*DeptProduction, error)
	getEmployeePerformanceFunc   func(ctx context.Context, tenantId int64, month string, deptId int64, page, pageSize int32) ([]*EmployeePerformance, int32, error)
	getDeptPerformanceFunc       func(ctx context.Context, tenantId int64, month string) ([]*DeptPerformance, error)
	getHoursSummaryFunc          func(ctx context.Context, tenantId int64, month string) (*HoursSummary, error)
	getMonthlyHoursFunc          func(ctx context.Context, tenantId int64, month string) ([]*MonthlyHours, error)
	exportOrderReportFunc        func(ctx context.Context, tenantId int64, dateFrom, dateTo string, status int32) (string, error)
}

func (m *mockStatsRepo) GetDashboardSummary(ctx context.Context, tenantId int64) (*DashboardSummary, error) {
	return m.getDashboardSummaryFunc(ctx, tenantId)
}

func (m *mockStatsRepo) GetTodayStats(ctx context.Context, tenantId int64) (*TodayStats, error) {
	return m.getTodayStatsFunc(ctx, tenantId)
}

func (m *mockStatsRepo) GetOrderStats(ctx context.Context, tenantId int64, dateFrom, dateTo string) (*OrderStats, error) {
	return m.getOrderStatsFunc(ctx, tenantId, dateFrom, dateTo)
}

func (m *mockStatsRepo) GetOrderTrend(ctx context.Context, tenantId int64, days int32) ([]*TrendPoint, []*TrendPoint, error) {
	return m.getOrderTrendFunc(ctx, tenantId, days)
}

func (m *mockStatsRepo) GetProductionStats(ctx context.Context, tenantId int64, month string) (*ProductionStats, error) {
	return m.getProductionStatsFunc(ctx, tenantId, month)
}

func (m *mockStatsRepo) GetDeptProduction(ctx context.Context, tenantId int64, month string, deptId int64) ([]*DeptProduction, error) {
	return m.getDeptProductionFunc(ctx, tenantId, month, deptId)
}

func (m *mockStatsRepo) GetEmployeePerformance(ctx context.Context, tenantId int64, month string, deptId int64, page, pageSize int32) ([]*EmployeePerformance, int32, error) {
	return m.getEmployeePerformanceFunc(ctx, tenantId, month, deptId, page, pageSize)
}

func (m *mockStatsRepo) GetDeptPerformance(ctx context.Context, tenantId int64, month string) ([]*DeptPerformance, error) {
	return m.getDeptPerformanceFunc(ctx, tenantId, month)
}

func (m *mockStatsRepo) GetHoursSummary(ctx context.Context, tenantId int64, month string) (*HoursSummary, error) {
	return m.getHoursSummaryFunc(ctx, tenantId, month)
}

func (m *mockStatsRepo) GetMonthlyHours(ctx context.Context, tenantId int64, month string) ([]*MonthlyHours, error) {
	return m.getMonthlyHoursFunc(ctx, tenantId, month)
}

func (m *mockStatsRepo) ExportOrderReport(ctx context.Context, tenantId int64, dateFrom, dateTo string, status int32) (string, error) {
	return m.exportOrderReportFunc(ctx, tenantId, dateFrom, dateTo, status)
}

type mockMaterialRepo struct {
	listFunc   func(ctx context.Context, tenantID int64, keyword string, page, pageSize int32) ([]*Material, int32, error)
	createFunc func(ctx context.Context, tenantID int64, m *Material) error
	updateFunc func(ctx context.Context, tenantID int64, m *Material) error
	deleteFunc func(ctx context.Context, tenantID, id int64) error
}

func (m *mockMaterialRepo) List(ctx context.Context, tenantID int64, keyword string, page, pageSize int32) ([]*Material, int32, error) {
	return m.listFunc(ctx, tenantID, keyword, page, pageSize)
}

func (m *mockMaterialRepo) Create(ctx context.Context, tenantID int64, m2 *Material) error {
	return m.createFunc(ctx, tenantID, m2)
}

func (m *mockMaterialRepo) Update(ctx context.Context, tenantID int64, m2 *Material) error {
	return m.updateFunc(ctx, tenantID, m2)
}

func (m *mockMaterialRepo) Delete(ctx context.Context, tenantID, id int64) error {
	return m.deleteFunc(ctx, tenantID, id)
}

// ---------------------------------------------------------------------------
// Shared test data helpers
// ---------------------------------------------------------------------------

func successfulDashboardSummary() *DashboardSummary {
	return &DashboardSummary{
		TotalOrders:      150,
		PendingOrders:    30,
		InProgressOrders: 45,
		TodayCompleted:   12,
		TodayOutput:      240.5,
		PoolCount:        8,
		OverdueCount:     3,
		MonthlyHours:     1860.0,
	}
}

func successfulTodayStats() *TodayStats {
	return &TodayStats{
		NewOrders:       20,
		CompletedOrders: 15,
		TotalHours:      128.5,
		QCPassCount:     14,
		QCFailCount:     1,
	}
}

func successfulOrderStats() *OrderStats {
	return &OrderStats{
		Total:     100,
		Completed: 60,
		Cancelled: 5,
		Rework:    10,
		ByStatus:  map[int32]int32{1: 40, 2: 60},
		ByType:    map[int32]int32{10: 70, 20: 30},
	}
}

// ---------------------------------------------------------------------------
// DashboardService tests
// ---------------------------------------------------------------------------

func TestDashboardService_GetDashboardSummary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		mockReturn *DashboardSummary
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "success",
			tenantID:   1,
			mockReturn: successfulDashboardSummary(),
			mockErr:    nil,
			wantErr:    false,
		},
		{
			name:     "invalid tenantID zero",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
		{
			name:     "invalid tenantID negative",
			tenantID: -1,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getDashboardSummaryFunc: func(_ context.Context, tenantId int64) (*DashboardSummary, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewDashboardService(repo)
			got, err := svc.GetDashboardSummary(context.Background(), tt.tenantID)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got == nil {
				t.Fatal("expected non-nil result")
			}
			if got.TotalOrders != tt.mockReturn.TotalOrders {
				t.Errorf("TotalOrders = %d, want %d", got.TotalOrders, tt.mockReturn.TotalOrders)
			}
		})
	}
}

func TestDashboardService_GetTodayStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		mockReturn *TodayStats
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "success",
			tenantID:   1,
			mockReturn: successfulTodayStats(),
			mockErr:    nil,
			wantErr:    false,
		},
		{
			name:     "invalid tenantID zero",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getTodayStatsFunc: func(_ context.Context, tenantId int64) (*TodayStats, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewDashboardService(repo)
			got, err := svc.GetTodayStats(context.Background(), tt.tenantID)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.NewOrders != tt.mockReturn.NewOrders {
				t.Errorf("NewOrders = %d, want %d", got.NewOrders, tt.mockReturn.NewOrders)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// StatsService tests
// ---------------------------------------------------------------------------

func TestStatsService_GetOrderStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		dateFrom   string
		dateTo     string
		mockReturn *OrderStats
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "success",
			tenantID:   1,
			dateFrom:   "2026-01-01",
			dateTo:     "2026-01-31",
			mockReturn: successfulOrderStats(),
			mockErr:    nil,
			wantErr:    false,
		},
		{
			name:     "invalid tenantID zero",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getOrderStatsFunc: func(_ context.Context, tenantId int64, _, _ string) (*OrderStats, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got, err := svc.GetOrderStats(context.Background(), tt.tenantID, tt.dateFrom, tt.dateTo)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Total != tt.mockReturn.Total {
				t.Errorf("Total = %d, want %d", got.Total, tt.mockReturn.Total)
			}
		})
	}
}

func TestStatsService_GetOrderTrend(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		tenantID      int64
		days          int32
		expectedDays  int32
		mockReturn1   []*TrendPoint
		mockReturn2   []*TrendPoint
		mockErr       error
		wantErr       bool
		errMsg        string
	}{
		{
			name:         "success with explicit days",
			tenantID:     1,
			days:         30,
			expectedDays: 30,
			mockReturn1:  []*TrendPoint{{Date: "2026-01-01", Count: 10}},
			mockReturn2:  []*TrendPoint{{Date: "2026-01-01", Count: 5}},
			mockErr:      nil,
			wantErr:      false,
		},
		{
			name:         "default days when zero",
			tenantID:     1,
			days:         0,
			expectedDays: 30,
			mockReturn1:  []*TrendPoint{{Date: "2026-01-01", Count: 10}},
			mockReturn2:  []*TrendPoint{{Date: "2026-01-01", Count: 5}},
			mockErr:      nil,
			wantErr:      false,
		},
		{
			name:         "default days when negative",
			tenantID:     1,
			days:         -5,
			expectedDays: 30,
			mockReturn1:  []*TrendPoint{{Date: "2026-01-01", Count: 10}},
			mockReturn2:  []*TrendPoint{{Date: "2026-01-01", Count: 5}},
			mockErr:      nil,
			wantErr:      false,
		},
		{
			name:     "invalid tenantID",
			tenantID: -1,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedDays int32
			repo := &mockStatsRepo{
				getOrderTrendFunc: func(_ context.Context, _ int64, days int32) ([]*TrendPoint, []*TrendPoint, error) {
					capturedDays = days
					return tt.mockReturn1, tt.mockReturn2, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got1, got2, err := svc.GetOrderTrend(context.Background(), tt.tenantID, tt.days)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if capturedDays != tt.expectedDays {
				t.Errorf("repo received days = %d, want %d", capturedDays, tt.expectedDays)
			}
			if len(got1) != len(tt.mockReturn1) || len(got2) != len(tt.mockReturn2) {
				t.Errorf("unexpected trend lengths: got %d/%d", len(got1), len(got2))
			}
		})
	}
}

func TestStatsService_GetProductionStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		mockReturn *ProductionStats
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			mockReturn: &ProductionStats{
				TotalPlanned:    1000,
				TotalActual:     950,
				CompletionRate:  0.95,
				TotalOrders:     50,
				CompletedOrders: 45,
			},
			mockErr: nil,
			wantErr: false,
		},
		{
			name:     "invalid tenantID",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getProductionStatsFunc: func(_ context.Context, _ int64, _ string) (*ProductionStats, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got, err := svc.GetProductionStats(context.Background(), tt.tenantID, tt.month)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.CompletionRate != tt.mockReturn.CompletionRate {
				t.Errorf("CompletionRate = %f, want %f", got.CompletionRate, tt.mockReturn.CompletionRate)
			}
		})
	}
}

func TestStatsService_GetDeptProduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		deptID     int64
		mockReturn []*DeptProduction
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			deptID:   10,
			mockReturn: []*DeptProduction{
				{DeptName: "Assembly", OrderCount: 30, TotalHours: 240, CompletionRate: 0.9},
			},
			mockErr: nil,
			wantErr: false,
		},
		{
			name:     "invalid tenantID",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getDeptProductionFunc: func(_ context.Context, _ int64, _ string, _ int64) ([]*DeptProduction, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got, err := svc.GetDeptProduction(context.Background(), tt.tenantID, tt.month, tt.deptID)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.mockReturn) {
				t.Errorf("got %d departments, want %d", len(got), len(tt.mockReturn))
			}
		})
	}
}

func TestStatsService_GetEmployeePerformance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		deptID     int64
		page       int32
		pageSize   int32
		mockReturn []*EmployeePerformance
		mockTotal  int32
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			deptID:   0,
			page:     1,
			pageSize: 10,
			mockReturn: []*EmployeePerformance{
				{EmployeeId: 100, EmployeeName: "Alice", CompletedOrders: 10, AvgHoursPerOrder: 8, QCPassRate: 95},
			},
			mockTotal: 1,
			mockErr:   nil,
			wantErr:   false,
		},
		{
			name:     "invalid tenantID",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getEmployeePerformanceFunc: func(_ context.Context, _ int64, _ string, _ int64, _ int32, _ int32) ([]*EmployeePerformance, int32, error) {
					return tt.mockReturn, tt.mockTotal, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got, total, err := svc.GetEmployeePerformance(context.Background(), tt.tenantID, tt.month, tt.deptID, tt.page, tt.pageSize)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tt.mockTotal {
				t.Errorf("total = %d, want %d", total, tt.mockTotal)
			}
			if len(got) != len(tt.mockReturn) {
				t.Errorf("got %d employees, want %d", len(got), len(tt.mockReturn))
			}
		})
	}
}

func TestStatsService_GetDeptPerformance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		mockReturn []*DeptPerformance
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			mockReturn: []*DeptPerformance{
				{DeptName: "Assembly", OrderCount: 50, CompletionRate: 0.92, AvgDurationHours: 8.5},
			},
			mockErr: nil,
			wantErr: false,
		},
		{
			name:     "invalid tenantID",
			tenantID: -1,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getDeptPerformanceFunc: func(_ context.Context, _ int64, _ string) ([]*DeptPerformance, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got, err := svc.GetDeptPerformance(context.Background(), tt.tenantID, tt.month)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.mockReturn) {
				t.Errorf("got %d departments, want %d", len(got), len(tt.mockReturn))
			}
		})
	}
}

func TestStatsService_GetHoursSummary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		mockReturn *HoursSummary
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			mockReturn: &HoursSummary{
				TotalHours:        1600,
				TotalWorkers:      20,
				AvgHoursPerWorker: 80,
				OvertimeHours:     120,
			},
			mockErr: nil,
			wantErr: false,
		},
		{
			name:     "invalid tenantID",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getHoursSummaryFunc: func(_ context.Context, _ int64, _ string) (*HoursSummary, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got, err := svc.GetHoursSummary(context.Background(), tt.tenantID, tt.month)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.TotalHours != tt.mockReturn.TotalHours {
				t.Errorf("TotalHours = %f, want %f", got.TotalHours, tt.mockReturn.TotalHours)
			}
		})
	}
}

func TestStatsService_GetMonthlyHours(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		mockReturn []*MonthlyHours
		mockErr    error
		wantErr    bool
		errMsg     string
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			mockReturn: []*MonthlyHours{
				{DeptName: "Assembly", TotalHours: 800, WorkerCount: 10, AvgHours: 80},
			},
			mockErr: nil,
			wantErr: false,
		},
		{
			name:     "invalid tenantID",
			tenantID: 0,
			wantErr:  true,
			errMsg:   "invalid tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getMonthlyHoursFunc: func(_ context.Context, _ int64, _ string) ([]*MonthlyHours, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewStatsService(repo)
			got, err := svc.GetMonthlyHours(context.Background(), tt.tenantID, tt.month)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.mockReturn) {
				t.Errorf("got %d records, want %d", len(got), len(tt.mockReturn))
			}
		})
	}
}

// ---------------------------------------------------------------------------
// MaterialService tests
// ---------------------------------------------------------------------------

func TestMaterialService_List(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		page          int32
		pageSize      int32
		expectedPage  int32
		expectedSize  int32
		mockData      []*Material
		mockTotal     int32
	}{
		{
			name:         "success with explicit pagination",
			page:         2,
			pageSize:     10,
			expectedPage: 2,
			expectedSize: 10,
			mockData: []*Material{
				{ID: 1, Code: "M001", Name: "Steel Plate"},
			},
			mockTotal: 1,
		},
		{
			name:         "default page when zero",
			page:         0,
			pageSize:     20,
			expectedPage: 1,
			expectedSize: 20,
			mockData:     nil,
			mockTotal:    0,
		},
		{
			name:         "default page when negative",
			page:         -1,
			pageSize:     20,
			expectedPage: 1,
			expectedSize: 20,
			mockData:     nil,
			mockTotal:    0,
		},
		{
			name:         "default pageSize when zero",
			page:         1,
			pageSize:     0,
			expectedPage: 1,
			expectedSize: 20,
			mockData:     nil,
			mockTotal:    0,
		},
		{
			name:         "default pageSize when negative",
			page:         1,
			pageSize:     -5,
			expectedPage: 1,
			expectedSize: 20,
			mockData:     nil,
			mockTotal:    0,
		},
		{
			name:         "default pageSize when exceeds max",
			page:         1,
			pageSize:     200,
			expectedPage: 1,
			expectedSize: 20,
			mockData:     nil,
			mockTotal:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedPage, capturedSize int32
			repo := &mockMaterialRepo{
				listFunc: func(_ context.Context, _ int64, _ string, page, pageSize int32) ([]*Material, int32, error) {
					capturedPage = page
					capturedSize = pageSize
					return tt.mockData, tt.mockTotal, nil
				},
			}
			svc := NewMaterialService(repo)
			got, total, err := svc.List(context.Background(), 1, "", tt.page, tt.pageSize)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tt.mockTotal {
				t.Errorf("total = %d, want %d", total, tt.mockTotal)
			}
			if capturedPage != tt.expectedPage {
				t.Errorf("repo received page = %d, want %d", capturedPage, tt.expectedPage)
			}
			if capturedSize != tt.expectedSize {
				t.Errorf("repo received pageSize = %d, want %d", capturedSize, tt.expectedSize)
			}
			if len(got) != len(tt.mockData) {
				t.Errorf("got %d materials, want %d", len(got), len(tt.mockData))
			}
		})
	}
}

func TestMaterialService_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		material   *Material
		mockErr    error
		wantErr    bool
		errWrapped error
		errMsg     string
	}{
		{
			name: "success",
			material: &Material{
				Code: "M001",
				Name: "Steel Plate",
				Spec: "10mm",
				Unit: "pcs",
			},
			mockErr: nil,
			wantErr: false,
		},
		{
			name: "empty code",
			material: &Material{
				Name: "Steel Plate",
			},
			wantErr:    true,
			errWrapped: ErrInvalidInput,
			errMsg:     "material code is required",
		},
		{
			name: "empty name",
			material: &Material{
				Code: "M001",
			},
			wantErr:    true,
			errWrapped: ErrInvalidInput,
			errMsg:     "material name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var captured *Material
			repo := &mockMaterialRepo{
				createFunc: func(_ context.Context, _ int64, m *Material) error {
					captured = m
					return tt.mockErr
				},
			}
			svc := NewMaterialService(repo)
			err := svc.Create(context.Background(), 1, tt.material)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				if tt.errWrapped != nil && !errors.Is(err, tt.errWrapped) {
					t.Fatalf("expected error wrapping %v, got %v", tt.errWrapped, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Verify service modified the material
			if captured == nil {
				t.Fatal("repo was not called")
			}
			if captured.Status != 1 {
				t.Errorf("Status = %d, want 1", captured.Status)
			}
			if captured.CreatedAt == "" {
				t.Error("CreatedAt should not be empty")
			}
			if captured.UpdatedAt == "" {
				t.Error("UpdatedAt should not be empty")
			}
		})
	}
}

func TestMaterialService_Update(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		material   *Material
		mockErr    error
		wantErr    bool
		errWrapped error
		errMsg     string
	}{
		{
			name: "success",
			material: &Material{
				ID:   1,
				Code: "M001",
				Name: "Steel Plate Updated",
			},
			mockErr: nil,
			wantErr: false,
		},
		{
			name: "missing ID",
			material: &Material{
				Code: "M001",
				Name: "Steel Plate",
			},
			wantErr:    true,
			errWrapped: ErrInvalidInput,
			errMsg:     "material id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var captured *Material
			repo := &mockMaterialRepo{
				updateFunc: func(_ context.Context, _ int64, m *Material) error {
					captured = m
					return tt.mockErr
				},
			}
			svc := NewMaterialService(repo)
			err := svc.Update(context.Background(), 1, tt.material)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				if tt.errWrapped != nil && !errors.Is(err, tt.errWrapped) {
					t.Fatalf("expected error wrapping %v, got %v", tt.errWrapped, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if captured == nil {
				t.Fatal("repo was not called")
			}
			if captured.UpdatedAt == "" {
				t.Error("UpdatedAt should not be empty")
			}
		})
	}
}

func TestMaterialService_Delete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tenantID int64
		id       int64
		mockErr  error
		wantErr  bool
	}{
		{
			name:     "success",
			tenantID: 1,
			id:       42,
			mockErr:  nil,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedTenantID, capturedID int64
			repo := &mockMaterialRepo{
				deleteFunc: func(_ context.Context, tenantID, id int64) error {
					capturedTenantID = tenantID
					capturedID = id
					return tt.mockErr
				},
			}
			svc := NewMaterialService(repo)
			err := svc.Delete(context.Background(), tt.tenantID, tt.id)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if capturedTenantID != tt.tenantID {
				t.Errorf("tenantID = %d, want %d", capturedTenantID, tt.tenantID)
			}
			if capturedID != tt.id {
				t.Errorf("id = %d, want %d", capturedID, tt.id)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ReportService tests
// ---------------------------------------------------------------------------

func TestReportService_ExportOrderReport(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tenantID int64
		dateFrom string
		dateTo   string
		status   int32
		mockCSV  string
		mockErr  error
		wantErr  bool
	}{
		{
			name:     "success",
			tenantID: 1,
			dateFrom: "2026-01-01",
			dateTo:   "2026-01-31",
			status:   0,
			mockCSV:  "order_id,status\n1001,completed\n1002,pending\n",
			mockErr:  nil,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				exportOrderReportFunc: func(_ context.Context, _ int64, _, _ string, _ int32) (string, error) {
					return tt.mockCSV, tt.mockErr
				},
			}
			svc := NewReportService(repo)
			got, err := svc.ExportOrderReport(context.Background(), tt.tenantID, tt.dateFrom, tt.dateTo, tt.status)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.mockCSV {
				t.Errorf("got CSV %q, want %q", got, tt.mockCSV)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// PerformanceService tests
// ---------------------------------------------------------------------------

func TestPerformanceService_GetEmployeePerformance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		deptID     int64
		page       int32
		pageSize   int32
		mockData   []*EmployeePerformance
		mockTotal  int32
		wantScores []float64
	}{
		{
			name:     "calculates performance scores",
			tenantID: 1,
			month:    "2026-01",
			deptID:   0,
			page:     1,
			pageSize: 20,
			mockData: []*EmployeePerformance{
				{EmployeeId: 1, EmployeeName: "Alice", CompletedOrders: 10, AvgHoursPerOrder: 8, QCPassRate: 95},
				{EmployeeId: 2, EmployeeName: "Bob", CompletedOrders: 2, AvgHoursPerOrder: 36, QCPassRate: 50},
			},
			mockTotal:  2,
			wantScores: []float64{57.33, 41.67},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getEmployeePerformanceFunc: func(_ context.Context, _ int64, _ string, _ int64, _ int32, _ int32) ([]*EmployeePerformance, int32, error) {
					// Return copies so the service can mutate them
					emps := make([]*EmployeePerformance, len(tt.mockData))
					for i := range tt.mockData {
						cp := *tt.mockData[i]
						emps[i] = &cp
					}
					return emps, tt.mockTotal, nil
				},
			}
			svc := NewPerformanceService(repo)
			got, total, err := svc.GetEmployeePerformance(context.Background(), tt.tenantID, tt.month, tt.deptID, tt.page, tt.pageSize)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tt.mockTotal {
				t.Errorf("total = %d, want %d", total, tt.mockTotal)
			}
			if len(got) != len(tt.wantScores) {
				t.Fatalf("got %d employees, want %d", len(got), len(tt.wantScores))
			}
			for i, want := range tt.wantScores {
				if got[i].PerformanceScore != want {
					t.Errorf("employee %d PerformanceScore = %f, want %f", i, got[i].PerformanceScore, want)
				}
			}
		})
	}
}

func TestPerformanceService_GetDeptPerformance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		mockReturn []*DeptPerformance
		mockErr    error
		wantErr    bool
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			mockReturn: []*DeptPerformance{
				{DeptName: "Assembly", OrderCount: 50, CompletionRate: 0.92, AvgDurationHours: 8.5},
			},
			mockErr: nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getDeptPerformanceFunc: func(_ context.Context, _ int64, _ string) ([]*DeptPerformance, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewPerformanceService(repo)
			got, err := svc.GetDeptPerformance(context.Background(), tt.tenantID, tt.month)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.mockReturn) {
				t.Errorf("got %d departments, want %d", len(got), len(tt.mockReturn))
			}
		})
	}
}

func TestCalculatePerformanceScore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		emp      *EmployeePerformance
		want     float64
	}{
		{
			name: "high performer - many orders, good efficiency, high pass rate",
			emp:  &EmployeePerformance{CompletedOrders: 10, AvgHoursPerOrder: 8, QCPassRate: 95},
			want: 57.33,
		},
		{
			name: "low performer - few orders, poor efficiency, low pass rate",
			emp:  &EmployeePerformance{CompletedOrders: 2, AvgHoursPerOrder: 36, QCPassRate: 50},
			want: 41.67,
		},
		{
			name: "edge case - zero completed orders",
			emp:  &EmployeePerformance{CompletedOrders: 0, AvgHoursPerOrder: 0, QCPassRate: 0},
			want: 55,
		},
		{
			name: "edge case - zero avg hours but some orders",
			emp:  &EmployeePerformance{CompletedOrders: 5, AvgHoursPerOrder: 0, QCPassRate: 80},
			want: 75.17,
		},
		{
			name: "edge case - zero QC pass rate",
			emp:  &EmployeePerformance{CompletedOrders: 3, AvgHoursPerOrder: 12, QCPassRate: 0},
			want: 32.5,
		},
		{
			name: "maximum order score capped at 40",
			emp:  &EmployeePerformance{CompletedOrders: 100, AvgHoursPerOrder: 4, QCPassRate: 100},
			want: 87.5,
		},
		{
			name: "with scrap and rework - PRD KPI test",
			emp: &EmployeePerformance{
				CompletedOrders: 20,
				AvgHoursPerOrder: 6,
				QCPassRate:       90,
				ScrappedQty:      2,
				ReworkCount:      3,
				OntimeDeliveryRate: 85,
			},
			want: 78.25, // Approximate weighted score with new KPIs
		},
	}


	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculatePerformanceScore(tt.emp)
			if got != tt.want {
				t.Errorf("calculatePerformanceScore(%+v) = %f, want %f", tt.emp, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ProductionService tests
// ---------------------------------------------------------------------------

func TestProductionService_GetProductionStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		mockReturn *ProductionStats
		mockErr    error
		wantErr    bool
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			mockReturn: &ProductionStats{
				TotalPlanned:    2000,
				TotalActual:     1850,
				CompletionRate:  0.925,
				TotalOrders:     80,
				CompletedOrders: 72,
			},
			mockErr: nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getProductionStatsFunc: func(_ context.Context, _ int64, _ string) (*ProductionStats, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewProductionService(repo)
			got, err := svc.GetProductionStats(context.Background(), tt.tenantID, tt.month)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.CompletionRate != tt.mockReturn.CompletionRate {
				t.Errorf("CompletionRate = %f, want %f", got.CompletionRate, tt.mockReturn.CompletionRate)
			}
		})
	}
}

func TestProductionService_GetDeptProduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		month      string
		deptID     int64
		mockReturn []*DeptProduction
		mockErr    error
		wantErr    bool
	}{
		{
			name:     "success",
			tenantID: 1,
			month:    "2026-01",
			deptID:   10,
			mockReturn: []*DeptProduction{
				{DeptName: "Welding", OrderCount: 25, TotalHours: 200, CompletionRate: 0.88},
				{DeptName: "Painting", OrderCount: 15, TotalHours: 120, CompletionRate: 0.95},
			},
			mockErr: nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getDeptProductionFunc: func(_ context.Context, _ int64, _ string, _ int64) ([]*DeptProduction, error) {
					return tt.mockReturn, tt.mockErr
				},
			}
			svc := NewProductionService(repo)
			got, err := svc.GetDeptProduction(context.Background(), tt.tenantID, tt.month, tt.deptID)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.mockReturn) {
				t.Errorf("got %d departments, want %d", len(got), len(tt.mockReturn))
			}
			for i := range got {
				if got[i].DeptName != tt.mockReturn[i].DeptName {
					t.Errorf("dept[%d].DeptName = %q, want %q", i, got[i].DeptName, tt.mockReturn[i].DeptName)
				}
			}
		})
	}
}

func TestProductionService_GetOrderTrend(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		tenantID   int64
		days       int32
		mockReturn []*TrendPoint
		mockReturn2 []*TrendPoint
		mockErr    error
		wantErr    bool
	}{
		{
			name:     "success",
			tenantID: 1,
			days:     30,
			mockReturn: []*TrendPoint{
				{Date: "2026-01-01", Count: 15},
				{Date: "2026-01-02", Count: 22},
			},
			mockReturn2: []*TrendPoint{
				{Date: "2026-01-01", Count: 10},
			},
			mockErr: nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockStatsRepo{
				getOrderTrendFunc: func(_ context.Context, _ int64, _ int32) ([]*TrendPoint, []*TrendPoint, error) {
					return tt.mockReturn, tt.mockReturn2, tt.mockErr
				},
			}
			svc := NewProductionService(repo)
			got1, got2, err := svc.GetOrderTrend(context.Background(), tt.tenantID, tt.days)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got1) != len(tt.mockReturn) {
				t.Errorf("got %d trend points, want %d", len(got1), len(tt.mockReturn))
			}
			if len(got2) != len(tt.mockReturn2) {
				t.Errorf("got %d secondary trend points, want %d", len(got2), len(tt.mockReturn2))
			}
		})
	}
}
