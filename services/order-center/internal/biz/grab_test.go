package biz

import (
	"context"
	"testing"
)

func TestGrabUsecase_Grab(t *testing.T) {
	tests := []struct {
		name       string
		orderID    int64
		employeeID int64
		tenantID   int64
		setup      func(orderRepo *mockOrderRepo, grabRepo *mockGrabRecordRepo)
		wantErr    bool
		errCheck   func(t *testing.T, err error)
		checkAfter func(t *testing.T, orderRepo *mockOrderRepo, grabRepo *mockGrabRecordRepo)
	}{
		{
			name:       "invalid params - zero orderID",
			orderID:    0,
			employeeID: 1,
			tenantID:   1,
			wantErr:    true,
			errCheck: func(t *testing.T, err error) {
				if err != ErrInvalidInput {
					t.Errorf("expected ErrInvalidInput, got %v", err)
				}
			},
		},
		{
			name:       "invalid params - zero employeeID",
			orderID:    1,
			employeeID: 0,
			tenantID:   1,
			wantErr:    true,
			errCheck: func(t *testing.T, err error) {
				if err != ErrInvalidInput {
					t.Errorf("expected ErrInvalidInput, got %v", err)
				}
			},
		},
		{
			name:       "order not found",
			orderID:    999,
			employeeID: 1,
			tenantID:   1,
			setup: func(orderRepo *mockOrderRepo, grabRepo *mockGrabRecordRepo) {
				// no orders
			},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err != ErrOrderNotFound {
					t.Errorf("expected ErrOrderNotFound, got %v", err)
				}
			},
		},
		{
			name:       "wrong status - not Published",
			orderID:    1,
			employeeID: 1,
			tenantID:   1,
			setup: func(orderRepo *mockOrderRepo, grabRepo *mockGrabRecordRepo) {
				order := &WorkOrder{
					ID: 1, TenantID: 1, Title: "Draft order", OrderType: 1,
					Status: StatusDraft, Version: 0,
				}
				orderRepo.createOrder(order)
			},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err != ErrOrderNotInPool {
					t.Errorf("expected ErrOrderNotInPool, got %v", err)
				}
			},
		},
		{
			name:       "success",
			orderID:    1,
			employeeID: 100,
			tenantID:   1,
			setup: func(orderRepo *mockOrderRepo, grabRepo *mockGrabRecordRepo) {
				order := &WorkOrder{
					ID: 1, TenantID: 1, Title: "Published order", OrderType: 1,
					Status: StatusPublished, Version: 0,
				}
				orderRepo.createOrder(order)
			},
			wantErr: false,
			checkAfter: func(t *testing.T, orderRepo *mockOrderRepo, grabRepo *mockGrabRecordRepo) {
				// Verify the order status transitioned
				order, err := orderRepo.FindByID(context.Background(), 1)
				if err != nil {
					t.Fatalf("FindByID failed: %v", err)
				}
				if order == nil {
					t.Fatal("order not found after grab")
				}
				if order.Status != StatusClaimed {
					t.Errorf("expected StatusClaimed, got %d", order.Status)
				}
				if order.Version != 1 {
					t.Errorf("expected Version 1, got %d", order.Version)
				}

				// Verify grab record was created
				record, err := grabRepo.FindByOrderID(context.Background(), 1)
				if err != nil {
					t.Fatalf("FindByOrderID failed: %v", err)
				}
				if record == nil {
					t.Fatal("expected grab record to exist")
				}
				if record.EmployeeID != 100 {
					t.Errorf("expected EmployeeID 100, got %d", record.EmployeeID)
				}
				if record.TenantID != 1 {
					t.Errorf("expected TenantID 1, got %d", record.TenantID)
				}
				if record.Status != 1 {
					t.Errorf("expected Status 1, got %d", record.Status)
				}
				if record.GrabDeadline.IsZero() {
					t.Error("expected non-zero GrabDeadline")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepo := newMockOrderRepo()
			grabRepo := newMockGrabRecordRepo()
			statusLogRepo := newMockStatusLogRepo()
			outboxRepo := newMockOutboxRepo()

			if tt.setup != nil {
				tt.setup(orderRepo, grabRepo)
			}

			sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
			uc := NewGrabUsecase(orderRepo, grabRepo, sm)

			err := uc.Grab(context.Background(), tt.orderID, tt.employeeID, tt.tenantID)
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
				tt.checkAfter(t, orderRepo, grabRepo)
			}
		})
	}
}
