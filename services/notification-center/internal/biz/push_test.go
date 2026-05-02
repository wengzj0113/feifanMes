package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestPushEnginePush(t *testing.T) {
	t.Run("success with multiple channels", func(t *testing.T) {
		var mu sync.Mutex
		var called []string

		senders := map[string]Sender{
			"internal": &mockSender{
				sendFn: func(_ int64, _ []int64, _, _ string) error {
					mu.Lock()
					called = append(called, "internal")
					mu.Unlock()
					return nil
				},
			},
			"wecom": &mockSender{
				sendFn: func(_ int64, _ []int64, _, _ string) error {
					mu.Lock()
					called = append(called, "wecom")
					mu.Unlock()
					return nil
				},
			},
		}

		engine := NewPushEngine(nil, nil, nil, nil, senders)
		err := engine.Push(context.Background(), 1, []int64{100}, "Title", "Content", []string{"internal", "wecom"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		mu.Lock()
		got := len(called)
		mu.Unlock()
		if got != 2 {
			t.Errorf("expected 2 channels called, got %d", got)
		}
	})

	t.Run("unknown channel skipped", func(t *testing.T) {
		var called []string

		senders := map[string]Sender{
			"internal": &mockSender{
				sendFn: func(_ int64, _ []int64, _, _ string) error {
					called = append(called, "internal")
					return nil
				},
			},
		}

		engine := NewPushEngine(nil, nil, nil, nil, senders)
		err := engine.Push(context.Background(), 1, []int64{100}, "Title", "Content", []string{"internal", "unknown_channel"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(called) != 1 {
			t.Errorf("expected 1 channel called, got %d", len(called))
		}
	})

	t.Run("sender error logged and continued", func(t *testing.T) {
		var called []string

		senders := map[string]Sender{
			"failing": &mockSender{
				sendFn: func(_ int64, _ []int64, _, _ string) error {
					called = append(called, "failing")
					return fmt.Errorf("send failed")
				},
			},
			"working": &mockSender{
				sendFn: func(_ int64, _ []int64, _, _ string) error {
					called = append(called, "working")
					return nil
				},
			},
		}

		engine := NewPushEngine(nil, nil, nil, nil, senders)
		err := engine.Push(context.Background(), 1, []int64{100}, "Title", "Content", []string{"failing", "working"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(called) != 2 {
			t.Errorf("expected 2 channels called (both failing and working), got %d", len(called))
		}
	})

	t.Run("empty channels list", func(t *testing.T) {
		senders := map[string]Sender{
			"internal": &mockSender{
				sendFn: func(_ int64, _ []int64, _, _ string) error {
					t.Error("should not be called")
					return nil
				},
			},
		}

		engine := NewPushEngine(nil, nil, nil, nil, senders)
		err := engine.Push(context.Background(), 1, []int64{100}, "Title", "Content", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestInternalSenderSend(t *testing.T) {
	var mu sync.Mutex
	var captured struct {
		msgs  []*Message
		called bool
	}

	repo := &mockMessageRepo{
		createFn: func(_ context.Context, msgs []*Message) error {
			mu.Lock()
			captured.msgs = msgs
			captured.called = true
			mu.Unlock()
			return nil
		},
	}

	sender := NewInternalSender(repo)
	userIds := []int64{101, 102, 103}
	err := sender.Send(1, userIds, "Test Title", "Test Content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mu.Lock()
	if !captured.called {
		mu.Unlock()
		t.Fatal("repo.Create was not called")
	}
	if len(captured.msgs) != 3 {
		mu.Unlock()
		t.Fatalf("expected 3 messages, got %d", len(captured.msgs))
	}

	for i, msg := range captured.msgs {
		if msg.TenantId != 1 {
			t.Errorf("msgs[%d].TenantId: got %d, want 1", i, msg.TenantId)
		}
		if msg.UserId != userIds[i] {
			t.Errorf("msgs[%d].UserId: got %d, want %d", i, msg.UserId, userIds[i])
		}
		if msg.Title != "Test Title" {
			t.Errorf("msgs[%d].Title: got %q, want %q", i, msg.Title, "Test Title")
		}
		if msg.Content != "Test Content" {
			t.Errorf("msgs[%d].Content: got %q, want %q", i, msg.Content, "Test Content")
		}
		if msg.IsRead != 0 {
			t.Errorf("msgs[%d].IsRead: got %d, want 0", i, msg.IsRead)
		}
		if msg.CreatedAt.IsZero() {
			t.Errorf("msgs[%d].CreatedAt is zero", i)
		}
	}
	mu.Unlock()
}

func TestInternalSenderSendEmptyUserIDs(t *testing.T) {
	var captured []*Message

	repo := &mockMessageRepo{
		createFn: func(_ context.Context, msgs []*Message) error {
			captured = msgs
			return nil
		},
	}

	sender := NewInternalSender(repo)
	err := sender.Send(1, []int64{}, "Title", "Content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(captured) != 0 {
		t.Errorf("expected 0 messages, got %d", len(captured))
	}
}

func TestInternalSenderSendRepoError(t *testing.T) {
	repo := &mockMessageRepo{
		createFn: func(_ context.Context, msgs []*Message) error {
			return fmt.Errorf("db write failed")
		},
	}

	sender := NewInternalSender(repo)
	err := sender.Send(1, []int64{100}, "Title", "Content")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestWeComSenderEmptyURL(t *testing.T) {
	sender := NewWeComSender("")
	err := sender.Send(1, []int64{100}, "Title", "Content")
	if err != nil {
		t.Errorf("expected nil for empty webhook URL, got %v", err)
	}
}

func TestDingTalkSenderEmptyURL(t *testing.T) {
	sender := NewDingTalkSender("")
	err := sender.Send(1, []int64{100}, "Title", "Content")
	if err != nil {
		t.Errorf("expected nil for empty webhook URL, got %v", err)
	}
}

func TestFeishuSenderEmptyURL(t *testing.T) {
	sender := NewFeishuSender("")
	err := sender.Send(1, []int64{100}, "Title", "Content")
	if err != nil {
		t.Errorf("expected nil for empty webhook URL, got %v", err)
	}
}

func TestNewPushEngine(t *testing.T) {
	engine := NewPushEngine(nil, nil, nil, nil, nil)
	if engine == nil {
		t.Fatal("expected non-nil engine")
	}
	// nil map is valid in Go -- reading from nil map returns zero value
	if engine.senders != nil {
		t.Errorf("expected nil senders map when nil is passed, got non-nil map")
	}
	// Reading from nil map should not panic
	_ = engine.senders["any"]
}

func TestNewInternalSender(t *testing.T) {
	repo := &mockMessageRepo{
		createFn: func(_ context.Context, msgs []*Message) error {
			return nil
		},
	}
	sender := NewInternalSender(repo)
	if sender == nil {
		t.Fatal("expected non-nil sender")
	}
	// Verify the concrete type
	_, ok := sender.(*internalSender)
	if !ok {
		t.Errorf("expected *internalSender, got %T", sender)
	}
}

func TestNewWeComSender(t *testing.T) {
	sender := NewWeComSender("https://qyapi.weixin.qq.com/webhook/send")
	if sender == nil {
		t.Fatal("expected non-nil sender")
	}
	is, ok := sender.(*wecomSender)
	if !ok {
		t.Fatalf("expected *wecomSender, got %T", sender)
	}
	if is.webhookURL != "https://qyapi.weixin.qq.com/webhook/send" {
		t.Errorf("webhookURL: got %q", is.webhookURL)
	}
	if is.client == nil {
		t.Error("expected non-nil http client")
	}
}

func TestNewDingTalkSender(t *testing.T) {
	sender := NewDingTalkSender("https://oapi.dingtalk.com/robot/send")
	if sender == nil {
		t.Fatal("expected non-nil sender")
	}
	is, ok := sender.(*dingtalkSender)
	if !ok {
		t.Fatalf("expected *dingtalkSender, got %T", sender)
	}
	if is.webhookURL != "https://oapi.dingtalk.com/robot/send" {
		t.Errorf("webhookURL: got %q", is.webhookURL)
	}
	if is.client == nil {
		t.Error("expected non-nil http client")
	}
}

func TestNewFeishuSender(t *testing.T) {
	sender := NewFeishuSender("https://open.feishu.cn/open-apis/bot/v2/hook")
	if sender == nil {
		t.Fatal("expected non-nil sender")
	}
	is, ok := sender.(*feishuSender)
	if !ok {
		t.Fatalf("expected *feishuSender, got %T", sender)
	}
	if is.webhookURL != "https://open.feishu.cn/open-apis/bot/v2/hook" {
		t.Errorf("webhookURL: got %q", is.webhookURL)
	}
	if is.client == nil {
		t.Error("expected non-nil http client")
	}
}

// Test that construction and Send on different sender types doesn't panic nor have data races
func TestSendersConcurrentSafety(t *testing.T) {
	repo := &mockMessageRepo{
		createFn: func(_ context.Context, msgs []*Message) error {
			time.Sleep(time.Millisecond)
			return nil
		},
	}

	senders := []Sender{
		NewInternalSender(repo),
		NewWeComSender(""),
		NewDingTalkSender(""),
		NewFeishuSender(""),
	}

	var wg sync.WaitGroup
	for i, s := range senders {
		wg.Add(1)
		go func(idx int, sender Sender) {
			defer wg.Done()
			_ = sender.Send(int64(idx), []int64{100, 101}, "Title", "Content")
		}(i, s)
	}
	wg.Wait()
}

// ---------- Webhook sender httptest tests ----------

func TestWeComSender_SendToHTTPServer(t *testing.T) {
	payloadCh := make(chan map[string]interface{}, 1)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("failed to decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", r.Header.Get("Content-Type"))
		}
		payloadCh <- body
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	sender := NewWeComSender(ts.URL)
	err := sender.Send(1, []int64{100}, "Test Title", "Test Content")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	payload := <-payloadCh
	msgType, ok := payload["msgtype"].(string)
	if !ok || msgType != "markdown" {
		t.Errorf("msgtype = %v, want markdown", payload["msgtype"])
	}
	md, ok := payload["markdown"].(map[string]interface{})
	if !ok {
		t.Fatal("markdown field missing or wrong type")
	}
	content, ok := md["content"].(string)
	if !ok || content != "## Test Title\nTest Content" {
		t.Errorf("markdown.content = %q, want %q", content, "## Test Title\nTest Content")
	}
}

func TestWeComSender_SendServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	sender := NewWeComSender(ts.URL)
	err := sender.Send(1, []int64{100}, "Title", "Content")
	if err == nil {
		t.Fatal("expected error for 500 response, got nil")
	}
}

func TestDingTalkSender_SendToHTTPServer(t *testing.T) {
	payloadCh := make(chan map[string]interface{}, 1)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("failed to decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		payloadCh <- body
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	sender := NewDingTalkSender(ts.URL)
	err := sender.Send(1, []int64{100}, "Ding Title", "Ding Content")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	payload := <-payloadCh
	msgType, ok := payload["msgtype"].(string)
	if !ok || msgType != "markdown" {
		t.Errorf("msgtype = %v, want markdown", payload["msgtype"])
	}
	md, ok := payload["markdown"].(map[string]interface{})
	if !ok {
		t.Fatal("markdown field missing or wrong type")
	}
	if md["title"] != "Ding Title" {
		t.Errorf("markdown.title = %v, want Ding Title", md["title"])
	}
	text, ok := md["text"].(string)
	if !ok || text != "## Ding Title\nDing Content" {
		t.Errorf("markdown.text = %q, want %q", text, "## Ding Title\nDing Content")
	}
}

func TestFeishuSender_SendToHTTPServer(t *testing.T) {
	payloadCh := make(chan map[string]interface{}, 1)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("failed to decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		payloadCh <- body
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	sender := NewFeishuSender(ts.URL)
	err := sender.Send(1, []int64{100}, "Feishu Title", "Feishu Content")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	payload := <-payloadCh
	msgType, ok := payload["msg_type"].(string)
	if !ok || msgType != "post" {
		t.Errorf("msg_type = %v, want post", payload["msg_type"])
	}
	content, ok := payload["content"].(map[string]interface{})
	if !ok {
		t.Fatal("content field missing or wrong type")
	}
	post, ok := content["post"].(map[string]interface{})
	if !ok {
		t.Fatal("content.post field missing or wrong type")
	}
	zhCN, ok := post["zh_cn"].(map[string]interface{})
	if !ok {
		t.Fatal("content.post.zh_cn field missing or wrong type")
	}
	if zhCN["title"] != "Feishu Title" {
		t.Errorf("zh_cn.title = %v, want Feishu Title", zhCN["title"])
	}
}
