package biz

import (
	"context"
	"fmt"
	"time"
)

// Message represents a user notification message.
type Message struct {
	Id        int64
	TenantId  int64
	UserId    int64
	Title     string
	Content   string
	EventType string
	IsRead    int32
	CreatedAt time.Time
}

// MessageService handles message business logic.
type MessageService struct {
	repo       MessageRepo
	pushEngine *PushEngine
}

// NewMessageService creates a new MessageService.
func NewMessageService(repo MessageRepo, pushEngine *PushEngine) *MessageService {
	return &MessageService{repo: repo, pushEngine: pushEngine}
}

// Send sends a notification to specified users for a given event.
// It finds the template, renders it, and pushes through all available channels.
func (s *MessageService) Send(ctx context.Context, tenantId int64, eventType string, userIds []int64, params map[string]string) error {
	// Find template by event type
	tpl, err := s.pushEngine.templateRepo.FindByEventType(ctx, tenantId, eventType)
	if err != nil {
		return fmt.Errorf("find template for event %s: %w", eventType, err)
	}
	if tpl == nil {
		return fmt.Errorf("no template found for event type: %s", eventType)
	}

	// Render template
	title, content, err := tpl.Render(params)
	if err != nil {
		return fmt.Errorf("render template: %w", err)
	}

	// Push through engine
	return s.pushEngine.Push(ctx, tenantId, userIds, title, content, tpl.Channels)
}

// List lists messages for a user.
func (s *MessageService) List(ctx context.Context, userId, isRead int32, page, pageSize int32) ([]*Message, int32, error) {
	return s.repo.FindByUserId(ctx, userId, isRead, page, pageSize)
}

// MarkRead marks a single message as read.
func (s *MessageService) MarkRead(ctx context.Context, messageId, userId int64) error {
	return s.repo.MarkRead(ctx, messageId, userId)
}

// MarkAllRead marks all messages for a user as read.
func (s *MessageService) MarkAllRead(ctx context.Context, userId int64) error {
	return s.repo.MarkAllRead(ctx, userId)
}

// GetUnreadCount returns the number of unread messages for a user.
func (s *MessageService) GetUnreadCount(ctx context.Context, userId int64) (int32, error) {
	return s.repo.GetUnreadCount(ctx, userId)
}
