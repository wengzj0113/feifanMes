package biz

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"feifanMES/services/process-engine/internal/conf"
)

type ProcessUsecase struct {
	routeRepo     RouteRepo
	processRepo   ProcessRepo
	snStatusRepo  SNStatusRepo
	processLogRepo ProcessLogRepo
	rdb           RedisLocker
	httpClient    *http.Client
	svcCfg        *conf.Service
}

func NewProcessUsecase(
	routeRepo RouteRepo,
	processRepo ProcessRepo,
	snStatusRepo SNStatusRepo,
	processLogRepo ProcessLogRepo,
	rdb RedisLocker,
	svcCfg *conf.Service,
) *ProcessUsecase {
	return &ProcessUsecase{
		routeRepo:      routeRepo,
		processRepo:    processRepo,
		snStatusRepo:   snStatusRepo,
		processLogRepo: processLogRepo,
		rdb:            rdb,
		httpClient:     &http.Client{Timeout: 10 * time.Second},
		svcCfg:         svcCfg,
	}
}

// snLockKey returns the Redis key for SN distributed lock.
func (uc *ProcessUsecase) snLockKey(sn string) string { return "sn:lock:" + sn }

// acquireLock attempts to acquire a Redis lock for the given SN.
func (uc *ProcessUsecase) acquireLock(ctx context.Context, sn string) (bool, error) {
	ok, err := uc.rdb.SetNX(ctx, uc.snLockKey(sn), "1", 30*time.Second)
	if err != nil {
		return false, fmt.Errorf("acquire lock for sn %s: %w", sn, err)
	}
	return ok, nil
}

// releaseLock releases the Redis lock for the given SN.
func (uc *ProcessUsecase) releaseLock(ctx context.Context, sn string) {
	uc.rdb.Del(ctx, uc.snLockKey(sn))
}

// Checkin validates whether the SN can enter the requested process step.
func (uc *ProcessUsecase) Checkin(ctx context.Context, sn string, processID int64, operatorID int64) error {
	s, err := uc.snStatusRepo.FindBySN(ctx, sn)
	if err != nil {
		return fmt.Errorf("checkin: %w", err)
	}
	if s == nil {
		return ErrSNNotFound
	}

	step, err := uc.processRepo.FindByID(ctx, processID)
	if err != nil {
		return fmt.Errorf("checkin: %w", err)
	}
	if step == nil {
		return ErrProcessNotFound
	}

	if s.CurrentProcessID != processID {
		return ErrAntiJump
	}
	if s.Status != StatusReady && s.Status != StatusRework {
		return ErrInvalidStatus
	}
	return nil
}

// Start begins the process step for the given SN.
func (uc *ProcessUsecase) Start(ctx context.Context, sn string, processID int64, operatorID int64, idempotencyKey string) error {
	locked, err := uc.acquireLock(ctx, sn)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	if !locked {
		return ErrSNLockFailed
	}
	defer uc.releaseLock(ctx, sn)

	if idempotencyKey != "" {
		exists, err := uc.processLogRepo.ExistsByIdempotencyKey(ctx, idempotencyKey)
		if err != nil {
			return fmt.Errorf("start: %w", err)
		}
		if exists {
			return ErrDuplicateReq
		}
	}

	s, err := uc.snStatusRepo.FindBySN(ctx, sn)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	if s == nil {
		return ErrSNNotFound
	}
	if s.CurrentProcessID != processID {
		return ErrAntiJump
	}
	if !s.Status.IsValidTransition(StatusRunning) {
		return ErrInvalidStatus
	}

	step, err := uc.processRepo.FindByID(ctx, processID)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	if step == nil {
		return ErrProcessNotFound
	}

	now := time.Now()
	affected, err := uc.snStatusRepo.UpdateStatus(ctx, s.ID, StatusRunning, &now, nil, operatorID, "", s.Version)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	if affected == 0 {
		return ErrVersionConflict
	}

	log := &ProcessLog{
		TenantID:       s.TenantID,
		SN:             sn,
		RouteID:        s.RouteID,
		ProcessID:      processID,
		ProcessName:    step.ProcessName,
		FromStatus:     s.Status,
		ToStatus:       StatusRunning,
		Action:         "start",
		OperatorID:     operatorID,
		Remark:         "",
		IdempotencyKey: idempotencyKey,
	}
	if err := uc.processLogRepo.Insert(ctx, log); err != nil {
		return fmt.Errorf("start: insert log: %w", err)
	}
	return nil
}

// Complete finishes the current process step, checks equipment data, and auto-flows.
func (uc *ProcessUsecase) Complete(ctx context.Context, sn string, processID int64, operatorID int64, eqpData *string, idempotencyKey string) (*CompleteResult, error) {
	locked, err := uc.acquireLock(ctx, sn)
	if err != nil {
		return nil, fmt.Errorf("complete: %w", err)
	}
	if !locked {
		return nil, ErrSNLockFailed
	}
	defer uc.releaseLock(ctx, sn)

	if idempotencyKey != "" {
		exists, err := uc.processLogRepo.ExistsByIdempotencyKey(ctx, idempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("complete: %w", err)
		}
		if exists {
			return nil, ErrDuplicateReq
		}
	}

	txCtx, tx, err := uc.snStatusRepo.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("complete: %w", err)
	}
	defer tx.Rollback()

	s, err := uc.snStatusRepo.FindBySN(txCtx, sn)
	if err != nil {
		return nil, fmt.Errorf("complete: %w", err)
	}
	if s == nil {
		return nil, ErrSNNotFound
	}
	if s.CurrentProcessID != processID {
		return nil, ErrAntiJump
	}
	if s.Status != StatusRunning {
		return nil, ErrInvalidStatus
	}

	step, err := uc.processRepo.FindByID(txCtx, processID)
	if err != nil {
		return nil, fmt.Errorf("complete: %w", err)
	}
	if step == nil {
		return nil, ErrProcessNotFound
	}

	var eqpStr string
	if eqpData != nil {
		eqpStr = *eqpData
	} else {
		if dcData := uc.fetchEqpData(ctx, sn, processID); dcData != nil {
			eqpStr = *dcData
		}
	}

	isNG, ngReason := uc.isNG(&eqpStr)
	now := time.Now()

	var toStatus ProcessStatus
	var action, remark string
	var result CompleteResult

	if isNG {
		toStatus = StatusNG
		action = "ng"
		remark = ngReason
		if remark == "" {
			remark = "设备数据判定为NG"
		}
		affected, err := uc.snStatusRepo.UpdateStatus(txCtx, s.ID, StatusNG, nil, &now, operatorID, remark, s.Version)
		if err != nil {
			return nil, fmt.Errorf("complete: %w", err)
		}
		if affected == 0 {
			return nil, ErrVersionConflict
		}
		result = CompleteResult{
			SN: sn, FromProcessID: processID, ToProcessID: processID,
			ToStatus: StatusNG, ProcessName: step.ProcessName, IsNG: true,
		}
	} else {
		nextStep, err := uc.processRepo.FindByRouteAndSeq(txCtx, s.RouteID, s.CurrentSeqOrder+1)
		if err != nil {
			return nil, fmt.Errorf("complete: %w", err)
		}
		if nextStep == nil {
			affected, err := uc.snStatusRepo.UpdateStatus(txCtx, s.ID, StatusDone, nil, &now, operatorID, "", s.Version)
			if err != nil {
				return nil, fmt.Errorf("complete: %w", err)
			}
			if affected == 0 {
				return nil, ErrVersionConflict
			}
			result = CompleteResult{
				SN: sn, FromProcessID: processID, ToProcessID: processID,
				ToStatus: StatusDone, ProcessName: step.ProcessName, IsCompleted: true,
			}
			action = "complete"
			remark = "所有工序完成"
		} else {
			affected, err := uc.snStatusRepo.UpdateProcess(txCtx, s.ID, nextStep.ID, nextStep.SeqOrder, StatusReady, s.Version)
			if err != nil {
				return nil, fmt.Errorf("complete: %w", err)
			}
			if affected == 0 {
				return nil, ErrVersionConflict
			}
			result = CompleteResult{
				SN: sn, FromProcessID: processID, ToProcessID: nextStep.ID,
				ToSeqOrder: nextStep.SeqOrder, ToStatus: StatusReady,
				ProcessName: nextStep.ProcessName,
			}
			action = "complete"
			remark = fmt.Sprintf("自动流转至工序: %s", nextStep.ProcessName)
		}
		toStatus = result.ToStatus
	}

	log := &ProcessLog{
		TenantID:       s.TenantID,
		SN:             sn,
		RouteID:        s.RouteID,
		ProcessID:      processID,
		ProcessName:    step.ProcessName,
		FromStatus:     StatusRunning,
		ToStatus:       toStatus,
		Action:         action,
		OperatorID:     operatorID,
		EqpData:        &eqpStr,
		Remark:         remark,
		IdempotencyKey: idempotencyKey,
	}
	if err := uc.processLogRepo.Insert(txCtx, log); err != nil {
		return nil, fmt.Errorf("complete: insert log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("complete: commit: %w", err)
	}

	if isNG {
		go uc.sendNGAlert(context.Background(), sn, processID, step.ProcessName, ngReason, s.TenantID)
	}

	return &result, nil
}

// MarkNG explicitly marks the SN as NG with a reason.
func (uc *ProcessUsecase) MarkNG(ctx context.Context, sn string, processID int64, operatorID int64, reason string, idempotencyKey string) error {
	locked, err := uc.acquireLock(ctx, sn)
	if err != nil {
		return fmt.Errorf("mark_ng: %w", err)
	}
	if !locked {
		return ErrSNLockFailed
	}
	defer uc.releaseLock(ctx, sn)

	if idempotencyKey != "" {
		exists, err := uc.processLogRepo.ExistsByIdempotencyKey(ctx, idempotencyKey)
		if err != nil {
			return fmt.Errorf("mark_ng: %w", err)
		}
		if exists {
			return ErrDuplicateReq
		}
	}

	s, err := uc.snStatusRepo.FindBySN(ctx, sn)
	if err != nil {
		return fmt.Errorf("mark_ng: %w", err)
	}
	if s == nil {
		return ErrSNNotFound
	}
	if s.CurrentProcessID != processID {
		return ErrAntiJump
	}
	if !s.Status.IsValidTransition(StatusNG) {
		return ErrInvalidStatus
	}

	now := time.Now()
	affected, err := uc.snStatusRepo.UpdateStatus(ctx, s.ID, StatusNG, nil, &now, operatorID, reason, s.Version)
	if err != nil {
		return fmt.Errorf("mark_ng: %w", err)
	}
	if affected == 0 {
		return ErrVersionConflict
	}

	log := &ProcessLog{
		TenantID:       s.TenantID,
		SN:             sn,
		RouteID:        s.RouteID,
		ProcessID:      processID,
		FromStatus:     s.Status,
		ToStatus:       StatusNG,
		Action:         "ng",
		OperatorID:     operatorID,
		Remark:         reason,
		IdempotencyKey: idempotencyKey,
	}
	if err := uc.processLogRepo.Insert(ctx, log); err != nil {
		return fmt.Errorf("mark_ng: insert log: %w", err)
	}

	go uc.sendNGAlert(context.Background(), sn, processID, "", reason, s.TenantID)
	return nil
}

// GetStatus returns the current SN status and related log history.
func (uc *ProcessUsecase) GetStatus(ctx context.Context, sn string) (*SNStatus, error) {
	s, err := uc.snStatusRepo.FindBySN(ctx, sn)
	if err != nil {
		return nil, fmt.Errorf("get_status: %w", err)
	}
	return s, nil
}

// fetchEqpData calls data-center to retrieve equipment data for the SN at the given process step.
func (uc *ProcessUsecase) fetchEqpData(ctx context.Context, sn string, processID int64) *string {
	url := fmt.Sprintf("%s/api/v1/device/data?sn=%s&process_id=%d", uc.svcCfg.DataCenterURL, sn, processID)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Printf("[process-engine] fetchEqpData: create request failed: sn=%s processID=%d err=%v", sn, processID, err)
		return nil
	}
	resp, err := uc.httpClient.Do(req)
	if err != nil {
		log.Printf("[process-engine] fetchEqpData: HTTP call failed: sn=%s processID=%d err=%v", sn, processID, err)
		return nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	s := string(body)
	return &s
}

// isNG parses equipment data to determine if the result is NG.
func (uc *ProcessUsecase) isNG(data *string) (bool, string) {
	if data == nil || *data == "" {
		return false, ""
	}
	var envelope struct {
		Data *struct {
			IsNG    bool   `json:"is_ng"`
			NGReason string `json:"ng_reason"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(*data), &envelope); err != nil {
		return false, ""
	}
	if envelope.Data != nil && envelope.Data.IsNG {
		return true, envelope.Data.NGReason
	}
	return false, ""
}

// sendNGAlert sends a fire-and-forget NG alert to notification-center.
func (uc *ProcessUsecase) sendNGAlert(ctx context.Context, sn string, processID int64, processName, reason string, tenantID int64) {
	payload := map[string]interface{}{
		"type":      "ng_alert",
		"tenant_id": tenantID,
		"sn":        sn,
		"process_id": processID,
		"reason":    reason,
	}
	if processName != "" {
		payload["process_name"] = processName
	}
	body, _ := json.Marshal(payload)
	url := fmt.Sprintf("%s/api/v1/notification/send", uc.svcCfg.NotificationCenterURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		log.Printf("[process-engine] sendNGAlert: create request failed: sn=%s err=%v", sn, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if _, err := uc.httpClient.Do(req); err != nil {
		log.Printf("[process-engine] sendNGAlert: HTTP call failed: sn=%s err=%v", sn, err)
	}
}
