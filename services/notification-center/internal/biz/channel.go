package biz

import (
	"context"
	"fmt"
)

// PushChannel represents a push channel configuration.
type PushChannel struct {
	ChannelCode string
	ChannelName string
	Config      map[string]interface{}
	Enabled     bool
	TenantId    int64
}

// UserPreference represents a user's notification preferences.
type UserPreference struct {
	UserId    int64
	TenantId  int64
	EventType string
	Channels  []string
	Enabled   bool
}

// ChannelService handles push channel configuration business logic.
type ChannelService struct {
	channelRepo    PushChannelRepo
	preferenceRepo UserPreferenceRepo
}

// NewChannelService creates a new ChannelService.
func NewChannelService(channelRepo PushChannelRepo, preferenceRepo UserPreferenceRepo) *ChannelService {
	return &ChannelService{
		channelRepo:    channelRepo,
		preferenceRepo: preferenceRepo,
	}
}

// GetByTenant returns all push channels configured for a tenant.
func (s *ChannelService) GetByTenant(ctx context.Context, tenantId int64) ([]*PushChannel, error) {
	return s.channelRepo.GetByTenant(ctx, tenantId)
}

// UpdateChannel updates a push channel configuration.
func (s *ChannelService) UpdateChannel(ctx context.Context, c *PushChannel) error {
	if c.ChannelCode == "" {
		return fmt.Errorf("channel code is required")
	}
	return s.channelRepo.Update(ctx, c)
}

// GetPreferences returns notification preferences for a user.
func (s *ChannelService) GetPreferences(ctx context.Context, userId, tenantId int64) ([]*UserPreference, error) {
	return s.preferenceRepo.Get(ctx, userId, tenantId)
}

// UpdatePreferences updates notification preferences for a user.
func (s *ChannelService) UpdatePreferences(ctx context.Context, prefs []*UserPreference) error {
	for _, p := range prefs {
		if p.UserId == 0 {
			return fmt.Errorf("user_id is required for all preferences")
		}
	}
	return s.preferenceRepo.Update(ctx, prefs)
}
