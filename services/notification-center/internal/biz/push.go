package biz

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Sender defines the interface for sending notifications through a channel.
type Sender interface {
	Send(tenantId int64, userIds []int64, title, content string) error
}

// PushEngine orchestrates sending notifications through multiple channels.
type PushEngine struct {
	templateRepo   TemplateRepo
	messageRepo    MessageRepo
	channelRepo    PushChannelRepo
	preferenceRepo UserPreferenceRepo
	senders        map[string]Sender
}

// NewPushEngine creates a new PushEngine with the given senders.
func NewPushEngine(
	templateRepo TemplateRepo,
	messageRepo MessageRepo,
	channelRepo PushChannelRepo,
	preferenceRepo UserPreferenceRepo,
	senders map[string]Sender,
) *PushEngine {
	return &PushEngine{
		templateRepo:   templateRepo,
		messageRepo:    messageRepo,
		channelRepo:    channelRepo,
		preferenceRepo: preferenceRepo,
		senders:        senders,
	}
}

// Push sends a notification through the specified channels to the given users.
// On error, it logs and continues (does not block other channels).
func (e *PushEngine) Push(ctx context.Context, tenantId int64, userIds []int64, title, content string, channels []string) error {
	for _, ch := range channels {
		sender, ok := e.senders[ch]
		if !ok {
			log.Printf("push engine: unknown channel %q, skipping", ch)
			continue
		}
		if err := sender.Send(tenantId, userIds, title, content); err != nil {
			log.Printf("push engine: channel %q send error: %v", ch, err)
		}
	}
	return nil
}

// NewInternalSender creates a sender that saves messages to the database.
func NewInternalSender(repo MessageRepo) Sender {
	return &internalSender{messageRepo: repo}
}

// internalSender saves messages to the database.
type internalSender struct {
	messageRepo MessageRepo
}

func (s *internalSender) Send(tenantId int64, userIds []int64, title, content string) error {
	msgs := make([]*Message, 0, len(userIds))
	for _, uid := range userIds {
		msgs = append(msgs, &Message{
			TenantId:  tenantId,
			UserId:    uid,
			Title:     title,
			Content:   content,
			IsRead:    0,
			CreatedAt: time.Now(),
		})
	}
	return s.messageRepo.Create(context.Background(), msgs)
}

// NewWeComSender creates a sender that sends via WeCom webhook.
func NewWeComSender(webhookURL string) Sender {
	return &wecomSender{
		webhookURL: webhookURL,
		client:     &http.Client{},
	}
}

// wecomSender sends notifications via WeCom webhook.
type wecomSender struct {
	webhookURL string
	client     *http.Client
}

func (s *wecomSender) Send(tenantId int64, userIds []int64, title, content string) error {
	if s.webhookURL == "" {
		log.Printf("wecom sender: webhook URL not configured, skipping")
		return nil
	}
	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": fmt.Sprintf("## %s\n%s", title, content),
		},
	}
	return s.postJSON(payload)
}

func (s *wecomSender) postJSON(payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	resp, err := s.client.Post(s.webhookURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("post request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return nil
}

// NewDingTalkSender creates a sender that sends via DingTalk webhook.
func NewDingTalkSender(webhookURL string) Sender {
	return &dingtalkSender{
		webhookURL: webhookURL,
		client:     &http.Client{},
	}
}

// dingtalkSender sends notifications via DingTalk webhook.
type dingtalkSender struct {
	webhookURL string
	client     *http.Client
}

func (s *dingtalkSender) Send(tenantId int64, userIds []int64, title, content string) error {
	if s.webhookURL == "" {
		log.Printf("dingtalk sender: webhook URL not configured, skipping")
		return nil
	}
	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": title,
			"text":  fmt.Sprintf("## %s\n%s", title, content),
		},
	}
	return s.postJSON(payload)
}

func (s *dingtalkSender) postJSON(payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	resp, err := s.client.Post(s.webhookURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("post request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return nil
}

// NewFeishuSender creates a sender that sends via Feishu webhook.
func NewFeishuSender(webhookURL string) Sender {
	return &feishuSender{
		webhookURL: webhookURL,
		client:     &http.Client{},
	}
}

// feishuSender sends notifications via Feishu webhook.
type feishuSender struct {
	webhookURL string
	client     *http.Client
}

func (s *feishuSender) Send(tenantId int64, userIds []int64, title, content string) error {
	if s.webhookURL == "" {
		log.Printf("feishu sender: webhook URL not configured, skipping")
		return nil
	}
	payload := map[string]interface{}{
		"msg_type": "post",
		"content": map[string]interface{}{
			"post": map[string]interface{}{
				"zh_cn": map[string]interface{}{
					"title": title,
					"content": [][]map[string]interface{}{
						{
							{"tag": "text", "text": content},
						},
					},
				},
			},
		},
	}
	return s.postJSON(payload)
}

func (s *feishuSender) postJSON(payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	resp, err := s.client.Post(s.webhookURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("post request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return nil
}
