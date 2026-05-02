package biz

import (
	"context"
	"encoding/json"
	"log"
	"time"
)

// OutboxWorker polls the outbox table for pending events and publishes them
// to a message broker via EventBus. It uses a ticker-based polling loop
// with configurable interval and batch size.
type OutboxWorker struct {
	outboxRepo OutboxRepo
	eventBus   EventBus
	pollInterval time.Duration
	batchSize    int
	streamName   string
}

// NewOutboxWorker creates a new OutboxWorker.
func NewOutboxWorker(outboxRepo OutboxRepo, eventBus EventBus, pollInterval time.Duration, batchSize int, streamName string) *OutboxWorker {
	if pollInterval <= 0 {
		pollInterval = 5 * time.Second
	}
	if batchSize <= 0 {
		batchSize = 100
	}
	if streamName == "" {
		streamName = "work_order_events"
	}
	return &OutboxWorker{
		outboxRepo:   outboxRepo,
		eventBus:     eventBus,
		pollInterval: pollInterval,
		batchSize:    batchSize,
		streamName:   streamName,
	}
}

// Start begins the outbox polling loop in the current goroutine.
// It blocks until the context is cancelled. Call this in a goroutine.
func (w *OutboxWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	log.Printf("outbox worker started: interval=%v batch=%d stream=%s", w.pollInterval, w.batchSize, w.streamName)

	for {
		select {
		case <-ctx.Done():
			log.Println("outbox worker stopped: context cancelled")
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

// processBatch fetches pending outbox items and publishes them.
func (w *OutboxWorker) processBatch(ctx context.Context) {
	items, err := w.outboxRepo.FindPending(ctx, w.batchSize)
	if err != nil {
		log.Printf("outbox worker: failed to fetch pending items: %v", err)
		return
	}

	for _, item := range items {
		payload, err := json.RawMessage(item.Payload).MarshalJSON()
		if err != nil {
			payload = []byte(item.Payload)
		}

		if err := w.eventBus.Publish(item.StreamName, payload); err != nil {
			log.Printf("outbox worker: failed to publish item %d: %v", item.ID, err)
			if err := w.outboxRepo.MarkFailed(ctx, item.ID); err != nil {
				log.Printf("outbox worker: failed to mark item %d as failed: %v", item.ID, err)
			}
			continue
		}

		if err := w.outboxRepo.MarkPublished(ctx, item.ID); err != nil {
			log.Printf("outbox worker: failed to mark item %d as published: %v", item.ID, err)
		}
	}
}
