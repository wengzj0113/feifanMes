package biz

import (
	"context"
	"fmt"
	"testing"
)

func TestChannelServiceGetByTenant(t *testing.T) {
	tests := []struct {
		name      string
		tenantId  int64
		want      []*PushChannel
		wantErr   bool
	}{
		{
			name:     "success",
			tenantId: 1,
			want: []*PushChannel{
				{ChannelCode: "internal", ChannelName: "Internal", Enabled: true, TenantId: 1},
				{ChannelCode: "wecom", ChannelName: "WeCom", Enabled: true, TenantId: 1},
			},
		},
		{
			name:     "empty channels",
			tenantId: 2,
			want:     []*PushChannel{},
		},
		{
			name:     "repo error",
			tenantId: 999,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chRepo := &mockPushChannelRepo{
				getByTenantFn: func(_ context.Context, tenantId int64) ([]*PushChannel, error) {
					if tt.wantErr {
						return nil, fmt.Errorf("db error for tenant %d", tenantId)
					}
					return tt.want, nil
				},
			}
			svc := NewChannelService(chRepo, nil)
			got, err := svc.GetByTenant(context.Background(), tt.tenantId)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("channels len: got %d, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i].ChannelCode != tt.want[i].ChannelCode {
					t.Errorf("channels[%d].ChannelCode: got %s, want %s", i, got[i].ChannelCode, tt.want[i].ChannelCode)
				}
			}
		})
	}
}

func TestChannelServiceUpdateChannel(t *testing.T) {
	tests := []struct {
		name    string
		channel *PushChannel
		wantErr bool
	}{
		{
			name:    "success",
			channel: &PushChannel{ChannelCode: "wecom", ChannelName: "WeCom Updated", Enabled: true, TenantId: 1},
		},
		{
			name:    "empty channel code",
			channel: &PushChannel{ChannelCode: "", ChannelName: "Invalid", TenantId: 1},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updated *PushChannel
			chRepo := &mockPushChannelRepo{
				updateFn: func(_ context.Context, c *PushChannel) error {
					updated = c
					return nil
				},
			}
			svc := NewChannelService(chRepo, nil)
			err := svc.UpdateChannel(context.Background(), tt.channel)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if updated == nil {
				t.Fatal("Update was not called on repo")
			}
			if updated.ChannelCode != tt.channel.ChannelCode {
				t.Errorf("channel code: got %s, want %s", updated.ChannelCode, tt.channel.ChannelCode)
			}
		})
	}
}

func TestChannelServiceGetPreferences(t *testing.T) {
	tests := []struct {
		name     string
		userId   int64
		tenantId int64
		want     []*UserPreference
		wantErr  bool
	}{
		{
			name:     "success",
			userId:   100,
			tenantId: 1,
			want: []*UserPreference{
				{UserId: 100, TenantId: 1, EventType: "order.created", Channels: []string{"internal", "wecom"}, Enabled: true},
				{UserId: 100, TenantId: 1, EventType: "order.shipped", Channels: []string{"internal"}, Enabled: true},
			},
		},
		{
			name:     "empty preferences",
			userId:   101,
			tenantId: 1,
			want:     []*UserPreference{},
		},
		{
			name:     "repo error",
			userId:   999,
			tenantId: 1,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefRepo := &mockUserPreferenceRepo{
				getFn: func(_ context.Context, userId, tenantId int64) ([]*UserPreference, error) {
					if tt.wantErr {
						return nil, fmt.Errorf("db error")
					}
					return tt.want, nil
				},
			}
			svc := NewChannelService(nil, prefRepo)
			got, err := svc.GetPreferences(context.Background(), tt.userId, tt.tenantId)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("preferences len: got %d, want %d", len(got), len(tt.want))
			}
		})
	}
}

func TestChannelServiceUpdatePreferences(t *testing.T) {
	tests := []struct {
		name  string
		prefs []*UserPreference
		errFn func(error) bool // nil means expect success
	}{
		{
			name: "success",
			prefs: []*UserPreference{
				{UserId: 100, TenantId: 1, EventType: "order.created", Channels: []string{"internal"}, Enabled: true},
			},
			errFn: nil,
		},
		{
			name: "multiple preferences success",
			prefs: []*UserPreference{
				{UserId: 100, TenantId: 1, EventType: "order.created", Channels: []string{"internal", "wecom"}, Enabled: true},
				{UserId: 100, TenantId: 1, EventType: "order.shipped", Channels: []string{"internal"}, Enabled: false},
			},
			errFn: nil,
		},
		{
			name: "missing user ID",
			prefs: []*UserPreference{
				{UserId: 0, TenantId: 1, EventType: "order.created", Channels: []string{"internal"}, Enabled: true},
			},
			errFn: func(err error) bool {
				return err != nil && err.Error() == "user_id is required for all preferences"
			},
		},
		{
			name: "partially missing user ID",
			prefs: []*UserPreference{
				{UserId: 100, TenantId: 1, EventType: "order.created", Channels: []string{"internal"}, Enabled: true},
				{UserId: 0, TenantId: 1, EventType: "order.shipped", Channels: []string{"wecom"}, Enabled: true},
			},
			errFn: func(err error) bool {
				return err != nil && err.Error() == "user_id is required for all preferences"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updated []*UserPreference
			prefRepo := &mockUserPreferenceRepo{
				updateFn: func(_ context.Context, prefs []*UserPreference) error {
					updated = prefs
					return nil
				},
			}
			svc := NewChannelService(nil, prefRepo)
			err := svc.UpdatePreferences(context.Background(), tt.prefs)
			if tt.errFn != nil {
				if !tt.errFn(err) {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if updated == nil {
				t.Fatal("Update was not called on repo")
			}
			if len(updated) != len(tt.prefs) {
				t.Errorf("preferences len: got %d, want %d", len(updated), len(tt.prefs))
			}
		})
	}
}
