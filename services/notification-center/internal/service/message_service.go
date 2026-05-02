package service

import (
	"encoding/json"
	"net/http"
	"strconv"

	"feifanMES/services/notification-center/internal/biz"
)

// MessageService handles HTTP requests for message operations.
type MessageService struct {
	svc *biz.MessageService
}

// NewMessageService creates a new HTTP MessageService.
func NewMessageService(svc *biz.MessageService) *MessageService {
	return &MessageService{svc: svc}
}

// HandleSend handles POST /api/v1/notification/messages/send
func (s *MessageService) HandleSend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TenantId  int64             `json:"tenant_id"`
		EventType string            `json:"event_type"`
		UserIds   []int64           `json:"user_ids"`
		Params    map[string]string `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.svc.Send(r.Context(), req.TenantId, req.EventType, req.UserIds, req.Params); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "sent"})
}

// HandleList handles GET /api/v1/notification/messages
func (s *MessageService) HandleList(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
	isRead, _ := strconv.ParseInt(r.URL.Query().Get("is_read"), 10, 32)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	messages, total, err := s.svc.List(r.Context(), int32(userID), int32(isRead), int32(page), int32(pageSize))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  messages,
		"total": total,
	})
}

// HandleMarkRead handles PUT /api/v1/notification/messages/read
func (s *MessageService) HandleMarkRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MessageId int64 `json:"message_id"`
		UserId    int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.svc.MarkRead(r.Context(), req.MessageId, req.UserId); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "marked read"})
}

// HandleMarkAllRead handles PUT /api/v1/notification/messages/read-all
func (s *MessageService) HandleMarkAllRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserId int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.svc.MarkAllRead(r.Context(), req.UserId); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "all marked read"})
}

// HandleGetUnreadCount handles GET /api/v1/notification/messages/unread-count
func (s *MessageService) HandleGetUnreadCount(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
	count, err := s.svc.GetUnreadCount(r.Context(), userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"unread_count": count,
	})
}

// HandleMarkReadByID handles POST /api/v1/notification/messages/{id}/read
// Frontend calls POST /notifications/{id}/read which rewrites to this path.
func (s *MessageService) HandleMarkReadByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	messageID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid message id"})
		return
	}

	userID, _ := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)

	if err := s.svc.MarkRead(r.Context(), messageID, userID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "marked read"})
}
