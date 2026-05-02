package biz

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewOutboxWorker(t *testing.T) {
	tests := []struct {
		name         string
		pollInterval time.Duration
		batchSize    int
		streamName   string
		wantInterval time.Duration
		wantBatch    int
		wantStream   string
	}{
		{
			name:         "defaults when all params are zero/empty",
			pollInterval: 0,
			batchSize:    0,
			streamName:   "",
			wantInterval: 5 * time.Second,
			wantBatch:    100,
			wantStream:   "work_order_events",
		},
		{
			name:         "negative poll interval defaults",
			pollInterval: -1,
			batchSize:    -5,
			streamName:   "",
			wantInterval: 5 * time.Second,
			wantBatch:    100,
			wantStream:   "work_order_events",
		},
		{
			name:         "custom values preserved",
			pollInterval: 10 * time.Second,
			batchSize:    50,
			streamName:   "custom_stream",
			wantInterval: 10 * time.Second,
			wantBatch:    50,
			wantStream:   "custom_stream",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			worker := NewOutboxWorker(
				newMockOutboxRepo(),
				newMockEventBus(),
				tt.pollInterval,
				tt.batchSize,
				tt.streamName,
			)
			if worker.pollInterval != tt.wantInterval {
				t.Errorf("expected pollInterval %v, got %v", tt.wantInterval, worker.pollInterval)
			}
			if worker.batchSize != tt.wantBatch {
				t.Errorf("expected batchSize %d, got %d", tt.wantBatch, worker.batchSize)
			}
			if worker.streamName != tt.wantStream {
				t.Errorf("expected streamName %s, got %s", tt.wantStream, worker.streamName)
			}
		})
	}
}

func TestOutboxWorker_processBatch(t *testing.T) {
	t.Run("success publish", func(t *testing.T) {
		outboxRepo := newMockOutboxRepo()
		eventBus := newMockEventBus()

		// Pre-populate pending items
		_ = outboxRepo.Insert(context.Background(), &OutboxItem{
			ID: 1, TenantID: 1, AggregateID: 1, AggregateType: "work_order",
			EventType: "publish", StreamName: "work_order_events",
			Payload: `{"order_id":1}`,
			Status:  OutboxStatusPending,
		})
		_ = outboxRepo.Insert(context.Background(), &OutboxItem{
			ID: 2, TenantID: 1, AggregateID: 2, AggregateType: "work_order",
			EventType: "complete", StreamName: "work_order_events",
			Payload: `{"order_id":2}`,
			Status:  OutboxStatusPending,
		})

		worker := NewOutboxWorker(outboxRepo, eventBus, 5*time.Second, 100, "work_order_events")
		worker.processBatch(context.Background())

		// Verify all items marked as published
		pending, _ := outboxRepo.FindPending(context.Background(), 10)
		if len(pending) != 0 {
			t.Errorf("expected 0 pending items after processing, got %d", len(pending))
		}

		// Verify event bus received both publications
		if len(eventBus.published) != 2 {
			t.Errorf("expected 2 published events, got %d", len(eventBus.published))
		}
	})

	t.Run("publish failure marks as failed", func(t *testing.T) {
		outboxRepo := newMockOutboxRepo()
		eventBus := newMockEventBus()

		// Make event bus fail
		eventBus.publishFunc = func(stream string, payload []byte) error {
			return errors.New("broker unavailable")
		}

		_ = outboxRepo.Insert(context.Background(), &OutboxItem{
			ID: 1, TenantID: 1, AggregateID: 1, AggregateType: "work_order",
			EventType: "publish", StreamName: "work_order_events",
			Payload: `{"order_id":1}`,
			Status:  OutboxStatusPending,
		})

		worker := NewOutboxWorker(outboxRepo, eventBus, 5*time.Second, 100, "work_order_events")
		worker.processBatch(context.Background())

		// Verify item is marked as failed
		foundFailed := false
		outboxRepo.mu.Lock()
		for _, item := range outboxRepo.items {
			if item.Status == OutboxStatusFailed {
				foundFailed = true
				break
			}
		}
		outboxRepo.mu.Unlock()
		if !foundFailed {
			t.Error("expected at least one item to be marked as failed")
		}
	})

	t.Run("no pending items - no-op", func(t *testing.T) {
		outboxRepo := newMockOutboxRepo()
		eventBus := newMockEventBus()

		// Override FindPending to return empty
		outboxRepo.findPendingFunc = func(ctx context.Context, limit int) ([]*OutboxItem, error) {
			return nil, nil
		}

		calledPublish := false
		eventBus.publishFunc = func(stream string, payload []byte) error {
			calledPublish = true
			return nil
		}

		worker := NewOutboxWorker(outboxRepo, eventBus, 5*time.Second, 100, "work_order_events")
		worker.processBatch(context.Background())

		if calledPublish {
			t.Error("expected no publish calls when there are no pending items")
		}
	})

	t.Run("partial failure - first fails, second succeeds", func(t *testing.T) {
		outboxRepo := newMockOutboxRepo()
		eventBus := newMockEventBus()

		publishCount := 0
		eventBus.publishFunc = func(stream string, payload []byte) error {
			publishCount++
			if publishCount == 1 {
				return errors.New("first publish fails")
			}
			return nil
		}

		_ = outboxRepo.Insert(context.Background(), &OutboxItem{
			ID: 1, AggregateType: "work_order", EventType: "publish",
			StreamName: "work_order_events", Payload: `{"order_id":1}`,
			Status: OutboxStatusPending,
		})
		_ = outboxRepo.Insert(context.Background(), &OutboxItem{
			ID: 2, AggregateType: "work_order", EventType: "complete",
			StreamName: "work_order_events", Payload: `{"order_id":2}`,
			Status: OutboxStatusPending,
		})

		worker := NewOutboxWorker(outboxRepo, eventBus, 5*time.Second, 100, "work_order_events")
		worker.processBatch(context.Background())

		outboxRepo.mu.Lock()
		var item1Status, item2Status string
		for _, item := range outboxRepo.items {
			if item.ID == 1 {
				item1Status = item.Status
			}
			if item.ID == 2 {
				item2Status = item.Status
			}
		}
		outboxRepo.mu.Unlock()

		if item1Status != OutboxStatusFailed {
			t.Errorf("expected item 1 to be %s, got %s", OutboxStatusFailed, item1Status)
		}
		if item2Status != OutboxStatusPublished {
			t.Errorf("expected item 2 to be %s, got %s", OutboxStatusPublished, item2Status)
		}
	})
}
