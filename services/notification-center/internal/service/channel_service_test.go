package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"feifanMES/services/notification-center/internal/biz"
)

type mockPushChannelRepo struct {
	getByTenantFn func(ctx context.Context, tenantId int64) ([]*biz.PushChannel, error)
	updateFn      func(ctx context.Context, ch *biz.PushChannel) error
}

func (m *mockPushChannelRepo) GetByTenant(ctx context.Context, tenantId int64) ([]*biz.PushChannel, error) {
	return m.getByTenantFn(ctx, tenantId)
}
func (m *mockPushChannelRepo) Update(ctx context.Context, ch *biz.PushChannel) error {
	return m.updateFn(ctx, ch)
}

type mockUserPreferenceRepo struct {
	getFn    func(ctx context.Context, userId, tenantId int64) ([]*biz.UserPreference, error)
	updateFn func(ctx context.Context, prefs []*biz.UserPreference) error
}

func (m *mockUserPreferenceRepo) Get(ctx context.Context, userId, tenantId int64) ([]*biz.UserPreference, error) {
	return m.getFn(ctx, userId, tenantId)
}
func (m *mockUserPreferenceRepo) Update(ctx context.Context, prefs []*biz.UserPreference) error {
	return m.updateFn(ctx, prefs)
}

func newTestChannelService(channelRepo *mockPushChannelRepo, prefRepo *mockUserPreferenceRepo) *ChannelService {
	bizSvc := biz.NewChannelService(channelRepo, prefRepo)
	return NewChannelService(bizSvc)
}

func TestHandleGetChannels_Success(t *testing.T) {
	svc := newTestChannelService(
		&mockPushChannelRepo{
			getByTenantFn: func(_ context.Context, tenantId int64) ([]*biz.PushChannel, error) {
				return []*biz.PushChannel{
					{ChannelCode: "internal", ChannelName: "Internal", Enabled: true, TenantId: tenantId},
				}, nil
			},
		},
		&mockUserPreferenceRepo{},
	)

	req := httptest.NewRequest("GET", "/api/v1/notification/channels?tenant_id=1", nil)
	w := httptest.NewRecorder()
	svc.HandleGetChannels(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["data"] == nil {
		t.Fatal("expected data in response")
	}
}

func TestHandleGetChannels_Error(t *testing.T) {
	svc := newTestChannelService(
		&mockPushChannelRepo{
			getByTenantFn: func(_ context.Context, _ int64) ([]*biz.PushChannel, error) {
				return nil, errors.New("db error")
			},
		},
		&mockUserPreferenceRepo{},
	)

	req := httptest.NewRequest("GET", "/api/v1/notification/channels?tenant_id=1", nil)
	w := httptest.NewRecorder()
	svc.HandleGetChannels(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestHandleUpdateChannel_Success(t *testing.T) {
	svc := newTestChannelService(
		&mockPushChannelRepo{
			updateFn: func(_ context.Context, _ *biz.PushChannel) error { return nil },
		},
		&mockUserPreferenceRepo{},
	)

	body, _ := json.Marshal(biz.PushChannel{ChannelCode: "wecom", ChannelName: "WeCom", Enabled: true, TenantId: 1})
	req := httptest.NewRequest("PUT", "/api/v1/notification/channels", bytes.NewReader(body))
	w := httptest.NewRecorder()
	svc.HandleUpdateChannel(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestHandleUpdateChannel_InvalidBody(t *testing.T) {
	svc := newTestChannelService(&mockPushChannelRepo{}, &mockUserPreferenceRepo{})

	req := httptest.NewRequest("PUT", "/api/v1/notification/channels", bytes.NewReader([]byte("invalid")))
	w := httptest.NewRecorder()
	svc.HandleUpdateChannel(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleGetPreferences_Success(t *testing.T) {
	svc := newTestChannelService(
		&mockPushChannelRepo{},
		&mockUserPreferenceRepo{
			getFn: func(_ context.Context, userId, tenantId int64) ([]*biz.UserPreference, error) {
				return []*biz.UserPreference{
					{UserId: userId, TenantId: tenantId, EventType: "order_complete", Channels: []string{"internal"}, Enabled: true},
				}, nil
			},
		},
	)

	req := httptest.NewRequest("GET", "/api/v1/notification/preferences?user_id=1&tenant_id=1", nil)
	w := httptest.NewRecorder()
	svc.HandleGetPreferences(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestHandleUpdatePreferences_InvalidBody(t *testing.T) {
	svc := newTestChannelService(&mockPushChannelRepo{}, &mockUserPreferenceRepo{})

	req := httptest.NewRequest("PUT", "/api/v1/notification/preferences", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	svc.HandleUpdatePreferences(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
