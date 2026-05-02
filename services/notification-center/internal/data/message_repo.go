package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/notification-center/internal/biz"

	)

// messageModel is the database model for user messages.
type messageModel struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantId  int64     `gorm:"column:tenant_id;not null;index"`
	UserId    int64     `gorm:"column:user_id;not null;index"`
	Title     string    `gorm:"column:title;type:varchar(256);not null"`
	Content   string    `gorm:"column:content;type:text;not null"`
	EventType string    `gorm:"column:event_type;type:varchar(64);index"`
	IsRead    int32     `gorm:"column:is_read;default:0;index"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (messageModel) TableName() string {
	return "notification_message"
}

func toMessageModel(m *biz.Message) *messageModel {
	return &messageModel{
		ID:        m.Id,
		TenantId:  m.TenantId,
		UserId:    m.UserId,
		Title:     m.Title,
		Content:   m.Content,
		EventType: m.EventType,
		IsRead:    m.IsRead,
		CreatedAt: m.CreatedAt,
	}
}

func toBizMessage(m *messageModel) *biz.Message {
	return &biz.Message{
		Id:        m.ID,
		TenantId:  m.TenantId,
		UserId:    m.UserId,
		Title:     m.Title,
		Content:   m.Content,
		EventType: m.EventType,
		IsRead:    m.IsRead,
		CreatedAt: m.CreatedAt,
	}
}

// messageRepo implements biz.MessageRepo.
type messageRepo struct {
	data *Data
}

// NewMessageRepo creates a new MessageRepo.
func NewMessageRepo(data *Data) biz.MessageRepo {
	return &messageRepo{data: data}
}

func (r *messageRepo) Create(ctx context.Context, msgs []*biz.Message) error {
	models := make([]*messageModel, 0, len(msgs))
	for _, m := range msgs {
		models = append(models, toMessageModel(m))
	}
	return r.data.DB.WithContext(ctx).Create(models).Error
}

func (r *messageRepo) FindByUserId(ctx context.Context, userId, isRead int32, page, pageSize int32) ([]*biz.Message, int32, error) {
	var total int64
	query := r.data.DB.WithContext(ctx).Model(&messageModel{}).Where("user_id = ?", userId)
	if isRead >= 0 {
		query = query.Where("is_read = ?", isRead)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count messages: %w", err)
	}

	offset := int((page - 1) * pageSize)
	var models []messageModel
	if err := query.Offset(offset).Limit(int(pageSize)).Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("list messages: %w", err)
	}

	messages := make([]*biz.Message, 0, len(models))
	for i := range models {
		messages = append(messages, toBizMessage(&models[i]))
	}
	return messages, int32(total), nil
}

func (r *messageRepo) MarkRead(ctx context.Context, messageId, userId int64) error {
	return r.data.DB.WithContext(ctx).Model(&messageModel{}).
		Where("id = ? AND user_id = ?", messageId, userId).
		Update("is_read", 1).Error
}

func (r *messageRepo) MarkAllRead(ctx context.Context, userId int64) error {
	return r.data.DB.WithContext(ctx).Model(&messageModel{}).
		Where("user_id = ? AND is_read = 0", userId).
		Update("is_read", 1).Error
}

func (r *messageRepo) GetUnreadCount(ctx context.Context, userId int64) (int32, error) {
	var count int64
	if err := r.data.DB.WithContext(ctx).Model(&messageModel{}).
		Where("user_id = ? AND is_read = 0", userId).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return int32(count), nil
}
