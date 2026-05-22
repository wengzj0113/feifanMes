package service

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"feifanMES/services/process-engine/internal/biz"
)

type ProcessService struct {
	processUsecase *biz.ProcessUsecase
}

func NewProcessService(uc *biz.ProcessUsecase) *ProcessService {
	return &ProcessService{processUsecase: uc}
}

// --- request types ---

type checkinRequest struct {
	SN         string `json:"sn"`
	ProcessID  int64  `json:"process_id"`
	OperatorID int64  `json:"operator_id"`
}

type startRequest struct {
	SN              string `json:"sn"`
	ProcessID       int64  `json:"process_id"`
	OperatorID      int64  `json:"operator_id"`
	IdempotencyKey  string `json:"idempotency_key,omitempty"`
}

type completeRequest struct {
	SN              string          `json:"sn"`
	ProcessID       int64           `json:"process_id"`
	OperatorID      int64           `json:"operator_id"`
	EqpData         json.RawMessage `json:"eqp_data,omitempty"`
	IdempotencyKey  string          `json:"idempotency_key,omitempty"`
}

type ngRequest struct {
	SN              string `json:"sn"`
	ProcessID       int64  `json:"process_id"`
	OperatorID      int64  `json:"operator_id"`
	Reason          string `json:"reason"`
	IdempotencyKey  string `json:"idempotency_key,omitempty"`
}

// --- response helpers ---

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeOK(w http.ResponseWriter, v interface{}) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": v})
}

func writeMessage(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusOK, map[string]string{"message": msg})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// errorStatus maps biz errors to HTTP status codes.
func errorStatus(err error) int {
	if errors.Is(err, biz.ErrSNNotFound) || errors.Is(err, biz.ErrProcessNotFound) || errors.Is(err, biz.ErrRouteNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, biz.ErrAntiJump) || errors.Is(err, biz.ErrInvalidStatus) {
		return http.StatusBadRequest
	}
	if errors.Is(err, biz.ErrVersionConflict) || errors.Is(err, biz.ErrDuplicateReq) {
		return http.StatusConflict
	}
	if errors.Is(err, biz.ErrSNLockFailed) {
		return http.StatusTooManyRequests
	}
	return http.StatusInternalServerError
}

// handleError writes an error response with the appropriate status code.
func handleError(w http.ResponseWriter, err error) {
	writeError(w, errorStatus(err), err.Error())
}

// --- handlers ---

func (s *ProcessService) HandleCheckin(w http.ResponseWriter, r *http.Request) {
	var req checkinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	if req.SN == "" || req.ProcessID == 0 {
		writeError(w, http.StatusBadRequest, "sn and process_id are required")
		return
	}

	ctx := r.Context()
	if err := s.processUsecase.Checkin(ctx, req.SN, req.ProcessID, req.OperatorID); err != nil {
		handleError(w, err)
		return
	}
	writeMessage(w, "checkin ok")
}

func (s *ProcessService) HandleStart(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	if req.SN == "" || req.ProcessID == 0 {
		writeError(w, http.StatusBadRequest, "sn and process_id are required")
		return
	}

	ctx := r.Context()
	if err := s.processUsecase.Start(ctx, req.SN, req.ProcessID, req.OperatorID, req.IdempotencyKey); err != nil {
		handleError(w, err)
		return
	}
	writeMessage(w, "start ok")
}

func (s *ProcessService) HandleComplete(w http.ResponseWriter, r *http.Request) {
	var req completeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	if req.SN == "" || req.ProcessID == 0 {
		writeError(w, http.StatusBadRequest, "sn and process_id are required")
		return
	}

	var eqpPtr *string
	if len(req.EqpData) > 0 {
		s := string(req.EqpData)
		eqpPtr = &s
	}

	ctx := r.Context()
	result, err := s.processUsecase.Complete(ctx, req.SN, req.ProcessID, req.OperatorID, eqpPtr, req.IdempotencyKey)
	if err != nil {
		handleError(w, err)
		return
	}
	writeOK(w, map[string]interface{}{
		"sn":              result.SN,
		"from_process_id": result.FromProcessID,
		"to_process_id":   result.ToProcessID,
		"to_seq_order":    result.ToSeqOrder,
		"to_status":       int8(result.ToStatus),
		"status_text":     result.ToStatus.String(),
		"process_name":    result.ProcessName,
		"is_completed":    result.IsCompleted,
		"is_ng":           result.IsNG,
	})
}

func (s *ProcessService) HandleNG(w http.ResponseWriter, r *http.Request) {
	var req ngRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	if req.SN == "" || req.ProcessID == 0 {
		writeError(w, http.StatusBadRequest, "sn and process_id are required")
		return
	}

	ctx := r.Context()
	if err := s.processUsecase.MarkNG(ctx, req.SN, req.ProcessID, req.OperatorID, req.Reason, req.IdempotencyKey); err != nil {
		handleError(w, err)
		return
	}
	writeMessage(w, "ng marked")
}

func (s *ProcessService) HandleGetStatus(w http.ResponseWriter, r *http.Request) {
	sn := r.URL.Query().Get("sn")
	if sn == "" {
		writeError(w, http.StatusBadRequest, "sn query parameter is required")
		return
	}

	ctx := r.Context()
	status, err := s.processUsecase.GetStatus(ctx, sn)
	if err != nil {
		handleError(w, err)
		return
	}
	if status == nil {
		writeError(w, http.StatusNotFound, "SN not found")
		return
	}

	writeOK(w, statusJSON{
		SN:               status.SN,
		RouteID:          status.RouteID,
		CurrentProcessID: status.CurrentProcessID,
		CurrentSeqOrder:  status.CurrentSeqOrder,
		Status:           int8(status.Status),
		StatusText:       status.Status.String(),
		NGReason:         status.NGReason,
		ReworkCount:      status.ReworkCount,
		StartedAt:        status.StartedAt,
		CompletedAt:      status.CompletedAt,
		OperatorID:       status.OperatorID,
	})
}

// --- JSON serialization types ---

type statusJSON struct {
	SN               string     `json:"sn"`
	RouteID          int64      `json:"route_id"`
	CurrentProcessID int64      `json:"current_process_id"`
	CurrentSeqOrder  int        `json:"current_seq_order"`
	Status           int8       `json:"status"`
	StatusText       string     `json:"status_text"`
	NGReason         string     `json:"ng_reason"`
	ReworkCount      int        `json:"rework_count"`
	StartedAt        *time.Time `json:"started_at"`
	CompletedAt      *time.Time `json:"completed_at"`
	OperatorID       int64      `json:"operator_id"`
}
