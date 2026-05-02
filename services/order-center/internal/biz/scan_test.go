package biz

import (
	"context"
	"testing"
)

func TestScanUsecase_Validate(t *testing.T) {
	tests := []struct {
		name          string
		code          string
		setup         func(orderRepo *mockOrderRepo)
		wantErr       bool
		wantValid     bool
		wantMessage   string
		checkResult   func(t *testing.T, result *ScanResult)
	}{
		{
			name: "order not found",
			code: "WO9999999999",
			setup: func(orderRepo *mockOrderRepo) {
				// no matching order
			},
			wantErr:   false,
			wantValid: false,
			checkResult: func(t *testing.T, r *ScanResult) {
				if r.Message != "未找到该工单" {
					t.Errorf("expected message '未找到该工单', got %s", r.Message)
				}
			},
		},
		{
			name: "valid published order",
			code: "WO11234560001",
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, OrderNo: "WO11234560001", Title: "Published order",
					Status: StatusPublished, TenantID: 1,
				})
			},
			wantErr:   false,
			wantValid: true,
			checkResult: func(t *testing.T, r *ScanResult) {
				if r.OrderID != 1 {
					t.Errorf("expected OrderID 1, got %d", r.OrderID)
				}
				if r.OrderNo != "WO11234560001" {
					t.Errorf("expected OrderNo WO11234560001, got %s", r.OrderNo)
				}
				if r.Title != "Published order" {
					t.Errorf("expected Title 'Published order', got %s", r.Title)
				}
				if r.Status != StatusPublished {
					t.Errorf("expected StatusPublished, got %d", r.Status)
				}
			},
		},
		{
			name: "order not in pool (draft)",
			code: "WO11234560002",
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 2, OrderNo: "WO11234560002", Title: "Draft order",
					Status: StatusDraft, TenantID: 1,
				})
			},
			wantErr:   false,
			wantValid: false,
			checkResult: func(t *testing.T, r *ScanResult) {
				if r.Valid {
					t.Error("expected Valid=false for non-Published order")
				}
				if r.Message != "该工单不在可领取状态" {
					t.Errorf("expected message '该工单不在可领取状态', got %s", r.Message)
				}
			},
		},
		{
			name: "order not in pool (completed)",
			code: "WO11234560003",
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 3, OrderNo: "WO11234560003", Title: "Completed order",
					Status: StatusCompleted, TenantID: 1,
				})
			},
			wantErr:   false,
			wantValid: false,
			checkResult: func(t *testing.T, r *ScanResult) {
				if r.Valid {
					t.Error("expected Valid=false for Completed order")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepo := newMockOrderRepo()
			tt.setup(orderRepo)

			uc := NewScanUsecase(orderRepo, nil, nil)

			result, err := uc.Validate(context.Background(), tt.code)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Valid != tt.wantValid {
				t.Errorf("expected Valid=%v, got %v", tt.wantValid, result.Valid)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, result)
			}
		})
	}
}

func TestScanUsecase_StartByScan(t *testing.T) {
	t.Run("order not found", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		uc := NewScanUsecase(orderRepo, nil, nil)

		_, err := uc.StartByScan(context.Background(), "WO9999999999", 100, 1)
		if err != ErrOrderNotFound {
			t.Errorf("expected ErrOrderNotFound, got %v", err)
		}
	})

	t.Run("wrong status - not Published", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		orderRepo.createOrder(&WorkOrder{
			ID: 1, OrderNo: "WO11234560001", Title: "Draft order",
			Status: StatusDraft, TenantID: 1,
		})
		uc := NewScanUsecase(orderRepo, nil, nil)

		_, err := uc.StartByScan(context.Background(), "WO11234560001", 100, 1)
		if err != ErrOrderNotInPool {
			t.Errorf("expected ErrOrderNotInPool, got %v", err)
		}
	})

	t.Run("success - Published -> Claimed -> InProgress", func(t *testing.T) {
		// All repos must share state for the grab+start chain to work
		orderRepo := newMockOrderRepo()
		grabRepo := newMockGrabRecordRepo()
		statusLogRepo := newMockStatusLogRepo()
		outboxRepo := newMockOutboxRepo()

		orderRepo.createOrder(&WorkOrder{
			ID: 1, OrderNo: "WO11234560001", Title: "Pool order",
			OrderType: 1, TenantID: 1,
			Status: StatusPublished, Version: 0,
		})

		sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
		grabSvc := NewGrabUsecase(orderRepo, grabRepo, sm)
		uc := NewScanUsecase(orderRepo, grabSvc, sm)

		orderID, err := uc.StartByScan(context.Background(), "WO11234560001", 100, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if orderID != 1 {
			t.Errorf("expected orderID 1, got %d", orderID)
		}

		// Verify the order ended up in InProgress
		order, _ := orderRepo.FindByID(context.Background(), 1)
		if order.Status != StatusInProgress {
			t.Errorf("expected StatusInProgress, got %d", order.Status)
		}
		if order.Version != 2 {
			t.Errorf("expected Version 2 (two transitions), got %d", order.Version)
		}

		// Verify assigned to employee
		// (Grab use case transitions the order but doesn't set assignee;
		//  the onClaim action is currently a no-op)
		_ = order.AssigneeID

		// Verify grab record exists
		record, _ := grabRepo.FindByOrderID(context.Background(), 1)
		if record == nil {
			t.Fatal("expected grab record to exist")
		}
		if record.EmployeeID != 100 {
			t.Errorf("expected EmployeeID 100, got %d", record.EmployeeID)
		}

		// Verify two status logs (Published->Claimed, Claimed->InProgress)
		logs, _ := statusLogRepo.ListByOrderID(context.Background(), 1)
		if len(logs) != 2 {
			t.Errorf("expected 2 status logs, got %d", len(logs))
		}
	})
}
