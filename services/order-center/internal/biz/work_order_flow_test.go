package biz

import (
	"context"
	"testing"
)

// TestCreatePublishPoolChain verifies the full chain:
// Create (status=draft) → Publish (status=published) → Pool query returns the order.
func TestCreatePublishPoolChain(t *testing.T) {
	ctx := context.Background()
	orderRepo := newMockOrderRepo()
	statusLogRepo := newMockStatusLogRepo()
	outboxRepo := newMockOutboxRepo()

	sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
	workSvc := NewWorkOrderService(orderRepo, sm)
	poolUC := NewPoolUsecase(orderRepo, newMockGrabRecordRepo())

	const tenantID int64 = 1

	// Step 1: Create
	order := &WorkOrder{
		TenantID:  tenantID,
		OrderType: 1,
		Title:     "Flow Test Order",
		Priority:  5,
		PlanStart: "2026-05-01",
		PlanEnd:   "2026-05-10",
		PlanQty:   10,
		CreatedBy: 10,
	}
	if err := workSvc.Create(ctx, order); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if order.Status != StatusDraft {
		t.Fatalf("after Create: status=%d want draft(1)", order.Status)
	}
	t.Logf("Step 1 PASS: created order %d, status=draft(1)", order.ID)

	// Step 2: Pool should NOT contain the draft order
	poolOrders, total, err := poolUC.GetPoolOrders(ctx, tenantID, nil, 1, 20)
	if err != nil {
		t.Fatalf("Pool query: %v", err)
	}
	if total != 0 {
		t.Errorf("Pool before publish: total=%d want 0", total)
	}
	if len(poolOrders) != 0 {
		t.Errorf("Pool before publish: got %d orders, want 0", len(poolOrders))
	}
	t.Log("Step 2 PASS: draft order NOT in pool (correct)")

	// Step 3: Publish (draft → published)
	if err := workSvc.Transition(ctx, order.ID, 10, tenantID, StatusPublished, "publish"); err != nil {
		t.Fatalf("Transition publish: %v", err)
	}

	// Verify status changed
	published, err := workSvc.Get(ctx, order.ID)
	if err != nil {
		t.Fatalf("Get after publish: %v", err)
	}
	if published.Status != StatusPublished {
		t.Errorf("after Publish: status=%d want published(2)", published.Status)
	}
	t.Logf("Step 3 PASS: order %d published, status=published(2)", order.ID)

	// Step 4: Pool should now contain the published order
	poolOrders, total, err = poolUC.GetPoolOrders(ctx, tenantID, nil, 1, 20)
	if err != nil {
		t.Fatalf("Pool query after publish: %v", err)
	}
	if total != 1 {
		t.Errorf("Pool after publish: total=%d want 1", total)
	}
	if len(poolOrders) != 1 {
		t.Fatalf("Pool after publish: got %d orders, want 1", len(poolOrders))
	}
	if poolOrders[0].ID != order.ID {
		t.Errorf("Pool: got order %d, want %d", poolOrders[0].ID, order.ID)
	}
	if poolOrders[0].Status != StatusPublished {
		t.Errorf("Pool order status=%d want published(2)", poolOrders[0].Status)
	}
	t.Logf("Step 4 PASS: order %d found in pool", order.ID)
}

// TestCreatePublishPoolChain_WithInspectionRequired verifies chain with require_inspection=true.
func TestCreatePublishPoolChain_WithInspectionRequired(t *testing.T) {
	ctx := context.Background()
	orderRepo := newMockOrderRepo()
	sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
	workSvc := NewWorkOrderService(orderRepo, sm)
	poolUC := NewPoolUsecase(orderRepo, newMockGrabRecordRepo())

	order := &WorkOrder{
		TenantID:          1,
		OrderType:         2,
		Title:             "Inspection Required Order",
		Priority:          8,
		PlanStart:         "2026-05-01",
		PlanEnd:           "2026-05-10",
		RequireInspection: true,
		CreatedBy:         10,
	}
	if err := workSvc.Create(ctx, order); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := workSvc.Transition(ctx, order.ID, 10, 1, StatusPublished, "publish"); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	poolOrders, total, err := poolUC.GetPoolOrders(ctx, 1, nil, 1, 20)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	if total != 1 || len(poolOrders) != 1 {
		t.Fatalf("Pool: total=%d len=%d, want 1", total, len(poolOrders))
	}
	if poolOrders[0].RequireInspection != true {
		t.Error("Pool order should have RequireInspection=true")
	}
	t.Log("PASS: inspection-required order in pool")
}

// TestCreatePublishPoolChain_MultipleOrders verifies multiple orders in pool.
func TestCreatePublishPoolChain_MultipleOrders(t *testing.T) {
	ctx := context.Background()
	orderRepo := newMockOrderRepo()
	sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
	workSvc := NewWorkOrderService(orderRepo, sm)
	poolUC := NewPoolUsecase(orderRepo, newMockGrabRecordRepo())

	for i := 1; i <= 3; i++ {
		order := &WorkOrder{
			TenantID:  1,
			OrderType: 1,
			Title:     "Order " + string(rune('A'+i-1)),
			PlanStart: "2026-05-01",
			PlanEnd:   "2026-05-10",
			CreatedBy: 10,
		}
		if err := workSvc.Create(ctx, order); err != nil {
			t.Fatalf("Create order %d: %v", i, err)
		}
		if err := workSvc.Transition(ctx, order.ID, 10, 1, StatusPublished, "publish"); err != nil {
			t.Fatalf("Publish order %d: %v", i, err)
		}
	}

	poolOrders, total, err := poolUC.GetPoolOrders(ctx, 1, nil, 1, 20)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	if total != 3 {
		t.Errorf("Pool total=%d want 3", total)
	}
	if len(poolOrders) != 3 {
		t.Errorf("Pool len=%d want 3", len(poolOrders))
	}
	t.Logf("PASS: %d orders in pool", len(poolOrders))
}

// TestCreatePublishPoolChain_DraftNotInPool verifies draft orders are excluded.
func TestCreatePublishPoolChain_DraftNotInPool(t *testing.T) {
	ctx := context.Background()
	orderRepo := newMockOrderRepo()
	sm := NewStateMachine(orderRepo, newMockStatusLogRepo(), newMockOutboxRepo())
	workSvc := NewWorkOrderService(orderRepo, sm)
	poolUC := NewPoolUsecase(orderRepo, newMockGrabRecordRepo())

	// Create 3 drafts, publish only 1
	for i := 1; i <= 3; i++ {
		order := &WorkOrder{
			TenantID:  1,
			OrderType: 1,
			Title:     "Draft " + string(rune('A'+i-1)),
			PlanStart: "2026-05-01",
			PlanEnd:   "2026-05-10",
			CreatedBy: 10,
		}
		if err := workSvc.Create(ctx, order); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if i == 2 {
			workSvc.Transition(ctx, order.ID, 10, 1, StatusPublished, "publish")
		}
	}

	poolOrders, total, _ := poolUC.GetPoolOrders(ctx, 1, nil, 1, 20)
	if total != 1 {
		t.Errorf("Pool total=%d want 1 (only published)", total)
	}
	if len(poolOrders) != 1 {
		t.Errorf("Pool len=%d want 1", len(poolOrders))
	}
	t.Log("PASS: only published order in pool, drafts excluded")
}
