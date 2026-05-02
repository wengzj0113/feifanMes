package biz

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPoolUsecase_GetPoolOrders(t *testing.T) {
	t.Run("success with pagination defaults", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		grabRepo := newMockGrabRecordRepo()
		uc := NewPoolUsecase(orderRepo, grabRepo)

		// Create two Published orders and one non-Published order
		orderRepo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, Title: "Pool order 1", OrderType: 1,
			Status: StatusPublished, Version: 0,
		})
		orderRepo.createOrder(&WorkOrder{
			ID: 2, TenantID: 1, Title: "Pool order 2", OrderType: 2,
			Status: StatusPublished, Version: 0,
		})
		orderRepo.createOrder(&WorkOrder{
			ID: 3, TenantID: 1, Title: "Draft order", OrderType: 1,
			Status: StatusDraft, Version: 0,
		})

		// Test with page=0 (should default to 1) and pageSize=0 (should default to 20)
		orders, total, err := uc.GetPoolOrders(context.Background(), 1, nil, 0, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 2 {
			t.Errorf("expected 2 Published orders, got %d", total)
		}
		if len(orders) != 2 {
			t.Fatalf("expected 2 pool orders, got %d", len(orders))
		}

		// Verify all returned orders are Published
		for _, o := range orders {
			if o.Status != StatusPublished {
				t.Errorf("expected StatusPublished, got %d", o.Status)
			}
		}
	})

	t.Run("with order types filter", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		orderRepo.listFunc = func(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error) {
			if filter.OrderType == nil {
				t.Error("expected OrderType filter to be set")
			} else if *filter.OrderType != 2 {
				t.Errorf("expected OrderType 2, got %d", *filter.OrderType)
			}
			if filter.Status == nil || *filter.Status != StatusPublished {
				t.Errorf("expected Status filter to be StatusPublished")
			}
			return nil, 0, nil
		}
		grabRepo := newMockGrabRecordRepo()
		uc := NewPoolUsecase(orderRepo, grabRepo)

		uc.GetPoolOrders(context.Background(), 1, []int8{2, 3}, 1, 20)
	})

	t.Run("with grab deadline set", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		grabRepo := newMockGrabRecordRepo()
		uc := NewPoolUsecase(orderRepo, grabRepo)

		deadline := time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)
		orderRepo.createOrder(&WorkOrder{
			ID: 1, TenantID: 1, Title: "Deadline order", OrderType: 1,
			Status: StatusPublished, Version: 0,
			GrabDeadline: &deadline,
		})

		orders, _, err := uc.GetPoolOrders(context.Background(), 1, nil, 1, 20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(orders) == 0 {
			t.Fatal("expected at least 1 order")
		}
		if orders[0].GrabDeadlineUnix != deadline.Unix() {
			t.Errorf("expected GrabDeadlineUnix %d, got %d",
				deadline.Unix(), orders[0].GrabDeadlineUnix)
		}
	})

	t.Run("page defaults when below 1", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		orderRepo.listFunc = func(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error) {
			if page != 1 {
				t.Errorf("expected page default 1, got %d", page)
			}
			if pageSize != 20 {
				t.Errorf("expected pageSize default 20, got %d", pageSize)
			}
			return nil, 0, nil
		}
		uc := NewPoolUsecase(orderRepo, newMockGrabRecordRepo())
		uc.GetPoolOrders(context.Background(), 1, nil, 0, 200)
	})

	t.Run("pageSize defaults when exceeds 100", func(t *testing.T) {
		orderRepo := newMockOrderRepo()
		orderRepo.listFunc = func(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error) {
			if pageSize != 20 {
				t.Errorf("expected pageSize default 20, got %d", pageSize)
			}
			return nil, 0, nil
		}
		uc := NewPoolUsecase(orderRepo, newMockGrabRecordRepo())
		uc.GetPoolOrders(context.Background(), 1, nil, 1, 200)
	})
}

func TestPoolUsecase_RecycleTimeoutOrders(t *testing.T) {
	orderRepo := newMockOrderRepo()
	grabRepo := newMockGrabRecordRepo()
	uc := NewPoolUsecase(orderRepo, grabRepo)

	count, err := uc.RecycleTimeoutOrders(context.Background())
	if count != 0 {
		t.Errorf("expected count 0 for skeleton implementation, got %d", count)
	}
	if err != nil {
		t.Errorf("expected no error for updated implementation, got %v", err)
	}
}

// errNotImpl is used only for Is check; the implementation uses errors.New.
var errNotImpl = errors.New("not implemented")
