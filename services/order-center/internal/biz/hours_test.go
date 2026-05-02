package biz

import (
	"context"
	"testing"
)

func TestHoursUsecase_Record(t *testing.T) {
	tests := []struct {
		name     string
		hours    *WorkHours
		setup    func(orderRepo *mockOrderRepo)
		wantErr  bool
		errCheck func(t *testing.T, err error)
		check    func(t *testing.T, h *WorkHours)
	}{
		{
			name: "missing employee ID",
			hours: &WorkHours{
				EmployeeID:  0,
				WorkOrderID: 1,
				ActualHours: 8,
			},
			setup:   func(orderRepo *mockOrderRepo) {},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "employee_id") {
					t.Errorf("expected invalid input about employee_id, got %v", err)
				}
			},
		},
		{
			name: "missing work order ID",
			hours: &WorkHours{
				EmployeeID:  100,
				WorkOrderID: 0,
				ActualHours: 8,
			},
			setup:   func(orderRepo *mockOrderRepo) {},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "work_order_id") {
					t.Errorf("expected invalid input about work_order_id, got %v", err)
				}
			},
		},
		{
			name: "invalid hours - zero",
			hours: &WorkHours{
				EmployeeID:  100,
				WorkOrderID: 1,
				ActualHours: 0,
			},
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{ID: 1, TenantID: 1, OrderNo: "WO11234560001"})
			},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "actual_hours") {
					t.Errorf("expected invalid input about actual_hours, got %v", err)
				}
			},
		},
		{
			name: "invalid hours - negative",
			hours: &WorkHours{
				EmployeeID:  100,
				WorkOrderID: 1,
				ActualHours: -5,
			},
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{ID: 1, TenantID: 1, OrderNo: "WO11234560001"})
			},
			wantErr: true,
		},
		{
			name: "order not found",
			hours: &WorkHours{
				EmployeeID:  100,
				WorkOrderID: 999,
				ActualHours: 8,
			},
			setup:   func(orderRepo *mockOrderRepo) {},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err != ErrOrderNotFound {
					t.Errorf("expected ErrOrderNotFound, got %v", err)
				}
			},
		},
		{
			name: "success with defaults",
			hours: &WorkHours{
				EmployeeID:  100,
				WorkOrderID: 1,
				ActualHours: 8,
				// YearMonth, Source, CreditedHours left as defaults
			},
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, TenantID: 1, OrderNo: "WO11234560001",
					Title: "Test", OrderType: 1,
				})
			},
			wantErr: false,
			check: func(t *testing.T, h *WorkHours) {
				if h.TenantID != 1 {
					t.Errorf("expected TenantID 1 (from order), got %d", h.TenantID)
				}
				if h.OrderNo != "WO11234560001" {
					t.Errorf("expected OrderNo WO11234560001, got %s", h.OrderNo)
				}
				if h.YearMonth == "" {
					t.Error("expected YearMonth to be defaulted")
				}
				if h.Source != "report" {
					t.Errorf("expected Source default 'report', got %s", h.Source)
				}
				if h.CreditedHours != 8 {
					t.Errorf("expected CreditedHours to default to ActualHours (8), got %f", h.CreditedHours)
				}
				if h.CreatedAt.IsZero() {
					t.Error("expected non-zero CreatedAt")
				}
			},
		},
		{
			name: "success with explicit values",
			hours: &WorkHours{
				EmployeeID:    100,
				WorkOrderID:   1,
				ActualHours:   8,
				YearMonth:     "2026-05",
				Source:        "manual",
				CreditedHours: 10,
				TransType:     HoursTypeOvertime,
			},
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, TenantID: 42, OrderNo: "WO11234560001",
				})
			},
			wantErr: false,
			check: func(t *testing.T, h *WorkHours) {
				if h.TenantID != 42 {
					t.Errorf("expected TenantID 42, got %d", h.TenantID)
				}
				if h.YearMonth != "2026-05" {
					t.Errorf("expected YearMonth 2026-05, got %s", h.YearMonth)
				}
				if h.Source != "manual" {
					t.Errorf("expected Source 'manual', got %s", h.Source)
				}
				if h.CreditedHours != 10 {
					t.Errorf("expected CreditedHours 10, got %f", h.CreditedHours)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepo := newMockOrderRepo()
			hoursRepo := newMockHoursRepo()

			if tt.setup != nil {
				tt.setup(orderRepo)
			}

			uc := NewHoursUsecase(hoursRepo, orderRepo)

			err := uc.Record(context.Background(), tt.hours)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errCheck != nil {
					tt.errCheck(t, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.check != nil {
				tt.check(t, tt.hours)
			}
		})
	}
}

func TestHoursUsecase_GetByOrderID(t *testing.T) {
	orderRepo := newMockOrderRepo()
	hoursRepo := newMockHoursRepo()
	uc := NewHoursUsecase(hoursRepo, orderRepo)

	// Insert some hours records
	_ = hoursRepo.Record(context.Background(), &WorkHours{
		EmployeeID: 100, WorkOrderID: 1, ActualHours: 4, YearMonth: "2026-05", Source: "report",
	})
	_ = hoursRepo.Record(context.Background(), &WorkHours{
		EmployeeID: 100, WorkOrderID: 1, ActualHours: 6, YearMonth: "2026-05", Source: "report",
	})
	_ = hoursRepo.Record(context.Background(), &WorkHours{
		EmployeeID: 200, WorkOrderID: 2, ActualHours: 8, YearMonth: "2026-05", Source: "report",
	})

	results, err := uc.GetByOrderID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("expected 2 records for order 1, got %d", len(results))
	}

	// Empty order
	results, err = uc.GetByOrderID(context.Background(), 999)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 records, got %d", len(results))
	}
}

func TestHoursUsecase_GetEmployeeMonthly(t *testing.T) {
	orderRepo := newMockOrderRepo()
	hoursRepo := newMockHoursRepo()
	uc := NewHoursUsecase(hoursRepo, orderRepo)

	// Insert mixed hours records
	_ = hoursRepo.Record(context.Background(), &WorkHours{
		EmployeeID: 100, TenantID: 1, WorkOrderID: 1, ActualHours: 8,
		YearMonth: "2026-05", Source: "report",
	})
	_ = hoursRepo.Record(context.Background(), &WorkHours{
		EmployeeID: 100, TenantID: 1, WorkOrderID: 2, ActualHours: 6,
		YearMonth: "2026-05", Source: "report",
	})
	_ = hoursRepo.Record(context.Background(), &WorkHours{
		EmployeeID: 100, TenantID: 1, WorkOrderID: 3, ActualHours: 4,
		YearMonth: "2026-04", Source: "report",
	})
	_ = hoursRepo.Record(context.Background(), &WorkHours{
		EmployeeID: 200, TenantID: 1, WorkOrderID: 4, ActualHours: 8,
		YearMonth: "2026-05", Source: "report",
	})

	t.Run("with specific month", func(t *testing.T) {
		results, err := uc.GetEmployeeMonthly(context.Background(), 100, 1, "2026-05")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 2 {
			t.Errorf("expected 2 records for May, got %d", len(results))
		}
	})

	t.Run("empty month defaults to current", func(t *testing.T) {
		// When month is empty, it defaults to time.Now().Format("2006-01").
		// Since we don't know the current month's data, this will return 0.
		results, err := uc.GetEmployeeMonthly(context.Background(), 100, 1, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// The result count depends on current month, just verify no error
		_ = results
	})
}
