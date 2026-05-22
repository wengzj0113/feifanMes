package biz

import (
	"context"
	"testing"
)

// TestPRDWorkOrderLifecycle runs the PRD happy path (质检门控主线):
// draft(1) → published(2) → claimed(3) → in_progress(4) → completed(5) → closed(7).
//
// HTTP 映射（order-center 直连路径；经网关时参见 api-gateway PathRewrite）:
//   - 创建草稿     POST /api/v1/order/orders  （网关: /api/v1/work-orders 或 /api/v1/orders）
//   - 发布到池     POST /api/v1/order/orders/{id}/transition  body: target_status=2, operator_id, tenant_id
//   - 抢单         POST /api/v1/order/orders/{id}/grab       body: employee_id, tenant_id
//   - 扫码开工     POST /api/v1/order/orders/{id}/start      body: operator_id, tenant_id
//   - 报工完成     POST /api/v1/order/orders/{id}/report     body: operator_id, tenant_id, completed_qty
//   - 质检通过     POST /api/v1/order/inspections/{orderId}/qc-pass  body: inspector_id, remark
//     （网关前缀常为 /api/v1/inspections/...）
//
// 另：POST /api/v1/order/scan/{code}/start 会将 published 工单「抢单+开工」合并为一步，与本测试「先 grab 再 start」的 PRD 顺序不同。
func TestPRDWorkOrderLifecycle(t *testing.T) {
	ctx := context.Background()

	orderRepo := newMockOrderRepo()
	statusLogRepo := newMockStatusLogRepo()
	outboxRepo := newMockOutboxRepo()
	grabRepo := newMockGrabRecordRepo()

	sm := NewStateMachine(orderRepo, statusLogRepo, outboxRepo)
	workSvc := NewWorkOrderService(orderRepo, sm)
	grabSvc := NewGrabUsecase(orderRepo, grabRepo, sm)
	reportSvc := NewReportUsecase(orderRepo, sm)
	inspectionSvc := NewInspectionUsecase(newMockInspectionRepo(), orderRepo, sm, nil)

	const (
		tenantID       int64 = 1
		plannerID      int64 = 10
		employeeID     int64 = 100
		inspectorID    int64 = 200
	)

	order := &WorkOrder{
		TenantID:          tenantID,
		OrderType:         1,
		Title:             "PRD lifecycle order",
		Description:       "biz integration test",
		Priority:          5,
		ApprovedHours:     8,
		PlanStart:         "2026-05-01",
		PlanEnd:           "2026-05-10",
		PlanQty:           10,
		RequireInspection: true,
		CreatedBy:         plannerID,
	}

	if err := workSvc.Create(ctx, order); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if order.Status != StatusDraft {
		t.Fatalf("after Create: status=%d want draft(1)", order.Status)
	}
	orderID := order.ID

	if err := workSvc.Transition(ctx, orderID, plannerID, tenantID, StatusPublished, "publish"); err != nil {
		t.Fatalf("Transition publish: %v", err)
	}

	if err := grabSvc.Grab(ctx, orderID, employeeID, tenantID); err != nil {
		t.Fatalf("Grab: %v", err)
	}

	if err := workSvc.Transition(ctx, orderID, employeeID, tenantID, StatusInProgress, "start"); err != nil {
		t.Fatalf("Transition start: %v", err)
	}

	if err := reportSvc.ReportComplete(ctx, orderID, employeeID, tenantID, 10); err != nil {
		t.Fatalf("ReportComplete: %v", err)
	}

	if err := inspectionSvc.QCPass(ctx, orderID, inspectorID, "PRD lifecycle QC"); err != nil {
		t.Fatalf("QCPass: %v", err)
	}

	final, err := workSvc.Get(ctx, orderID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if final.Status != StatusClosed {
		t.Errorf("final status=%d want closed(7)", final.Status)
	}
	if final.AssigneeID != employeeID {
		t.Errorf("AssigneeID=%d want %d (executor after grab)", final.AssigneeID, employeeID)
	}

	logs, err := workSvc.GetStatusLogs(ctx, orderID)
	if err != nil {
		t.Fatalf("GetStatusLogs: %v", err)
	}
	if len(logs) != 5 {
		t.Fatalf("status logs: got %d want 5 (publish, grab, start, report_complete, qc_pass)", len(logs))
	}

	wantChain := []struct {
		from, to OrderStatus
		remark   string
	}{
		{StatusDraft, StatusPublished, EventPublish},
		{StatusPublished, StatusClaimed, EventGrab},
		{StatusClaimed, StatusInProgress, EventStart},
		{StatusInProgress, StatusCompleted, EventReportComplete},
		{StatusCompleted, StatusClosed, EventQCPass},
	}
	for i, w := range wantChain {
		g := logs[i]
		if g.FromStatus != w.from || g.ToStatus != w.to {
			t.Errorf("log[%d]: (%d->%d) want (%d->%d)", i, g.FromStatus, g.ToStatus, w.from, w.to)
		}
		if g.Remark != w.remark {
			t.Errorf("log[%d].Remark=%q want %q", i, g.Remark, w.remark)
		}
	}
}
