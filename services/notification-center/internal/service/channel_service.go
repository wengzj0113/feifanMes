package service

import (
	"encoding/json"
	"net/http"
	"strconv"

	"feifanMES/services/notification-center/internal/biz"
)

// ChannelService handles HTTP requests for channel and preference operations.
type ChannelService struct {
	svc *biz.ChannelService
}

// NewChannelService creates a new HTTP ChannelService.
func NewChannelService(svc *biz.ChannelService) *ChannelService {
	return &ChannelService{svc: svc}
}

// HandleGetChannels handles GET /api/v1/notification/channels
func (s *ChannelService) HandleGetChannels(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	channels, err := s.svc.GetByTenant(r.Context(), tenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": channels,
	})
}

// HandleUpdateChannel handles PUT /api/v1/notification/channels
func (s *ChannelService) HandleUpdateChannel(w http.ResponseWriter, r *http.Request) {
	var ch biz.PushChannel
	if err := json.NewDecoder(r.Body).Decode(&ch); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := s.svc.UpdateChannel(r.Context(), &ch); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

// HandleGetPreferences handles GET /api/v1/notification/preferences
func (s *ChannelService) HandleGetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	prefs, err := s.svc.GetPreferences(r.Context(), userID, tenantID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": prefs,
	})
}

// HandleUpdatePreferences handles PUT /api/v1/notification/preferences
func (s *ChannelService) HandleUpdatePreferences(w http.ResponseWriter, r *http.Request) {
	var prefs []*biz.UserPreference
	if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := s.svc.UpdatePreferences(r.Context(), prefs); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
