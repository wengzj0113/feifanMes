package biz

import "context"

// TemplateRepo defines the repository interface for message templates.
type TemplateRepo interface {
	Create(ctx context.Context, t *Template) error
	Update(ctx context.Context, t *Template) error
	FindByCode(ctx context.Context, tenantId int64, code string) (*Template, error)
	FindByEventType(ctx context.Context, tenantId int64, eventType string) (*Template, error)
	List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Template, int32, error)
}

// MessageRepo defines the repository interface for messages.
type MessageRepo interface {
	Create(ctx context.Context, msgs []*Message) error
	FindByUserId(ctx context.Context, userId, isRead int32, page, pageSize int32) ([]*Message, int32, error)
	MarkRead(ctx context.Context, messageId, userId int64) error
	MarkAllRead(ctx context.Context, userId int64) error
	GetUnreadCount(ctx context.Context, userId int64) (int32, error)
}

// PushChannelRepo defines the repository interface for push channel configs.
type PushChannelRepo interface {
	GetByTenant(ctx context.Context, tenantId int64) ([]*PushChannel, error)
	Update(ctx context.Context, c *PushChannel) error
}

// UserPreferenceRepo defines the repository interface for user preferences.
type UserPreferenceRepo interface {
	Get(ctx context.Context, userId, tenantId int64) ([]*UserPreference, error)
	Update(ctx context.Context, prefs []*UserPreference) error
}
