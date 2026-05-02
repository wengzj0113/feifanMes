package biz

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// helper to create a MessageService with full PushEngine for Send tests.
func newMessageServiceWithEngine(t *testing.T, msgRepo MessageRepo, tplRepo TemplateRepo, chRepo PushChannelRepo, prefRepo UserPreferenceRepo, senders map[string]Sender) *MessageService {
	t.Helper()
	if senders == nil {
		senders = map[string]Sender{}
	}
	engine := NewPushEngine(tplRepo, msgRepo, chRepo, prefRepo, senders)
	return NewMessageService(msgRepo, engine)
}

func TestMessageServiceSend(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var createdMsgs []*Message

		tplRepo := &mockTemplateRepo{
			findByEventTypeFn: func(_ context.Context, tenantId int64, eventType string) (*Template, error) {
				return &Template{
					TitleTpl:   "Hello {{.name}}",
					ContentTpl: "Welcome, {{.name}}!",
					Channels:   []string{"internal"},
				}, nil
			},
		}
		msgRepo := &mockMessageRepo{
			createFn: func(_ context.Context, msgs []*Message) error {
				createdMsgs = msgs
				return nil
			},
		}
		senders := map[string]Sender{
			"internal": &mockSender{
				sendFn: func(tenantId int64, userIds []int64, title, content string) error {
					return msgRepo.Create(context.Background(), []*Message{
						{TenantId: tenantId, UserId: 100, Title: title, Content: content},
						{TenantId: tenantId, UserId: 101, Title: title, Content: content},
					})
				},
			},
		}

		svc := newMessageServiceWithEngine(t, msgRepo, tplRepo, nil, nil, senders)
		err := svc.Send(context.Background(), 1, "test_event", []int64{100, 101}, map[string]string{"name": "Alice"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(createdMsgs) != 2 {
			t.Fatalf("expected 2 messages, got %d", len(createdMsgs))
		}
	})

	t.Run("no template found for event type", func(t *testing.T) {
		tplRepo := &mockTemplateRepo{
			findByEventTypeFn: func(_ context.Context, _ int64, _ string) (*Template, error) {
				return nil, nil
			},
		}
		svc := newMessageServiceWithEngine(t, nil, tplRepo, nil, nil, nil)
		err := svc.Send(context.Background(), 1, "unknown", []int64{100}, nil)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("template repo error", func(t *testing.T) {
		tplRepo := &mockTemplateRepo{
			findByEventTypeFn: func(_ context.Context, _ int64, _ string) (*Template, error) {
				return nil, errors.New("db connection failed")
			},
		}
		svc := newMessageServiceWithEngine(t, nil, tplRepo, nil, nil, nil)
		err := svc.Send(context.Background(), 1, "test_event", []int64{100}, nil)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("template render error", func(t *testing.T) {
		tplRepo := &mockTemplateRepo{
			findByEventTypeFn: func(_ context.Context, _ int64, _ string) (*Template, error) {
				return &Template{
					TitleTpl:   "Hello {{.name}", // invalid template syntax
					ContentTpl: "Content",
					Channels:   []string{"internal"},
				}, nil
			},
		}
		svc := newMessageServiceWithEngine(t, nil, tplRepo, nil, nil, nil)
		err := svc.Send(context.Background(), 1, "test_event", []int64{100}, map[string]string{"name": "Alice"})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestMessageServiceList(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name          string
		wantMessages  []*Message
		wantTotal     int32
		wantErr       bool
	}{
		{
			name: "success",
			wantMessages: []*Message{
				{Id: 1, UserId: 100, Title: "Test", Content: "Content", IsRead: 0, CreatedAt: now},
				{Id: 2, UserId: 100, Title: "Test 2", Content: "Content 2", IsRead: 1, CreatedAt: now},
			},
			wantTotal: 2,
		},
		{
			name:         "empty list",
			wantMessages: []*Message{},
			wantTotal:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgRepo := &mockMessageRepo{
				findByUserIdFn: func(_ context.Context, userId, isRead, page, pageSize int32) ([]*Message, int32, error) {
					return tt.wantMessages, tt.wantTotal, nil
				},
			}
			svc := NewMessageService(msgRepo, nil)
			got, total, err := svc.List(context.Background(), 100, 0, 1, 20)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tt.wantTotal {
				t.Errorf("total: got %d, want %d", total, tt.wantTotal)
			}
			if len(got) != len(tt.wantMessages) {
				t.Fatalf("messages len: got %d, want %d", len(got), len(tt.wantMessages))
			}
			for i := range got {
				if got[i].Id != tt.wantMessages[i].Id {
					t.Errorf("messages[%d].Id: got %d, want %d", i, got[i].Id, tt.wantMessages[i].Id)
				}
			}
		})
	}
}

func TestMessageServiceMarkRead(t *testing.T) {
	tests := []struct {
		name      string
		messageId int64
		userId    int64
		wantErr   bool
	}{
		{name: "success", messageId: 1, userId: 100},
		{name: "mark non-existent", messageId: 999, userId: 100, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgRepo := &mockMessageRepo{
				markReadFn: func(_ context.Context, messageId, userId int64) error {
					if tt.wantErr {
						return fmt.Errorf("message %d not found for user %d", messageId, userId)
					}
					return nil
				},
			}
			svc := NewMessageService(msgRepo, nil)
			err := svc.MarkRead(context.Background(), tt.messageId, tt.userId)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestMessageServiceMarkAllRead(t *testing.T) {
	tests := []struct {
		name    string
		userId  int64
		wantErr bool
	}{
		{name: "success", userId: 100},
		{name: "user with no messages", userId: 999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgRepo := &mockMessageRepo{
				markAllReadFn: func(_ context.Context, userId int64) error {
					if tt.wantErr {
						return fmt.Errorf("mark all read failed for user %d", userId)
					}
					return nil
				},
			}
			svc := NewMessageService(msgRepo, nil)
			err := svc.MarkAllRead(context.Background(), tt.userId)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestMessageServiceGetUnreadCount(t *testing.T) {
	tests := []struct {
		name    string
		userId  int64
		want    int32
		wantErr bool
	}{
		{name: "has unread", userId: 100, want: 5},
		{name: "zero unread", userId: 101, want: 0},
		{name: "repo error", userId: 999, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgRepo := &mockMessageRepo{
				getUnreadCountFn: func(_ context.Context, userId int64) (int32, error) {
					if tt.wantErr {
						return 0, fmt.Errorf("db error for user %d", userId)
					}
					return tt.want, nil
				},
			}
			svc := NewMessageService(msgRepo, nil)
			got, err := svc.GetUnreadCount(context.Background(), tt.userId)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("unread count: got %d, want %d", got, tt.want)
			}
		})
	}
}
