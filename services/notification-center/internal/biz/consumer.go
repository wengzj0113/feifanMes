package biz

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// EventEnvelope mirrors the JSON envelope produced by order-center's outbox worker.
type EventEnvelope struct {
	EventType     string          `json:"event_type"`
	TenantID      int64           `json:"tenant_id"`
	AggregateID   int64           `json:"aggregate_id"`
	AggregateType string          `json:"aggregate_type"`
	Data          json.RawMessage `json:"data"`
}

// StreamConsumer reads work-order events from a Redis Stream consumer group
// and dispatches them to the PushEngine using templates resolved by event_type.
type StreamConsumer struct {
	rdb          *redis.Client
	templateRepo TemplateRepo
	pushEngine   *PushEngine
	stream       string
	group        string
	consumer     string
	blockTimeout time.Duration
	batchSize    int64
}

// NewStreamConsumer creates a Redis Streams consumer.
func NewStreamConsumer(
	rdb *redis.Client,
	templateRepo TemplateRepo,
	pushEngine *PushEngine,
	stream, group, consumer string,
) *StreamConsumer {
	if stream == "" {
		stream = "work_order_events"
	}
	if group == "" {
		group = "notification-center"
	}
	if consumer == "" {
		consumer = "notification-center-1"
	}
	return &StreamConsumer{
		rdb:          rdb,
		templateRepo: templateRepo,
		pushEngine:   pushEngine,
		stream:       stream,
		group:        group,
		consumer:     consumer,
		blockTimeout: 5 * time.Second,
		batchSize:    16,
	}
}

// Start blocks reading from the stream until ctx is cancelled.
func (c *StreamConsumer) Start(ctx context.Context) {
	if c.rdb == nil {
		log.Println("stream consumer: redis client not configured, exiting")
		return
	}

	if err := c.ensureGroup(ctx); err != nil {
		log.Printf("stream consumer: ensure group failed: %v", err)
		return
	}

	log.Printf("stream consumer started: stream=%s group=%s consumer=%s", c.stream, c.group, c.consumer)

	for {
		select {
		case <-ctx.Done():
			log.Println("stream consumer stopped: context cancelled")
			return
		default:
		}

		streams, err := c.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    c.group,
			Consumer: c.consumer,
			Streams:  []string{c.stream, ">"},
			Count:    c.batchSize,
			Block:    c.blockTimeout,
		}).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) || errors.Is(err, context.Canceled) {
				continue
			}
			log.Printf("stream consumer: XReadGroup error: %v", err)
			time.Sleep(time.Second)
			continue
		}

		for _, s := range streams {
			for _, msg := range s.Messages {
				c.handle(ctx, msg)
			}
		}
	}
}

// ensureGroup creates the consumer group if it does not exist.
func (c *StreamConsumer) ensureGroup(ctx context.Context) error {
	err := c.rdb.XGroupCreateMkStream(ctx, c.stream, c.group, "$").Err()
	if err == nil {
		return nil
	}
	// BUSYGROUP means the group already exists -- safe to ignore.
	if err.Error() == "BUSYGROUP Consumer Group name already exists" {
		return nil
	}
	return err
}

// handle decodes one stream message and dispatches it via the push engine.
func (c *StreamConsumer) handle(ctx context.Context, msg redis.XMessage) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("stream consumer: panic handling msg %s: %v", msg.ID, r)
		}
	}()

	rawPayload, ok := msg.Values["payload"].(string)
	if !ok || rawPayload == "" {
		log.Printf("stream consumer: msg %s missing payload field", msg.ID)
		c.ack(ctx, msg.ID)
		return
	}

	var env EventEnvelope
	if err := json.Unmarshal([]byte(rawPayload), &env); err != nil {
		log.Printf("stream consumer: msg %s decode error: %v", msg.ID, err)
		c.ack(ctx, msg.ID)
		return
	}

	if env.EventType == "" {
		log.Printf("stream consumer: msg %s has empty event_type, skipping", msg.ID)
		c.ack(ctx, msg.ID)
		return
	}

	tpl, err := c.templateRepo.FindByEventType(ctx, env.TenantID, env.EventType)
	if err != nil || tpl == nil {
		log.Printf("stream consumer: msg %s no template for event=%s tenant=%d (err=%v)",
			msg.ID, env.EventType, env.TenantID, err)
		c.ack(ctx, msg.ID)
		return
	}

	params := flatten(env.Data)
	title, content, err := tpl.Render(params)
	if err != nil {
		log.Printf("stream consumer: msg %s render error: %v", msg.ID, err)
		c.ack(ctx, msg.ID)
		return
	}

	recipients := resolveRecipients(env, params)
	if len(recipients) == 0 {
		log.Printf("stream consumer: msg %s no recipients for event=%s", msg.ID, env.EventType)
		c.ack(ctx, msg.ID)
		return
	}

	channels := tpl.Channels
	if len(channels) == 0 {
		channels = []string{"internal"}
	}

	if err := c.pushEngine.Push(ctx, env.TenantID, recipients, title, content, channels); err != nil {
		log.Printf("stream consumer: msg %s push error: %v", msg.ID, err)
		// Don't ack on push error so the message can be retried via XPENDING.
		return
	}

	c.ack(ctx, msg.ID)
}

func (c *StreamConsumer) ack(ctx context.Context, id string) {
	if err := c.rdb.XAck(ctx, c.stream, c.group, id).Err(); err != nil {
		log.Printf("stream consumer: XAck error for %s: %v", id, err)
	}
}

// flatten converts a JSON object to a flat map[string]string for template rendering.
// Numeric values are formatted with %v so templates can reference them as strings.
func flatten(raw json.RawMessage) map[string]string {
	out := make(map[string]string)
	if len(raw) == 0 {
		return out
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return out
	}
	for k, v := range obj {
		switch val := v.(type) {
		case string:
			out[k] = val
		case nil:
			out[k] = ""
		default:
			b, _ := json.Marshal(val)
			out[k] = string(b)
		}
	}
	return out
}

// resolveRecipients picks user IDs to notify based on the event payload.
// First-iteration policy: notify the operator if present; richer routing
// (assignee, supervisor, role-based) belongs in a downstream rule engine.
func resolveRecipients(env EventEnvelope, params map[string]string) []int64 {
	var recipients []int64
	if v, ok := params["operator_id"]; ok && v != "" && v != "0" {
		var id int64
		if _, err := json.Number(v).Int64(); err == nil {
			_ = json.Unmarshal([]byte(v), &id)
			if id > 0 {
				recipients = append(recipients, id)
			}
		}
	}
	return recipients
}
