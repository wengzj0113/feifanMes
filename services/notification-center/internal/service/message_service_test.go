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

type mockMessageRepo struct {
	createFn         func(ctx context.Context, msgs []*biz.Message) error
	findByUserIdFn   func(ctx context.Context, userId, isRead int32, page, pageSize int32) ([]*biz.Message, int32, error)
	markReadFn       func(ctx context.Context, messageId, userId int64) error
	markAllReadFn    func(ctx context.Context, userId int64) error
	getUnreadCountFn func(ctx context.Context, userId int64) (int32, error)
}

func (m *mockMessageRepo) Create(ctx context.Context, msgs []*biz.Message) error { return m.createFn(ctx, msgs) }
func (m *mockMessageRepo) FindByUserId(ctx context.Context, userId, isRead int32, page, pageSize int32) ([]*biz.Message, int32, error) {
	return m.findByUserIdFn(ctx, userId, isRead, page, pageSize)
}
func (m *mockMessageRepo) MarkRead(ctx context.Context, messageId, userId int64) error {
	return m.markReadFn(ctx, messageId, userId)
}
func (m *mockMessageRepo) MarkAllRead(ctx context.Context, userId int64) error {
	return m.markAllReadFn(ctx, userId)
}
func (m *mockMessageRepo) GetUnreadCount(ctx context.Context, userId int64) (int32, error) {
	return m.getUnreadCountFn(ctx, userId)
}

func newTestMessageService(repo *mockMessageRepo) *MessageService {
	bizSvc := biz.NewMessageService(repo, nil)
	return NewMessageService(bizSvc)
}

func TestHandleList_Success(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{
		findByUserIdFn: func(_ context.Context, userId int32, isRead int32, page, pageSize int32) ([]*biz.Message, int32, error) {
			return []*biz.Message{
				{Id: 1, UserId: int64(userId), Title: "Test", Content: "Hello"},
			}, 1, nil
		},
	})

	req := httptest.NewRequest("GET", "/api/v1/notification/messages?user_id=1&page=1&page_size=20", nil)
	w := httptest.NewRecorder()
	svc.HandleList(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["total"].(float64) != 1 {
		t.Fatalf("expected total=1, got %v", resp["total"])
	}
}

func TestHandleList_Error(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{
		findByUserIdFn: func(_ context.Context, _ int32, _ int32, _, _ int32) ([]*biz.Message, int32, error) {
			return nil, 0, errors.New("db error")
		},
	})

	req := httptest.NewRequest("GET", "/api/v1/notification/messages?user_id=1", nil)
	w := httptest.NewRecorder()
	svc.HandleList(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestHandleMarkRead_Success(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{
		markReadFn: func(_ context.Context, _, _ int64) error { return nil },
	})

	body, _ := json.Marshal(map[string]int64{"message_id": 1, "user_id": 1})
	req := httptest.NewRequest("PUT", "/api/v1/notification/messages/read", bytes.NewReader(body))
	w := httptest.NewRecorder()
	svc.HandleMarkRead(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestHandleMarkRead_InvalidBody(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{})

	req := httptest.NewRequest("PUT", "/api/v1/notification/messages/read", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	svc.HandleMarkRead(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleMarkAllRead_Success(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{
		markAllReadFn: func(_ context.Context, _ int64) error { return nil },
	})

	body, _ := json.Marshal(map[string]int64{"user_id": 1})
	req := httptest.NewRequest("PUT", "/api/v1/notification/messages/read-all", bytes.NewReader(body))
	w := httptest.NewRecorder()
	svc.HandleMarkAllRead(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestHandleGetUnreadCount_Success(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{
		getUnreadCountFn: func(_ context.Context, _ int64) (int32, error) { return 5, nil },
	})

	req := httptest.NewRequest("GET", "/api/v1/notification/messages/unread-count?user_id=1", nil)
	w := httptest.NewRecorder()
	svc.HandleGetUnreadCount(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["unread_count"].(float64) != 5 {
		t.Fatalf("expected unread_count=5, got %v", resp["unread_count"])
	}
}

func TestHandleGetUnreadCount_Error(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{
		getUnreadCountFn: func(_ context.Context, _ int64) (int32, error) { return 0, errors.New("db error") },
	})

	req := httptest.NewRequest("GET", "/api/v1/notification/messages/unread-count?user_id=1", nil)
	w := httptest.NewRecorder()
	svc.HandleGetUnreadCount(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestHandleSend_InvalidBody(t *testing.T) {
	svc := newTestMessageService(&mockMessageRepo{})

	req := httptest.NewRequest("POST", "/api/v1/notification/messages/send", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	svc.HandleSend(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
