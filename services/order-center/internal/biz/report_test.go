package biz

import (
	"context"
	"testing"
)

func TestReportUsecase_ReportComplete(t *testing.T) {
	tests := []struct {
		name         string
		orderID      int64
		operatorID   int64
		tenantID     int64
		completedQty int
		setup        func(orderRepo *mockOrderRepo)
		wantErr      bool
		errCheck     func(t *testing.T, err error)
		checkAfter   func(t *testing.T, orderRepo *mockOrderRepo)
	}{
		{
			name:       "missing orderID",
			orderID:    0,
			operatorID: 1,
			tenantID:   1,
			setup:      func(orderRepo *mockOrderRepo) {},
			wantErr:    true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "order_id") {
					t.Errorf("expected invalid input about order_id, got %v", err)
				}
			},
		},
		{
			name:       "missing operatorID",
			orderID:    1,
			operatorID: 0,
			tenantID:   1,
			setup:      func(orderRepo *mockOrderRepo) {},
			wantErr:    true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "operator_id") {
					t.Errorf("expected invalid input about operator_id, got %v", err)
				}
			},
		},
		{
			name:       "order not found",
			orderID:    999,
			operatorID: 1,
			tenantID:   1,
			setup:      func(orderRepo *mockOrderRepo) {},
			wantErr:    true,
			errCheck: func(t *testing.T, err error) {
				if err != ErrOrderNotFound {
					t.Errorf("expected ErrOrderNotFound, got %v", err)
				}
			},
		},
		{
			name:         "wrong status - order must be InProgress",
			orderID:      1,
			operatorID:   1,
			tenantID:     1,
			completedQty: 0,
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, TenantID: 1, Title: "Draft order", OrderType: 1,
					Status: StatusDraft, Version: 0,
				})
			},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "order must be in progress") {
					t.Errorf("expected in progress error, got %v", err)
				}
			},
		},
		{
			name:         "completed qty exceeds plan qty",
			orderID:      1,
			operatorID:   1,
			tenantID:     1,
			completedQty: 100,
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, TenantID: 1, Title: "In progress order", OrderType: 1,
					Status: StatusInProgress, Version: 0,
					PlanQty: 50,
				})
			},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "exceeds planned quantity") {
					t.Errorf("expected exceeds planned quantity error, got %v", err)
				}
			},
		},
		{
			name:         "success without completedQty",
			orderID:      1,
			operatorID:   100,
			tenantID:     1,
			completedQty: 0,
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, TenantID: 1, OrderNo: "WO11234560001",
					Title: "In progress order", OrderType: 1,
					Status: StatusInProgress, Version: 0,
					PlanQty: 50, CompletedQty: 0,
				})
			},
			wantErr: false,
			checkAfter: func(t *testing.T, orderRepo *mockOrderRepo) {
				order, _ := orderRepo.FindByID(context.Background(), 1)
				if order.Status != StatusCompleted {
					t.Errorf("expected StatusCompleted, got %d", order.Status)
				}
				if order.CompletedQty != 0 {
					t.Errorf("expected CompletedQty to remain 0, got %d", order.CompletedQty)
				}
			},
		},
		{
			name:         "success with completedQty",
			orderID:      1,
			operatorID:   100,
			tenantID:     1,
			completedQty: 30,
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, TenantID: 1, OrderNo: "WO11234560001",
					Title: "In progress order", OrderType: 1,
					Status: StatusInProgress, Version: 0,
					PlanQty: 50, CompletedQty: 0,
				})
			},
			wantErr: false,
			checkAfter: func(t *testing.T, orderRepo *mockOrderRepo) {
				order, _ := orderRepo.FindByID(context.Background(), 1)
				if order.Status != StatusCompleted {
					t.Errorf("expected StatusCompleted, got %d", order.Status)
				}
				if order.CompletedQty != 30 {
					t.Errorf("expected CompletedQty 30, got %d", order.CompletedQty)
				}
				if order.Version != 1 {
					t.Errorf("expected Version 1, got %d", order.Version)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepo := newMockOrderRepo()
			statusLogRepo := newMockStatusLogRepo()
			outboxRepo := newMockOutboxRepo()

			if tt.setup != nil {
				tt.setup(orderRepo)
			}

			sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
			uc := NewReportUsecase(orderRepo, sm)

			err := uc.ReportComplete(context.Background(), tt.orderID, tt.operatorID, tt.tenantID, tt.completedQty)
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

			if tt.checkAfter != nil {
				tt.checkAfter(t, orderRepo)
			}
		})
	}
}
