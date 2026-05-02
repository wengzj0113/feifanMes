package biz

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewStateMachine(t *testing.T) {
	orderRepo := newMockOrderRepo()
	statusLogRepo := newMockStatusLogRepo()
	outboxRepo := newMockOutboxRepo()

	sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
	if sm == nil {
		t.Fatal("expected non-nil state machine")
	}

	// Verify all valid transitions are present
	checkTransition := func(from, to OrderStatus) {
		t.Helper()
		toMap, ok := sm.transitions[from]
		if !ok {
			t.Errorf("missing transitions from status %d", from)
			return
		}
		if _, ok := toMap[to]; !ok {
			t.Errorf("missing transition %d -> %d", from, to)
		}
	}

	// Draft
	checkTransition(StatusDraft, StatusPublished)
	checkTransition(StatusDraft, StatusCancelled)

	// Published
	checkTransition(StatusPublished, StatusClaimed)
	checkTransition(StatusPublished, StatusCancelled)
	checkTransition(StatusPublished, StatusDraft)

	// Claimed
	checkTransition(StatusClaimed, StatusInProgress)
	checkTransition(StatusClaimed, StatusPublished)

	// InProgress
	checkTransition(StatusInProgress, StatusCompleted)
	checkTransition(StatusInProgress, StatusPublished)

	// Completed
	checkTransition(StatusCompleted, StatusClosed)
	checkTransition(StatusCompleted, StatusRework)

	// Rework
	checkTransition(StatusRework, StatusInProgress)
	checkTransition(StatusRework, StatusCompleted)
	checkTransition(StatusRework, StatusAdminReview)

	// AdminReview
	checkTransition(StatusAdminReview, StatusClosed)
	checkTransition(StatusAdminReview, StatusCompleted)

	// Terminal states should have no outgoing transitions
	if len(sm.transitions[StatusCancelled]) != 0 {
		t.Error("expected StatusCancelled to have no outgoing transitions")
	}
	if len(sm.transitions[StatusClosed]) != 0 {
		t.Error("expected StatusClosed to have no outgoing transitions")
	}

	// Verify condition is attached to Draft->Published
	pubTrans := sm.transitions[StatusDraft][StatusPublished]
	if pubTrans.Condition == nil {
		t.Error("expected Draft->Published to have a condition")
	}
	if pubTrans.Label != EventPublish {
		t.Errorf("expected label %s, got %s", EventPublish, pubTrans.Label)
	}
}

func TestValidTransitions(t *testing.T) {
	tests := []struct {
		from OrderStatus
		to   []OrderStatus
	}{
		{StatusDraft, []OrderStatus{StatusPublished, StatusCancelled}},
		{StatusPublished, []OrderStatus{StatusClaimed, StatusCancelled, StatusDraft}},
		{StatusClaimed, []OrderStatus{StatusInProgress, StatusPublished}},
		{StatusInProgress, []OrderStatus{StatusCompleted, StatusPublished}},
		{StatusCompleted, []OrderStatus{StatusClosed, StatusRework}},
		{StatusRework, []OrderStatus{StatusInProgress, StatusCompleted, StatusAdminReview}},
		{StatusAdminReview, []OrderStatus{StatusClosed, StatusCompleted}},
		{StatusCancelled, nil},
		{StatusClosed, nil},
	}

	for _, tt := range tests {
		t.Run(statusName(tt.from), func(t *testing.T) {
			toList, ok := ValidTransitions[tt.from]
			if !ok {
				t.Fatal("missing from ValidTransitions")
			}
			if len(toList) != len(tt.to) {
				t.Errorf("expected %d targets, got %d", len(tt.to), len(toList))
			}
		})
	}
}

func TestStateMachine_Execute(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name         string
		setupOrder   *WorkOrder
		targetStatus OrderStatus
		beforeExec   func(repo *mockOrderRepo, slRepo *mockStatusLogRepo, outboxRepo *mockOutboxRepo)
		wantErr      bool
		checkOrder   func(t *testing.T, order *WorkOrder)
	}{
		{
			name: "Draft->Published condition met",
			setupOrder: &WorkOrder{
				ID: 1, TenantID: 1, Title: "Test", OrderType: 1,
				PlanStart: "2026-05-01", PlanEnd: "2026-05-10",
				Status: StatusDraft, Version: 0,
			},
			targetStatus: StatusPublished,
			wantErr:      false,
			checkOrder: func(t *testing.T, o *WorkOrder) {
				if o.Status != StatusPublished {
					t.Errorf("expected StatusPublished, got %d", o.Status)
				}
				if o.Version != 1 {
					t.Errorf("expected Version 1, got %d", o.Version)
				}
			},
		},
		{
			name: "Draft->Published condition not met (empty title)",
			setupOrder: &WorkOrder{
				ID: 2, TenantID: 1, Title: "", OrderType: 1,
				PlanStart: "2026-05-01", PlanEnd: "2026-05-10",
				Status: StatusDraft, Version: 0,
			},
			targetStatus: StatusPublished,
			wantErr:      true,
		},
		{
			name: "Draft->Published condition not met (empty PlanStart)",
			setupOrder: &WorkOrder{
				ID: 3, TenantID: 1, Title: "Test", OrderType: 1,
				PlanStart: "", PlanEnd: "2026-05-10",
				Status: StatusDraft, Version: 0,
			},
			targetStatus: StatusPublished,
			wantErr:      true,
		},
		{
			name: "Draft->Published condition not met (empty PlanEnd)",
			setupOrder: &WorkOrder{
				ID: 4, TenantID: 1, Title: "Test", OrderType: 1,
				PlanStart: "2026-05-01", PlanEnd: "",
				Status: StatusDraft, Version: 0,
			},
			targetStatus: StatusPublished,
			wantErr:      true,
		},
		{
			name: "Published->Claimed",
			setupOrder: &WorkOrder{
				ID: 5, TenantID: 1, Title: "Test",
				Status: StatusPublished, Version: 0,
			},
			targetStatus: StatusClaimed,
			wantErr:      false,
			checkOrder: func(t *testing.T, o *WorkOrder) {
				if o.Status != StatusClaimed {
					t.Errorf("expected StatusClaimed, got %d", o.Status)
				}
			},
		},
		{
			name: "Claimed->InProgress",
			setupOrder: &WorkOrder{
				ID: 6, TenantID: 1, Title: "Test",
				Status: StatusClaimed, Version: 0,
			},
			targetStatus: StatusInProgress,
			wantErr:      false,
			checkOrder: func(t *testing.T, o *WorkOrder) {
				if o.Status != StatusInProgress {
					t.Errorf("expected StatusInProgress, got %d", o.Status)
				}
			},
		},
		{
			name: "InProgress->Completed",
			setupOrder: &WorkOrder{
				ID: 7, TenantID: 1, Title: "Test",
				Status: StatusInProgress, Version: 0,
			},
			targetStatus: StatusCompleted,
			wantErr:      false,
			checkOrder: func(t *testing.T, o *WorkOrder) {
				if o.Status != StatusCompleted {
					t.Errorf("expected StatusCompleted, got %d", o.Status)
				}
			},
		},
		{
			name: "Completed->Closed (QC pass)",
			setupOrder: &WorkOrder{
				ID: 8, TenantID: 1, Title: "Test",
				Status: StatusCompleted, Version: 0,
			},
			targetStatus: StatusClosed,
			wantErr:      false,
			checkOrder: func(t *testing.T, o *WorkOrder) {
				if o.Status != StatusClosed {
					t.Errorf("expected StatusClosed, got %d", o.Status)
				}
			},
		},
		{
			name: "Completed->Rework (QC fail)",
			setupOrder: &WorkOrder{
				ID: 9, TenantID: 1, Title: "Test",
				Status: StatusCompleted, Version: 0,
			},
			targetStatus: StatusRework,
			wantErr:      false,
			checkOrder: func(t *testing.T, o *WorkOrder) {
				if o.Status != StatusRework {
					t.Errorf("expected StatusRework, got %d", o.Status)
				}
			},
		},
		{
			name: "Rework->InProgress",
			setupOrder: &WorkOrder{
				ID: 10, TenantID: 1, Title: "Test",
				Status: StatusRework, Version: 0,
			},
			targetStatus: StatusInProgress,
			wantErr:      false,
			checkOrder: func(t *testing.T, o *WorkOrder) {
				if o.Status != StatusInProgress {
					t.Errorf("expected StatusInProgress, got %d", o.Status)
				}
			},
		},
		{
			name: "Rework->AdminReview",
			setupOrder: &WorkOrder{
				ID: 11, TenantID: 1, Title: "Test",
				Status: StatusRework, Version: 0,
			},
			targetStatus: StatusAdminReview,
			wantErr:      false,
		},
		{
			name: "AdminReview->Closed (scrap)",
			setupOrder: &WorkOrder{
				ID: 12, TenantID: 1, Title: "Test",
				Status: StatusAdminReview, Version: 0,
			},
			targetStatus: StatusClosed,
			wantErr:      false,
		},
		{
			name: "AdminReview->Completed (concession)",
			setupOrder: &WorkOrder{
				ID: 13, TenantID: 1, Title: "Test",
				Status: StatusAdminReview, Version: 0,
			},
			targetStatus: StatusCompleted,
			wantErr:      false,
		},
		{
			name: "invalid transition Draft->InProgress",
			setupOrder: &WorkOrder{
				ID: 14, TenantID: 1, Title: "Test",
				Status: StatusDraft, Version: 0,
			},
			targetStatus: StatusInProgress,
			wantErr:      true,
		},
		{
			name: "invalid transition Draft->Claimed",
			setupOrder: &WorkOrder{
				ID: 15, TenantID: 1, Title: "Test",
				Status: StatusDraft, Version: 0,
			},
			targetStatus: StatusClaimed,
			wantErr:      true,
		},
		{
			name: "concurrent modification - version conflict",
			setupOrder: &WorkOrder{
				ID: 16, TenantID: 1, Title: "Test",
				Status: StatusDraft, Version: 0,
			},
			targetStatus: StatusPublished,
			beforeExec: func(repo *mockOrderRepo, slRepo *mockStatusLogRepo, outboxRepo *mockOutboxRepo) {
				// Change the version externally to simulate concurrent modification
				repo.mu.Lock()
				if o, ok := repo.orders[16]; ok {
					o.Version = 99
				}
				repo.mu.Unlock()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepo := newMockOrderRepo()
			statusLogRepo := newMockStatusLogRepo()
			outboxRepo := newMockOutboxRepo()

			// Setup: pre-create the order
			orderRepo.createOrder(tt.setupOrder)

			sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)

			// Reload the order pointer from the repo so state machine sees it
			order, err := orderRepo.FindByID(context.Background(), tt.setupOrder.ID)
			if err != nil || order == nil {
				t.Fatal("failed to reload setup order")
			}

			if tt.beforeExec != nil {
				tt.beforeExec(orderRepo, statusLogRepo, outboxRepo)
			}

			c := &Context{
				Order:      order,
				OperatorID: 1,
				TenantID:   1,
				Timestamp:  now,
			}
			err = sm.Execute(context.Background(), c, tt.targetStatus)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.checkOrder != nil {
				tt.checkOrder(t, order)
			}

			// Verify status log was inserted
			logs, err := statusLogRepo.ListByOrderID(context.Background(), tt.setupOrder.ID)
			if err != nil {
				t.Fatalf("failed to list status logs: %v", err)
			}
			if len(logs) != 1 {
				t.Errorf("expected 1 status log, got %d", len(logs))
			}

			// Verify outbox item was inserted
			outboxItems, err := outboxRepo.FindPending(context.Background(), 10)
			if err != nil {
				t.Fatalf("failed to list outbox items: %v", err)
			}
			if len(outboxItems) != 1 {
				t.Errorf("expected 1 outbox item, got %d", len(outboxItems))
			}
		})
	}
}

func TestStateMachine_Execute_BeginTxFailure(t *testing.T) {
	orderRepo := newMockOrderRepo()
	orderRepo.createOrder(&WorkOrder{
		ID: 1, TenantID: 1, Title: "Test", OrderType: 1,
		PlanStart: "2026-05-01", PlanEnd: "2026-05-10",
		Status: StatusDraft, Version: 0,
	})
	orderRepo.beginTxFunc = func(ctx context.Context) (context.Context, Tx, error) {
		return ctx, nil, errors.New("db connection failed")
	}
	statusLogRepo := newMockStatusLogRepo()
	outboxRepo := newMockOutboxRepo()

	sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
	order, _ := orderRepo.FindByID(context.Background(), 1)

	c := &Context{Order: order, OperatorID: 1, TenantID: 1, Timestamp: time.Now()}
	err := sm.Execute(context.Background(), c, StatusPublished)
	if err == nil {
		t.Fatal("expected error for BeginTx failure")
	}
}

func TestStateMachine_Execute_UpdateStatusFailure(t *testing.T) {
	orderRepo := newMockOrderRepo()
	orderRepo.createOrder(&WorkOrder{
		ID: 1, TenantID: 1, Title: "Test", OrderType: 1,
		PlanStart: "2026-05-01", PlanEnd: "2026-05-10",
		Status: StatusDraft, Version: 0,
	})
	orderRepo.updateStatusAndVersionFunc = func(ctx context.Context, id int64, currentStatus, targetStatus OrderStatus, currentVersion int32) (int64, error) {
		return 0, errors.New("db error")
	}
	statusLogRepo := newMockStatusLogRepo()
	outboxRepo := newMockOutboxRepo()

	sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
	order, _ := orderRepo.FindByID(context.Background(), 1)

	c := &Context{Order: order, OperatorID: 1, TenantID: 1, Timestamp: time.Now()}
	err := sm.Execute(context.Background(), c, StatusPublished)
	if err == nil {
		t.Fatal("expected error for UpdateStatus failure")
	}
}

func TestStateMachine_GetStatusLogs(t *testing.T) {
	orderRepo := newMockOrderRepo()
	statusLogRepo := newMockStatusLogRepo()
	outboxRepo := newMockOutboxRepo()

	_ = statusLogRepo.Insert(context.Background(), &StatusLog{
		WorkOrderID: 1, FromStatus: StatusDraft, ToStatus: StatusPublished,
	})
	_ = statusLogRepo.Insert(context.Background(), &StatusLog{
		WorkOrderID: 1, FromStatus: StatusPublished, ToStatus: StatusClaimed,
	})

	sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)

	logs, err := sm.GetStatusLogs(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(logs) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(logs))
	}
}

// -- Test transition conditions --

func TestCanPublish(t *testing.T) {
	orderRepo := newMockOrderRepo()
	sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())

	tests := []struct {
		name  string
		order *WorkOrder
		want  bool
	}{
		{
			name:  "all fields present",
			order: &WorkOrder{Title: "Test", PlanStart: "2026-05-01", PlanEnd: "2026-05-10"},
			want:  true,
		},
		{
			name:  "empty title",
			order: &WorkOrder{Title: "", PlanStart: "2026-05-01", PlanEnd: "2026-05-10"},
			want:  false,
		},
		{
			name:  "empty PlanStart",
			order: &WorkOrder{Title: "Test", PlanStart: "", PlanEnd: "2026-05-10"},
			want:  false,
		},
		{
			name:  "empty PlanEnd",
			order: &WorkOrder{Title: "Test", PlanStart: "2026-05-01", PlanEnd: ""},
			want:  false,
		},
		{
			name:  "all fields empty",
			order: &WorkOrder{},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Context{Order: tt.order}
			got := sm.canPublish(c)
			if got != tt.want {
				t.Errorf("canPublish() = %v, want %v", got, tt.want)
			}
		})
	}
}

// -- Test transition actions --

func TestTransitionActions(t *testing.T) {
	orderRepo := newMockOrderRepo()
	sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())

	t.Run("onClaim returns nil", func(t *testing.T) {
		c := &Context{Order: &WorkOrder{ID: 1}}
		err := sm.onClaim(c)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("onStart returns nil", func(t *testing.T) {
		c := &Context{Order: &WorkOrder{ID: 1}}
		err := sm.onStart(c)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("onUnclaim clears assignee", func(t *testing.T) {
		order := &WorkOrder{ID: 1, AssigneeID: 100}
		c := &Context{Order: order}
		err := sm.onUnclaim(c)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
		if order.AssigneeID != 0 {
			t.Errorf("expected AssigneeID 0, got %d", order.AssigneeID)
		}
	})

	t.Run("onComplete returns nil", func(t *testing.T) {
		c := &Context{Order: &WorkOrder{ID: 1}}
		err := sm.onComplete(c)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("onClose returns nil", func(t *testing.T) {
		c := &Context{Order: &WorkOrder{ID: 1}}
		err := sm.onClose(c)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("onRework returns nil", func(t *testing.T) {
		c := &Context{Order: &WorkOrder{ID: 1}}
		err := sm.onRework(c)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("onScrap returns nil", func(t *testing.T) {
		c := &Context{Order: &WorkOrder{ID: 1}}
		err := sm.onScrap(c)
		if err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})
}

// Helper to produce readable status names.
func statusName(s OrderStatus) string {
	switch s {
	case StatusDraft:
		return "StatusDraft"
	case StatusPublished:
		return "StatusPublished"
	case StatusClaimed:
		return "StatusClaimed"
	case StatusInProgress:
		return "StatusInProgress"
	case StatusCompleted:
		return "StatusCompleted"
	case StatusRework:
		return "StatusRework"
	case StatusClosed:
		return "StatusClosed"
	case StatusCancelled:
		return "StatusCancelled"
	case StatusAdminReview:
		return "StatusAdminReview"
	default:
		return "Unknown"
	}
}
