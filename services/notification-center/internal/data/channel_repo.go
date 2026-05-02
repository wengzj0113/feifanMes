package data

import (
	"context"
	"encoding/json"
	"fmt"

	"feifanMES/services/notification-center/internal/biz"

	"gorm.io/gorm"
)

// pushChannelModel is the database model for push channel configurations.
type pushChannelModel struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	ChannelCode string `gorm:"column:channel_code;type:varchar(32);not null;uniqueIndex:idx_tenant_channel"`
	ChannelName string `gorm:"column:channel_name;type:varchar(64);not null"`
	ConfigJSON  string `gorm:"column:config;type:json"`
	Enabled     bool   `gorm:"column:enabled;default:true"`
	TenantId    int64  `gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_channel"`
}

func (pushChannelModel) TableName() string {
	return "push_channel_config"
}

func toPushChannelModel(c *biz.PushChannel) *pushChannelModel {
	cfgJSON, _ := json.Marshal(c.Config)
	return &pushChannelModel{
		ID:          0,
		ChannelCode: c.ChannelCode,
		ChannelName: c.ChannelName,
		ConfigJSON:  string(cfgJSON),
		Enabled:     c.Enabled,
		TenantId:    c.TenantId,
	}
}

func toBizPushChannel(m *pushChannelModel) *biz.PushChannel {
	var cfg map[string]interface{}
	_ = json.Unmarshal([]byte(m.ConfigJSON), &cfg)
	return &biz.PushChannel{
		ChannelCode: m.ChannelCode,
		ChannelName: m.ChannelName,
		Config:      cfg,
		Enabled:     m.Enabled,
		TenantId:    m.TenantId,
	}
}

// pushChannelRepo implements biz.PushChannelRepo.
type pushChannelRepo struct {
	data *Data
}

// NewPushChannelRepo creates a new PushChannelRepo.
func NewPushChannelRepo(data *Data) biz.PushChannelRepo {
	return &pushChannelRepo{data: data}
}

func (r *pushChannelRepo) GetByTenant(ctx context.Context, tenantId int64) ([]*biz.PushChannel, error) {
	var models []pushChannelModel
	if err := r.data.DB.WithContext(ctx).Where("tenant_id = ?", tenantId).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("get channels by tenant: %w", err)
	}
	channels := make([]*biz.PushChannel, 0, len(models))
	for i := range models {
		channels = append(channels, toBizPushChannel(&models[i]))
	}
	return channels, nil
}

func (r *pushChannelRepo) Update(ctx context.Context, c *biz.PushChannel) error {
	m := toPushChannelModel(c)
	return r.data.DB.WithContext(ctx).Model(&pushChannelModel{}).
		Where("channel_code = ? AND tenant_id = ?", c.ChannelCode, c.TenantId).
		Updates(map[string]interface{}{
			"channel_name": m.ChannelName,
			"config":       m.ConfigJSON,
			"enabled":      m.Enabled,
		}).Error
}

// userPreferenceModel is the database model for user notification preferences.
type userPreferenceModel struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	UserId    int64  `gorm:"column:user_id;not null;uniqueIndex:idx_user_event"`
	TenantId  int64  `gorm:"column:tenant_id;not null"`
	EventType string `gorm:"column:event_type;type:varchar(64);not null;uniqueIndex:idx_user_event"`
	Channels  string `gorm:"column:channels;type:text"`
	Enabled   bool   `gorm:"column:enabled;default:true"`
}

func (userPreferenceModel) TableName() string {
	return "user_notification_preference"
}

func toUserPreferenceModel(p *biz.UserPreference) *userPreferenceModel {
	chJSON, _ := json.Marshal(p.Channels)
	return &userPreferenceModel{
		ID:        0,
		UserId:    p.UserId,
		TenantId:  p.TenantId,
		EventType: p.EventType,
		Channels:  string(chJSON),
		Enabled:   p.Enabled,
	}
}

func toBizUserPreference(m *userPreferenceModel) *biz.UserPreference {
	var channels []string
	_ = json.Unmarshal([]byte(m.Channels), &channels)
	return &biz.UserPreference{
		UserId:    m.UserId,
		TenantId:  m.TenantId,
		EventType: m.EventType,
		Channels:  channels,
		Enabled:   m.Enabled,
	}
}

// userPreferenceRepo implements biz.UserPreferenceRepo.
type userPreferenceRepo struct {
	data *Data
}

// NewUserPreferenceRepo creates a new UserPreferenceRepo.
func NewUserPreferenceRepo(data *Data) biz.UserPreferenceRepo {
	return &userPreferenceRepo{data: data}
}

func (r *userPreferenceRepo) Get(ctx context.Context, userId, tenantId int64) ([]*biz.UserPreference, error) {
	var models []userPreferenceModel
	if err := r.data.DB.WithContext(ctx).Where("user_id = ? AND tenant_id = ?", userId, tenantId).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("get preferences: %w", err)
	}
	prefs := make([]*biz.UserPreference, 0, len(models))
	for i := range models {
		prefs = append(prefs, toBizUserPreference(&models[i]))
	}
	return prefs, nil
}

func (r *userPreferenceRepo) Update(ctx context.Context, prefs []*biz.UserPreference) error {
	return r.data.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, p := range prefs {
			m := toUserPreferenceModel(p)
			// Upsert: update if exists, create if not
			var existing userPreferenceModel
			result := tx.Where("user_id = ? AND event_type = ?", p.UserId, p.EventType).First(&existing)
			if result.Error != nil {
				if result.Error == gorm.ErrRecordNotFound {
					if err := tx.Create(m).Error; err != nil {
						return err
					}
				} else {
					return result.Error
				}
			} else {
				if err := tx.Model(&userPreferenceModel{}).Where("id = ?", existing.ID).Updates(map[string]interface{}{
					"channels": m.Channels,
					"enabled":  m.Enabled,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
