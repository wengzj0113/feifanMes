package biz

import (
	"context"
	"testing"
	"time"
)

func TestNewWorkOrderService(t *testing.T) {
	repo := newMockOrderRepo()
	sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
	svc := NewWorkOrderService(repo, sm)
	if svc == nil {
		t.Fatal("expected non-nil service")
	}
}

func TestWorkOrderService_Create(t *testing.T) {
	tests := []struct {
		name    string
		order   *WorkOrder
		wantErr bool
	}{
		{
			name:    "empty title",
			order:   &WorkOrder{TenantID: 1, OrderType: 1, PlanStart: "2026-05-01", PlanEnd: "2026-05-10"},
			wantErr: true,
		},
		{
			name:    "empty order type",
			order:   &WorkOrder{TenantID: 1, Title: "Test", PlanStart: "2026-05-01", PlanEnd: "2026-05-10"},
			wantErr: true,
		},
		{
			name:    "missing plan start",
			order:   &WorkOrder{TenantID: 1, Title: "Test", OrderType: 1, PlanEnd: "2026-05-10"},
			wantErr: true,
		},
		{
			name:    "missing plan end",
			order:   &WorkOrder{TenantID: 1, Title: "Test", OrderType: 1, PlanStart: "2026-05-01"},
			wantErr: true,
		},
		{
			name:    "success",
			order:   &WorkOrder{TenantID: 1, Title: "Test Order", OrderType: 1, PlanStart: "2026-05-01", PlanEnd: "2026-05-10"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockOrderRepo()
			sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
			svc := NewWorkOrderService(repo, sm)

			err := svc.Create(context.Background(), tt.order)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Verify auto-generated fields
			if tt.order.OrderNo == "" {
				t.Error("expected non-empty order number")
			}
			if tt.order.Status != StatusDraft {
				t.Errorf("expected StatusDraft, got %d", tt.order.Status)
			}
			if tt.order.Version != 0 {
				t.Errorf("expected Version 0, got %d", tt.order.Version)
			}
			if tt.order.CreatedAt.IsZero() {
				t.Error("expected non-zero CreatedAt")
			}
			if tt.order.UpdatedAt.IsZero() {
				t.Error("expected non-zero UpdatedAt")
			}
		})
	}
}

func TestGenerateOrderNo(t *testing.T) {
	tests := []struct {
		name     string
		orderType int8
		time     time.Time
		seq      int32
		want     string
	}{
		{
			name:      "type 1, seq 1",
			orderType: 1,
			time:      time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC),
			seq:       1,
			want:      "WO12605020001",
		},
		{
			name:      "type 2, seq 9999",
			orderType: 2,
			time:      time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			seq:       9999,
			want:      "WO22612319999",
		},
		{
			name:      "type 9, seq 123",
			orderType: 9,
			time:      time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			seq:       123,
			want:      "WO92501010123",
		},
		{
			name:      "type 0, seq 0",
			orderType: 0,
			time:      time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC),
			seq:       0,
			want:      "WO02605020000",
		},
		{
			name:      "mid-year date",
			orderType: 3,
			time:      time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC),
			seq:       42,
			want:      "WO32607150042",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateOrderNo(tt.orderType, tt.time, tt.seq)
			if got != tt.want {
				t.Errorf("generateOrderNo(%d, %v, %d) = %s; want %s",
					tt.orderType, tt.time, tt.seq, got, tt.want)
			}
		})
	}
}

func TestWorkOrderService_Update(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		setup   func(repo *mockOrderRepo) *WorkOrder
		update  *WorkOrder
		wantErr bool
		errMsg  string
	}{
		{
			name: "order not found",
			setup: func(repo *mockOrderRepo) *WorkOrder {
				return &WorkOrder{ID: 999}
			},
			update:  &WorkOrder{ID: 999, Title: "Updated"},
			wantErr: true,
			errMsg:  "order not found",
		},
		{
			name: "not draft status",
			setup: func(repo *mockOrderRepo) *WorkOrder {
				o := &WorkOrder{ID: 1, TenantID: 1, Title: "Existing", Status: StatusPublished, Version: 1}
				o.CreatedAt = now
				o.UpdatedAt = now
				repo.createOrder(o)
				return o
			},
			update:  &WorkOrder{ID: 1, Title: "Updated"},
			wantErr: true,
			errMsg:  "only draft orders can be updated",
		},
		{
			name: "success",
			setup: func(repo *mockOrderRepo) *WorkOrder {
				o := &WorkOrder{ID: 1, TenantID: 1, Title: "Existing", Status: StatusDraft, Version: 5}
				o.CreatedAt = now
				o.UpdatedAt = now
				repo.createOrder(o)
				return o
			},
			update:  &WorkOrder{ID: 1, TenantID: 1, Title: "Updated Title", Description: "New desc"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockOrderRepo()
			sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
			svc := NewWorkOrderService(repo, sm)

			existing := tt.setup(repo)
			_ = existing

			err := svc.Update(context.Background(), tt.update)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.errMsg)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.update.Version != 5 {
				t.Errorf("expected Version 5 (from existing), got %d", tt.update.Version)
			}
		})
	}
}

func TestWorkOrderService_Get(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		setup   func(repo *mockOrderRepo)
		wantErr bool
	}{
		{
			name: "not found",
			id:   999,
			setup: func(repo *mockOrderRepo) {
				// no orders
			},
			wantErr: true,
		},
		{
			name: "success",
			id:   1,
			setup: func(repo *mockOrderRepo) {
				o := &WorkOrder{ID: 1, TenantID: 1, Title: "Found", Status: StatusDraft, Version: 1}
				repo.createOrder(o)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockOrderRepo()
			sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
			svc := NewWorkOrderService(repo, sm)

			tt.setup(repo)

			got, err := svc.Get(context.Background(), tt.id)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != tt.id {
				t.Errorf("expected ID %d, got %d", tt.id, got.ID)
			}
		})
	}
}

func TestWorkOrderService_List(t *testing.T) {
	t.Run("success with defaults", func(t *testing.T) {
		repo := newMockOrderRepo()
		sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
		svc := NewWorkOrderService(repo, sm)

		o := &WorkOrder{ID: 1, TenantID: 42, Title: "Order 1", Status: StatusDraft}
		repo.createOrder(o)

		orders, total, err := svc.List(context.Background(), 42, OrderFilter{}, 0, 200)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 1 {
			t.Errorf("expected total 1, got %d", total)
		}
		if len(orders) != 1 {
			t.Fatalf("expected 1 order, got %d", len(orders))
		}
	})

	t.Run("page defaults to 1 when below 1", func(t *testing.T) {
		repo := newMockOrderRepo()
		repo.listFunc = func(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error) {
			if page != 1 {
				t.Errorf("expected page default 1, got %d", page)
			}
			if pageSize != 20 {
				t.Errorf("expected pageSize default 20, got %d", pageSize)
			}
			return nil, 0, nil
		}
		sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
		svc := NewWorkOrderService(repo, sm)

		svc.List(context.Background(), 1, OrderFilter{}, 0, 200)
	})

	t.Run("pageSize defaults to 20 when below 1", func(t *testing.T) {
		repo := newMockOrderRepo()
		repo.listFunc = func(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error) {
			if pageSize != 20 {
				t.Errorf("expected pageSize default 20, got %d", pageSize)
			}
			return nil, 0, nil
		}
		sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
		svc := NewWorkOrderService(repo, sm)

		svc.List(context.Background(), 1, OrderFilter{}, 1, 0)
	})
}

func TestWorkOrderService_Transition(t *testing.T) {
	t.Run("order not found", func(t *testing.T) {
		repo := newMockOrderRepo()
		sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
		svc := NewWorkOrderService(repo, sm)

		err := svc.Transition(context.Background(), 999, 1, 1, StatusPublished, "publish")
		if err == nil {
			t.Fatal("expected error but got nil")
		}
		if err != ErrOrderNotFound {
			t.Errorf("expected ErrOrderNotFound, got %v", err)
		}
	})

	t.Run("success Draft -> Published", func(t *testing.T) {
		repo := newMockOrderRepo()
		repo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, Title: "Test", OrderType: 1,
			PlanStart: "2026-05-01", PlanEnd: "2026-05-10",
			Status: StatusDraft, Version: 0,
		})
		sm := NewStateMachine(repo, newMockStatusLogRepo(), newMockOutboxRepo())
		svc := NewWorkOrderService(repo, sm)

		err := svc.Transition(context.Background(), 1, 1, 1, StatusPublished, "publishing")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		order, _ := repo.FindByID(context.Background(), 1)
		if order.Status != StatusPublished {
			t.Errorf("expected StatusPublished, got %d", order.Status)
		}
		if order.Version != 1 {
			t.Errorf("expected Version 1, got %d", order.Version)
		}
	})
}

func TestWorkOrderService_GetStatusLogs(t *testing.T) {
	repo := newMockOrderRepo()
	statusLogRepo := newMockStatusLogRepo()
	sm := NewStateMachine(repo, statusLogRepo, newMockOutboxRepo())
	svc := NewWorkOrderService(repo, sm)

	// Insert a log directly
	statusLogRepo.logs = append(statusLogRepo.logs, &StatusLog{
		ID: 1, WorkOrderID: 1, FromStatus: StatusDraft, ToStatus: StatusPublished,
	})

	logs, err := svc.GetStatusLogs(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}
	if logs[0].FromStatus != StatusDraft || logs[0].ToStatus != StatusPublished {
		t.Errorf("unexpected status transition in log")
	}
}

// contains is a helper for error message substring matching.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsSubstring(s, substr)
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
