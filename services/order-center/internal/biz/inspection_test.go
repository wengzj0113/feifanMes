package biz

import (
	"context"
	"testing"
)

func TestInspectionUsecase_Create(t *testing.T) {
	tests := []struct {
		name        string
		inspection  *Inspection
		setup       func(orderRepo *mockOrderRepo)
		wantErr     bool
		errCheck    func(t *testing.T, err error)
		checkAfter  func(t *testing.T, repo *mockInspectionRepo, ins *Inspection)
	}{
		{
			name: "missing work_order_id",
			inspection: &Inspection{
				WorkOrderID: 0,
				InspectorID: 1,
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
			name: "missing inspector_id",
			inspection: &Inspection{
				WorkOrderID: 1,
				InspectorID: 0,
			},
			setup:   func(orderRepo *mockOrderRepo) {},
			wantErr: true,
			errCheck: func(t *testing.T, err error) {
				if err == nil || !contains(err.Error(), "inspector_id") {
					t.Errorf("expected invalid input about inspector_id, got %v", err)
				}
			},
		},
		{
			name: "order not found",
			inspection: &Inspection{
				WorkOrderID: 999,
				InspectorID: 1,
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
			name: "success",
			inspection: &Inspection{
				WorkOrderID:    1,
				InspectorID:    100,
				InspectionType: 3,
			},
			setup: func(orderRepo *mockOrderRepo) {
				orderRepo.createOrder(&WorkOrder{
					ID: 1, TenantID: 42, OrderNo: "WO11234560001",
					Title: "Order for inspection", OrderType: 1,
				})
			},
			wantErr: false,
			checkAfter: func(t *testing.T, repo *mockInspectionRepo, ins *Inspection) {
				if ins.OrderNo != "WO11234560001" {
					t.Errorf("expected OrderNo WO11234560001, got %s", ins.OrderNo)
				}
				if ins.TenantID != 42 {
					t.Errorf("expected TenantID 42, got %d", ins.TenantID)
				}
				if ins.Status != InspectionStatusPending {
					t.Errorf("expected Status %d (Pending), got %d", InspectionStatusPending, ins.Status)
				}
				if ins.CreatedAt.IsZero() {
					t.Error("expected non-zero CreatedAt")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepo := newMockOrderRepo()
			insRepo := newMockInspectionRepo()

			if tt.setup != nil {
				tt.setup(orderRepo)
			}

			sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
			uc := NewInspectionUsecase(insRepo, orderRepo, sm, nil)

			err := uc.Create(context.Background(), tt.inspection)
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
				tt.checkAfter(t, insRepo, tt.inspection)
			}
		})
	}
}

func TestInspectionUsecase_ListByOrderID(t *testing.T) {
	insRepo := newMockInspectionRepo()
	insRepo.listFunc = func(ctx context.Context, orderID int64, page, pageSize int32) ([]*Inspection, int32, error) {
		if pageSize < 1 || pageSize > 100 {
			t.Errorf("unexpected pageSize %d", pageSize)
		}
		return nil, 0, nil
	}

	uc := NewInspectionUsecase(insRepo, newMockOrderRepo(),
		NewStateMachine(newMockOrderRepo(), newMockStatusLogRepo(), newMockOutboxRepo()), nil)

	t.Run("defaults when page below 1", func(t *testing.T) {
		uc.ListByOrderID(context.Background(), 1, 0, 0)
	})

	t.Run("defaults when pageSize exceeds 100", func(t *testing.T) {
		uc.ListByOrderID(context.Background(), 1, 1, 200)
	})
}

func TestInspectionUsecase_QCPass(t *testing.T) {
	t.Run("success - Completed to Closed", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		insRepo := newMockInspectionRepo()
		statusLogRepo := newMockStatusLogRepo()
		outboxRepo := newMockOutboxRepo()

		orderRepo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, OrderNo: "WO11234560001",
			Title: "Completed order", OrderType: 1,
			Status: StatusCompleted, Version: 0,
		})
		sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
		uc := NewInspectionUsecase(insRepo, orderRepo, sm, nil)

		err := uc.QCPass(context.Background(), 1, 200, "QC passed")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify inspection record
		insList, _, _ := insRepo.ListByOrderID(context.Background(), 1, 1, 20)
		if len(insList) != 1 {
			t.Fatalf("expected 1 inspection record, got %d", len(insList))
		}
		if insList[0].Result != InspectionResultPass {
			t.Errorf("expected Result Pass (%d), got %d", InspectionResultPass, insList[0].Result)
		}
		if insList[0].Status != InspectionStatusDone {
			t.Errorf("expected Status Done (%d), got %d", InspectionStatusDone, insList[0].Status)
		}
		if insList[0].InspectorID != 200 {
			t.Errorf("expected InspectorID 200, got %d", insList[0].InspectorID)
		}
		if insList[0].RejectionReason != "QC passed" {
			t.Errorf("expected RejectionReason 'QC passed', got %s", insList[0].RejectionReason)
		}

		// Verify order transitioned
		order, _ := orderRepo.FindByID(context.Background(), 1)
		if order.Status != StatusClosed {
			t.Errorf("expected StatusClosed, got %d", order.Status)
		}
	})

	t.Run("order not completed - error", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		insRepo := newMockInspectionRepo()

		orderRepo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, Title: "Draft order",
			Status: StatusDraft, Version: 0,
		})
		sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
		uc := NewInspectionUsecase(insRepo, orderRepo, sm, nil)

		err := uc.QCPass(context.Background(), 1, 200, "QC pass on draft")
		if err == nil {
			t.Fatal("expected error but got nil")
		}
		if !contains(err.Error(), "order must be completed") {
			t.Errorf("expected order must be completed error, got %v", err)
		}
	})
}

func TestInspectionUsecase_QCFail(t *testing.T) {
	orderRepo := newMockOrderRepo()
	insRepo := newMockInspectionRepo()
	statusLogRepo := newMockStatusLogRepo()
	outboxRepo := newMockOutboxRepo()

	orderRepo.createOrder(&WorkOrder{
		ID: 1, TenantID: 1, OrderNo: "WO11234560001",
		Title: "Completed order", OrderType: 1,
		Status: StatusCompleted, Version: 0,
	})
	sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
	uc := NewInspectionUsecase(insRepo, orderRepo, sm, nil)

	err := uc.QCFail(context.Background(), 1, 200, "QC failed - defects found")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify inspection record
	insList, _, _ := insRepo.ListByOrderID(context.Background(), 1, 1, 20)
	if len(insList) != 1 {
		t.Fatalf("expected 1 inspection record, got %d", len(insList))
	}
	if insList[0].Result != InspectionResultFail {
		t.Errorf("expected Result Fail (%d), got %d", InspectionResultFail, insList[0].Result)
	}

	// Verify order transitioned to Rework
	order, _ := orderRepo.FindByID(context.Background(), 1)
	if order.Status != StatusRework {
		t.Errorf("expected StatusRework, got %d", order.Status)
	}
}

func TestInspectionUsecase_AdminReviewFinalize(t *testing.T) {
	t.Run("scrap - Completed to Closed", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		insRepo := newMockInspectionRepo()

		orderRepo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, OrderNo: "WO11234560001",
			Title: "Admin review order", OrderType: 1,
			Status: StatusAdminReview, Version: 0,
		})
		sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
		uc := NewInspectionUsecase(insRepo, orderRepo, sm, nil)

		err := uc.AdminReviewFinalize(context.Background(), 1, 300, "scrap", "Scrapped by admin")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		order, _ := orderRepo.FindByID(context.Background(), 1)
		if order.Status != StatusClosed {
			t.Errorf("expected StatusClosed, got %d", order.Status)
		}

		insList, _, _ := insRepo.ListByOrderID(context.Background(), 1, 1, 20)
		if len(insList) != 1 {
			t.Fatalf("expected 1 inspection record, got %d", len(insList))
		}
		if insList[0].Result != InspectionResultScrap {
			t.Errorf("expected Result Scrap (%d), got %d", InspectionResultScrap, insList[0].Result)
		}
		if !insList[0].IsAdminIntervene {
			t.Error("expected IsAdminIntervene true")
		}
		if insList[0].Status != InspectionStatusAdmin {
			t.Errorf("expected Status Admin (%d), got %d", InspectionStatusAdmin, insList[0].Status)
		}
	})

	t.Run("concession - AdminReview to Completed", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		insRepo := newMockInspectionRepo()

		orderRepo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, OrderNo: "WO11234560001",
			Title: "Admin review order", OrderType: 1,
			Status: StatusAdminReview, Version: 0,
		})
		sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
		uc := NewInspectionUsecase(insRepo, orderRepo, sm, nil)

		err := uc.AdminReviewFinalize(context.Background(), 1, 300, "concession", "Conceded by admin")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		order, _ := orderRepo.FindByID(context.Background(), 1)
		if order.Status != StatusCompleted {
			t.Errorf("expected StatusCompleted, got %d", order.Status)
		}

		insList, _, _ := insRepo.ListByOrderID(context.Background(), 1, 1, 20)
		if len(insList) != 1 {
			t.Fatalf("expected 1 inspection record, got %d", len(insList))
		}
		if insList[0].Result != InspectionResultConcession {
			t.Errorf("expected Result Concession (%d), got %d", InspectionResultConcession, insList[0].Result)
		}
	})

	t.Run("invalid action", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		insRepo := newMockInspectionRepo()

		orderRepo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, Title: "Admin review order",
			Status: StatusAdminReview, Version: 0,
		})
		sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
		uc := NewInspectionUsecase(insRepo, orderRepo, sm, nil)

		err := uc.AdminReviewFinalize(context.Background(), 1, 300, "invalid", "")
		if err == nil {
			t.Fatal("expected error but got nil")
		}
		if !contains(err.Error(), "action must be 'scrap' or 'concession'") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("order not found", func(t *testing.T) {
		uc := NewInspectionUsecase(
			newMockInspectionRepo(),
			newMockOrderRepo(),
			NewStateMachine(newMockOrderRepo(), newMockStatusLogRepo(), newMockOutboxRepo()),
			nil,
		)
		err := uc.AdminReviewFinalize(context.Background(), 999, 300, "scrap", "")
		if err != ErrOrderNotFound {
			t.Errorf("expected ErrOrderNotFound, got %v", err)
		}
	})
}
