package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"feifanMES/services/process-engine/internal/conf"
)

// -- Mock types --

type mockRedisClient struct {
	mu       sync.Mutex
	locks    map[string]bool
	setNXErr error
	delErr   error
}

func newMockRedisClient() *mockRedisClient {
	return &mockRedisClient{locks: make(map[string]bool)}
}

func (m *mockRedisClient) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.setNXErr != nil {
		return false, m.setNXErr
	}
	if m.locks[key] {
		return false, nil
	}
	m.locks[key] = true
	return true, nil
}

func (m *mockRedisClient) Del(ctx context.Context, keys ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.delErr != nil {
		return m.delErr
	}
	for _, k := range keys {
		delete(m.locks, k)
	}
	return nil
}

type mockRouteRepo struct {
	routes map[int64]*Route
}

func newMockRouteRepo() *mockRouteRepo {
	return &mockRouteRepo{routes: make(map[int64]*Route)}
}

func (m *mockRouteRepo) FindByID(ctx context.Context, id int64) (*Route, error) {
	if r, ok := m.routes[id]; ok {
		return r, nil
	}
	return nil, nil
}

type mockProcessRepo struct {
	steps    map[int64]*ProcessStep
	bySeqKey map[string]*ProcessStep
}

func newMockProcessRepo() *mockProcessRepo {
	return &mockProcessRepo{
		steps:    make(map[int64]*ProcessStep),
		bySeqKey: make(map[string]*ProcessStep),
	}
}

func (m *mockProcessRepo) FindByID(ctx context.Context, id int64) (*ProcessStep, error) {
	if s, ok := m.steps[id]; ok {
		return s, nil
	}
	return nil, nil
}

func (m *mockProcessRepo) ListByRouteID(ctx context.Context, routeID int64) ([]*ProcessStep, error) {
	var result []*ProcessStep
	for _, s := range m.steps {
		if s.RouteID == routeID {
			result = append(result, s)
		}
	}
	return result, nil
}

func (m *mockProcessRepo) FindByRouteAndSeq(ctx context.Context, routeID int64, seqOrder int) (*ProcessStep, error) {
	key := fmt.Sprintf("%d:%d", routeID, seqOrder)
	if s, ok := m.bySeqKey[key]; ok {
		return s, nil
	}
	return nil, nil
}

type mockSNStatusRepo struct {
	mu       sync.Mutex
	records  map[string]*SNStatus
	seq      int64
	beginErr error
	updateStatusFunc  func(ctx context.Context, id int64, status ProcessStatus, startedAt, completedAt *time.Time, operatorID int64, ngReason string, version int) (int64, error)
	updateProcessFunc func(ctx context.Context, id int64, processID int64, seqOrder int, status ProcessStatus, version int) (int64, error)
}

func newMockSNStatusRepo() *mockSNStatusRepo {
	return &mockSNStatusRepo{records: make(map[string]*SNStatus)}
}

func (m *mockSNStatusRepo) FindBySN(ctx context.Context, sn string) (*SNStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.records[sn]; ok {
		cp := *s
		return &cp, nil
	}
	return nil, nil
}

func (m *mockSNStatusRepo) Create(ctx context.Context, s *SNStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	s.ID = m.seq
	cp := *s
	m.records[s.SN] = &cp
	return nil
}

func (m *mockSNStatusRepo) UpdateStatus(ctx context.Context, id int64, status ProcessStatus, startedAt, completedAt *time.Time, operatorID int64, ngReason string, version int) (int64, error) {
	if m.updateStatusFunc != nil {
		return m.updateStatusFunc(ctx, id, status, startedAt, completedAt, operatorID, ngReason, version)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.records {
		if s.ID == id && s.Version == version {
			s.Status = status
			s.Version++
			if startedAt != nil {
				s.StartedAt = startedAt
			}
			if completedAt != nil {
				s.CompletedAt = completedAt
			}
			s.NGReason = ngReason
			s.OperatorID = operatorID
			return 1, nil
		}
	}
	return 0, nil
}

func (m *mockSNStatusRepo) UpdateProcess(ctx context.Context, id int64, processID int64, seqOrder int, status ProcessStatus, version int) (int64, error) {
	if m.updateProcessFunc != nil {
		return m.updateProcessFunc(ctx, id, processID, seqOrder, status, version)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.records {
		if s.ID == id && s.Version == version {
			s.CurrentProcessID = processID
			s.CurrentSeqOrder = seqOrder
			s.Status = status
			s.Version++
			return 1, nil
		}
	}
	return 0, nil
}

func (m *mockSNStatusRepo) BeginTx(ctx context.Context) (context.Context, Tx, error) {
	if m.beginErr != nil {
		return nil, nil, m.beginErr
	}
	return ctx, &mockTx{}, nil
}

type mockTx struct {
	committed  bool
	rolledBack bool
	commitErr  error
}

func (m *mockTx) Commit() error {
	m.committed = true
	return m.commitErr
}

func (m *mockTx) Rollback() error {
	m.rolledBack = true
	return nil
}

type mockProcessLogRepo struct {
	mu             sync.Mutex
	logs           []*ProcessLog
	idempotencySet map[string]bool
	insertErr      error
}

func newMockProcessLogRepo() *mockProcessLogRepo {
	return &mockProcessLogRepo{idempotencySet: make(map[string]bool)}
}

func (m *mockProcessLogRepo) Insert(ctx context.Context, log *ProcessLog) error {
	if m.insertErr != nil {
		return m.insertErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	log.ID = int64(len(m.logs) + 1)
	log.CreatedAt = time.Now()
	m.logs = append(m.logs, log)
	if log.IdempotencyKey != "" {
		m.idempotencySet[log.IdempotencyKey] = true
	}
	return nil
}

func (m *mockProcessLogRepo) ListBySN(ctx context.Context, sn string) ([]*ProcessLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*ProcessLog
	for _, l := range m.logs {
		if l.SN == sn {
			result = append(result, l)
		}
	}
	return result, nil
}

func (m *mockProcessLogRepo) ExistsByIdempotencyKey(ctx context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.idempotencySet[key], nil
}

// -- Helper to build a usecase with mocks --

func buildUsecase() (*ProcessUsecase, *mockSNStatusRepo, *mockProcessRepo, *mockProcessLogRepo, *mockRedisClient) {
	routeRepo := newMockRouteRepo()
	processRepo := newMockProcessRepo()
	snRepo := newMockSNStatusRepo()
	logRepo := newMockProcessLogRepo()
	rdb := newMockRedisClient()
	svcCfg := &conf.Service{
		DataCenterURL:         "http://localhost:9001",
		NotificationCenterURL: "http://localhost:9002",
	}
	uc := NewProcessUsecase(routeRepo, processRepo, snRepo, logRepo, rdb, svcCfg)
	return uc, snRepo, processRepo, logRepo, rdb
}

// -- Checkin tests --

func TestProcessUsecase_Checkin(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo)
		sn        string
		processID int64
		wantErr   error
	}{
		{
			name: "SN not found",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				// no records
			},
			sn:      "SN001",
			wantErr: ErrSNNotFound,
		},
		{
			name: "process not found",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusReady,
				}
			},
			sn:        "SN001",
			processID: 999,
			wantErr:   ErrProcessNotFound,
		},
		{
			name: "anti-jump: wrong process",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusReady,
				}
				processRepo.steps[20] = &ProcessStep{ID: 20, ProcessName: "Step2"}
			},
			sn:        "SN001",
			processID: 20,
			wantErr:   ErrAntiJump,
		},
		{
			name: "invalid status - StatusRunning",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusRunning,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrInvalidStatus,
		},
		{
			name: "invalid status - StatusDone",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusDone,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrInvalidStatus,
		},
		{
			name: "invalid status - StatusNG",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusNG,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrInvalidStatus,
		},
		{
			name: "success with StatusReady",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusReady,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   nil,
		},
		{
			name: "success with StatusRework",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusRework,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, snRepo, processRepo, _, _ := buildUsecase()
			tt.setup(snRepo, processRepo)

			err := uc.Checkin(context.Background(), tt.sn, tt.processID, 1)
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// -- Start tests --

func TestProcessUsecase_Start(t *testing.T) {
	tests := []struct {
		name           string
		setup          func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient)
		sn             string
		processID      int64
		idempotencyKey string
		wantErr        error
	}{
		{
			name: "lock failure",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				rdb.locks["sn:lock:SN001"] = true
			},
			sn:      "SN001",
			wantErr: ErrSNLockFailed,
		},
		{
			name: "duplicate request",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				logRepo.idempotencySet["key-123"] = true
			},
			sn:             "SN001",
			idempotencyKey: "key-123",
			wantErr:        ErrDuplicateReq,
		},
		{
			name: "SN not found",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				// no records
			},
			sn:      "SN001",
			wantErr: ErrSNNotFound,
		},
		{
			name: "anti-jump",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusReady, Version: 0,
				}
			},
			sn:        "SN001",
			processID: 20,
			wantErr:   ErrAntiJump,
		},
		{
			name: "invalid status transition - StatusDone to Running",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusDone, Version: 0,
				}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrInvalidStatus,
		},
		{
			name: "process not found after SN check",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusReady, Version: 0,
				}
				// process 10 not in processRepo
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrProcessNotFound,
		},
		{
			name: "version conflict",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusReady, Version: 5,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
				snRepo.updateStatusFunc = func(ctx context.Context, id int64, status ProcessStatus, startedAt, completedAt *time.Time, operatorID int64, ngReason string, version int) (int64, error) {
					return 0, nil
				}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrVersionConflict,
		},
		{
			name: "success",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, TenantID: 1, SN: "SN001", RouteID: 100, CurrentProcessID: 10, Status: StatusReady, Version: 0,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   nil,
		},
		{
			name: "success with idempotency key",
			setup: func(snRepo *mockSNStatusRepo, processRepo *mockProcessRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, TenantID: 1, SN: "SN001", RouteID: 100, CurrentProcessID: 10, Status: StatusReady, Version: 0,
				}
				processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
			},
			sn:             "SN001",
			processID:      10,
			idempotencyKey: "unique-key-456",
			wantErr:        nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, snRepo, processRepo, logRepo, rdb := buildUsecase()
			tt.setup(snRepo, processRepo, logRepo, rdb)

			err := uc.Start(context.Background(), tt.sn, tt.processID, 1, tt.idempotencyKey)
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Verify status was updated
			sn := snRepo.records["SN001"]
			if sn.Status != StatusRunning {
				t.Errorf("expected StatusRunning, got %v", sn.Status)
			}
			if sn.StartedAt == nil {
				t.Error("expected StartedAt to be set")
			}

			// Verify log was inserted
			if len(logRepo.logs) == 0 {
				t.Fatal("expected at least one log entry")
			}
			lastLog := logRepo.logs[len(logRepo.logs)-1]
			if lastLog.Action != "start" {
				t.Errorf("expected action 'start', got %q", lastLog.Action)
			}
			if lastLog.ToStatus != StatusRunning {
				t.Errorf("expected ToStatus Running, got %v", lastLog.ToStatus)
			}

			// Verify idempotency key was recorded
			if tt.idempotencyKey != "" && lastLog.IdempotencyKey != tt.idempotencyKey {
				t.Errorf("expected idempotency key %q, got %q", tt.idempotencyKey, lastLog.IdempotencyKey)
			}
		})
	}
}

// -- Complete tests --

func TestProcessUsecase_Complete_AutoFlow(t *testing.T) {
	uc, snRepo, processRepo, logRepo, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
		CurrentProcessID: 10, CurrentSeqOrder: 1,
		Status: StatusRunning, Version: 0,
	}
	processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1", SeqOrder: 1}
	processRepo.steps[20] = &ProcessStep{ID: 20, ProcessName: "Step2", SeqOrder: 2}
	processRepo.bySeqKey["100:2"] = processRepo.steps[20]

	okJSON := `{"data": {"is_ng": false}}`
	result, err := uc.Complete(context.Background(), "SN001", 10, 1, &okJSON, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ToProcessID != 20 {
		t.Errorf("expected ToProcessID 20, got %d", result.ToProcessID)
	}
	if result.ToSeqOrder != 2 {
		t.Errorf("expected ToSeqOrder 2, got %d", result.ToSeqOrder)
	}
	if result.ToStatus != StatusReady {
		t.Errorf("expected ToStatus Ready, got %v", result.ToStatus)
	}
	if result.ProcessName != "Step2" {
		t.Errorf("expected ProcessName 'Step2', got %q", result.ProcessName)
	}
	if result.IsCompleted {
		t.Error("expected IsCompleted false")
	}
	if result.IsNG {
		t.Error("expected IsNG false")
	}

	// Verify SN status updated to next step
	sn := snRepo.records["SN001"]
	if sn.CurrentProcessID != 20 {
		t.Errorf("expected CurrentProcessID 20, got %d", sn.CurrentProcessID)
	}
	if sn.Status != StatusReady {
		t.Errorf("expected StatusReady, got %v", sn.Status)
	}

	// Verify log
	if len(logRepo.logs) == 0 {
		t.Fatal("expected log entry")
	}
	lastLog := logRepo.logs[len(logRepo.logs)-1]
	if lastLog.Action != "complete" {
		t.Errorf("expected action 'complete', got %q", lastLog.Action)
	}
}

func TestProcessUsecase_Complete_AllDone(t *testing.T) {
	uc, snRepo, processRepo, logRepo, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
		CurrentProcessID: 10, CurrentSeqOrder: 3,
		Status: StatusRunning, Version: 0,
	}
	processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "FinalStep", SeqOrder: 3}
	// No next step in bySeqKey

	okJSON := `{"data": {"is_ng": false}}`
	result, err := uc.Complete(context.Background(), "SN001", 10, 1, &okJSON, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsCompleted {
		t.Error("expected IsCompleted true")
	}
	if result.ToStatus != StatusDone {
		t.Errorf("expected ToStatus Done, got %v", result.ToStatus)
	}
	if result.IsNG {
		t.Error("expected IsNG false")
	}

	sn := snRepo.records["SN001"]
	if sn.Status != StatusDone {
		t.Errorf("expected StatusDone, got %v", sn.Status)
	}

	if len(logRepo.logs) == 0 {
		t.Fatal("expected log entry")
	}
	lastLog := logRepo.logs[len(logRepo.logs)-1]
	if lastLog.Remark != "所有工序完成" {
		t.Errorf("expected remark '所有工序完成', got %q", lastLog.Remark)
	}
}

func TestProcessUsecase_Complete_NGFromEquipment(t *testing.T) {
	uc, snRepo, processRepo, logRepo, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
		CurrentProcessID: 10, CurrentSeqOrder: 1,
		Status: StatusRunning, Version: 0,
	}
	processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}

	ngJSON := `{"data": {"is_ng": true, "ng_reason": "dimension out of spec"}}`
	result, err := uc.Complete(context.Background(), "SN001", 10, 1, &ngJSON, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsNG {
		t.Error("expected IsNG true")
	}
	if result.ToStatus != StatusNG {
		t.Errorf("expected ToStatus NG, got %v", result.ToStatus)
	}

	sn := snRepo.records["SN001"]
	if sn.Status != StatusNG {
		t.Errorf("expected StatusNG, got %v", sn.Status)
	}
	if sn.NGReason != "dimension out of spec" {
		t.Errorf("expected NGReason 'dimension out of spec', got %q", sn.NGReason)
	}

	if len(logRepo.logs) == 0 {
		t.Fatal("expected log entry")
	}
	lastLog := logRepo.logs[len(logRepo.logs)-1]
	if lastLog.Action != "ng" {
		t.Errorf("expected action 'ng', got %q", lastLog.Action)
	}
}

func TestProcessUsecase_Complete_VersionConflict(t *testing.T) {
	uc, snRepo, processRepo, _, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, SN: "SN001", RouteID: 100,
		CurrentProcessID: 10, CurrentSeqOrder: 1,
		Status: StatusRunning, Version: 0,
	}
	processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}

	snRepo.updateStatusFunc = func(ctx context.Context, id int64, status ProcessStatus, startedAt, completedAt *time.Time, operatorID int64, ngReason string, version int) (int64, error) {
		return 0, nil
	}

	okJSON := `{"data": {"is_ng": false}}`
	_, err := uc.Complete(context.Background(), "SN001", 10, 1, &okJSON, "")
	if !errors.Is(err, ErrVersionConflict) {
		t.Errorf("expected ErrVersionConflict, got %v", err)
	}
}

func TestProcessUsecase_Complete_TxBeginError(t *testing.T) {
	uc, snRepo, _, _, _ := buildUsecase()

	snRepo.beginErr = errors.New("db connection lost")

	_, err := uc.Complete(context.Background(), "SN001", 10, 1, nil, "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestProcessUsecase_Complete_LockFailure(t *testing.T) {
	uc, _, _, _, rdb := buildUsecase()

	rdb.locks["sn:lock:SN001"] = true

	_, err := uc.Complete(context.Background(), "SN001", 10, 1, nil, "")
	if !errors.Is(err, ErrSNLockFailed) {
		t.Errorf("expected ErrSNLockFailed, got %v", err)
	}
}

func TestProcessUsecase_Complete_DuplicateRequest(t *testing.T) {
	uc, _, _, logRepo, _ := buildUsecase()

	logRepo.idempotencySet["dup-key"] = true

	_, err := uc.Complete(context.Background(), "SN001", 10, 1, nil, "dup-key")
	if !errors.Is(err, ErrDuplicateReq) {
		t.Errorf("expected ErrDuplicateReq, got %v", err)
	}
}

func TestProcessUsecase_Complete_SNNotFound(t *testing.T) {
	uc, _, _, _, _ := buildUsecase()

	_, err := uc.Complete(context.Background(), "SN001", 10, 1, nil, "")
	if !errors.Is(err, ErrSNNotFound) {
		t.Errorf("expected ErrSNNotFound, got %v", err)
	}
}

func TestProcessUsecase_Complete_AntiJump(t *testing.T) {
	uc, snRepo, _, _, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusRunning,
	}

	_, err := uc.Complete(context.Background(), "SN001", 20, 1, nil, "")
	if !errors.Is(err, ErrAntiJump) {
		t.Errorf("expected ErrAntiJump, got %v", err)
	}
}

func TestProcessUsecase_Complete_InvalidStatus(t *testing.T) {
	uc, snRepo, _, _, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusReady,
	}

	_, err := uc.Complete(context.Background(), "SN001", 10, 1, nil, "")
	if !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("expected ErrInvalidStatus, got %v", err)
	}
}

func TestProcessUsecase_Complete_NilEqpData_FetchesFromDC(t *testing.T) {
	// Start a test HTTP server that returns NG data
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data": {"is_ng": true, "ng_reason": "from DC"}}`)
	}))
	defer srv.Close()

	routeRepo := newMockRouteRepo()
	processRepo := newMockProcessRepo()
	snRepo := newMockSNStatusRepo()
	logRepo := newMockProcessLogRepo()
	rdb := newMockRedisClient()
	svcCfg := &conf.Service{
		DataCenterURL:         srv.URL,
		NotificationCenterURL: "http://localhost:9002",
	}
	uc := NewProcessUsecase(routeRepo, processRepo, snRepo, logRepo, rdb, svcCfg)

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
		CurrentProcessID: 10, CurrentSeqOrder: 1,
		Status: StatusRunning, Version: 0,
	}
	processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}

	result, err := uc.Complete(context.Background(), "SN001", 10, 1, nil, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsNG {
		t.Error("expected IsNG true from DC data")
	}
}

func TestProcessUsecase_Complete_InsertLogError(t *testing.T) {
	uc, snRepo, processRepo, logRepo, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
		CurrentProcessID: 10, CurrentSeqOrder: 3,
		Status: StatusRunning, Version: 0,
	}
	processRepo.steps[10] = &ProcessStep{ID: 10, ProcessName: "Step1"}
	logRepo.insertErr = errors.New("disk full")

	okJSON := `{"data": {"is_ng": false}}`
	_, err := uc.Complete(context.Background(), "SN001", 10, 1, &okJSON, "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// -- MarkNG tests --

func TestProcessUsecase_MarkNG(t *testing.T) {
	tests := []struct {
		name           string
		setup          func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient)
		sn             string
		processID      int64
		reason         string
		idempotencyKey string
		wantErr        error
	}{
		{
			name: "lock failure",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				rdb.locks["sn:lock:SN001"] = true
			},
			sn:      "SN001",
			wantErr: ErrSNLockFailed,
		},
		{
			name: "duplicate request",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				logRepo.idempotencySet["ng-dup"] = true
			},
			sn:             "SN001",
			idempotencyKey: "ng-dup",
			wantErr:        ErrDuplicateReq,
		},
		{
			name: "SN not found",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {},
			sn:   "SN001",
			wantErr: ErrSNNotFound,
		},
		{
			name: "anti-jump",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusRunning,
				}
			},
			sn:        "SN001",
			processID: 20,
			wantErr:   ErrAntiJump,
		},
		{
			name: "invalid status - StatusDone cannot transition to NG",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusDone,
				}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrInvalidStatus,
		},
		{
			name: "version conflict",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, SN: "SN001", CurrentProcessID: 10, Status: StatusRunning, Version: 5,
				}
				snRepo.updateStatusFunc = func(ctx context.Context, id int64, status ProcessStatus, startedAt, completedAt *time.Time, operatorID int64, ngReason string, version int) (int64, error) {
					return 0, nil
				}
			},
			sn:        "SN001",
			processID: 10,
			wantErr:   ErrVersionConflict,
		},
		{
			name: "success from Running",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
					CurrentProcessID: 10, Status: StatusRunning, Version: 0,
				}
			},
			sn:        "SN001",
			processID: 10,
			reason:    "visual defect",
			wantErr:   nil,
		},
		{
			name: "invalid status - StatusReady cannot transition to NG",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
					CurrentProcessID: 10, Status: StatusReady, Version: 0,
				}
			},
			sn:        "SN001",
			processID: 10,
			reason:    "operator decision",
			wantErr:   ErrInvalidStatus,
		},
		{
			name: "success from Rework",
			setup: func(snRepo *mockSNStatusRepo, logRepo *mockProcessLogRepo, rdb *mockRedisClient) {
				snRepo.records["SN001"] = &SNStatus{
					ID: 1, TenantID: 1, SN: "SN001", RouteID: 100,
					CurrentProcessID: 10, Status: StatusRework, Version: 0,
				}
			},
			sn:        "SN001",
			processID: 10,
			reason:    "still failing",
			wantErr:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, snRepo, _, logRepo, rdb := buildUsecase()
			tt.setup(snRepo, logRepo, rdb)

			err := uc.MarkNG(context.Background(), tt.sn, tt.processID, 1, tt.reason, tt.idempotencyKey)
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			sn := snRepo.records[tt.sn]
			if sn.Status != StatusNG {
				t.Errorf("expected StatusNG, got %v", sn.Status)
			}
			if sn.NGReason != tt.reason {
				t.Errorf("expected NGReason %q, got %q", tt.reason, sn.NGReason)
			}

			if len(logRepo.logs) == 0 {
				t.Fatal("expected log entry")
			}
			lastLog := logRepo.logs[len(logRepo.logs)-1]
			if lastLog.Action != "ng" {
				t.Errorf("expected action 'ng', got %q", lastLog.Action)
			}
			if lastLog.ToStatus != StatusNG {
				t.Errorf("expected ToStatus NG, got %v", lastLog.ToStatus)
			}
		})
	}
}

// -- isNG tests --

func TestProcessUsecase_isNG(t *testing.T) {
	uc, _, _, _, _ := buildUsecase()

	tests := []struct {
		name     string
		data     *string
		wantNG   bool
		wantReason string
	}{
		{
			name:       "nil data",
			data:       nil,
			wantNG:     false,
			wantReason: "",
		},
		{
			name:       "empty string",
			data:       strPtr(""),
			wantNG:     false,
			wantReason: "",
		},
		{
			name:       "valid NG JSON",
			data:       strPtr(`{"data": {"is_ng": true, "ng_reason": "out of tolerance"}}`),
			wantNG:     true,
			wantReason: "out of tolerance",
		},
		{
			name:       "valid OK JSON",
			data:       strPtr(`{"data": {"is_ng": false}}`),
			wantNG:     false,
			wantReason: "",
		},
		{
			name:       "NG with empty reason",
			data:       strPtr(`{"data": {"is_ng": true, "ng_reason": ""}}`),
			wantNG:     true,
			wantReason: "",
		},
		{
			name:       "malformed JSON",
			data:       strPtr(`{not valid json`),
			wantNG:     false,
			wantReason: "",
		},
		{
			name:       "JSON with no data field",
			data:       strPtr(`{"other": "value"}`),
			wantNG:     false,
			wantReason: "",
		},
		{
			name:       "JSON with null data",
			data:       strPtr(`{"data": null}`),
			wantNG:     false,
			wantReason: "",
		},
		{
			name:       "data is_ng false with reason (should not be NG)",
			data:       strPtr(`{"data": {"is_ng": false, "ng_reason": "ignored"}}`),
			wantNG:     false,
			wantReason: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotNG, gotReason := uc.isNG(tt.data)
			if gotNG != tt.wantNG {
				t.Errorf("isNG() ng = %v, want %v", gotNG, tt.wantNG)
			}
			if gotReason != tt.wantReason {
				t.Errorf("isNG() reason = %q, want %q", gotReason, tt.wantReason)
			}
		})
	}
}

// -- GetStatus tests --

func TestProcessUsecase_GetStatus(t *testing.T) {
	uc, snRepo, _, _, _ := buildUsecase()

	snRepo.records["SN001"] = &SNStatus{
		ID: 1, SN: "SN001", Status: StatusRunning,
	}

	s, err := uc.GetStatus(context.Background(), "SN001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.SN != "SN001" {
		t.Errorf("expected SN 'SN001', got %q", s.SN)
	}
	if s.Status != StatusRunning {
		t.Errorf("expected StatusRunning, got %v", s.Status)
	}
}

func TestProcessUsecase_GetStatus_NotFound(t *testing.T) {
	uc, _, _, _, _ := buildUsecase()

	s, err := uc.GetStatus(context.Background(), "UNKNOWN")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s != nil {
		t.Errorf("expected nil, got %+v", s)
	}
}

// -- NewProcessUsecase constructor test --

func TestNewProcessUsecase(t *testing.T) {
	uc, _, _, _, _ := buildUsecase()
	if uc == nil {
		t.Fatal("expected non-nil ProcessUsecase")
	}
	if uc.httpClient == nil {
		t.Error("expected non-nil httpClient")
	}
	if uc.httpClient.Timeout != 10*time.Second {
		t.Errorf("expected timeout 10s, got %v", uc.httpClient.Timeout)
	}
}

// -- Helper --

func strPtr(s string) *string {
	return &s
}

// -- Ensure JSON marshal/unmarshal for CompleteResult works --

func TestCompleteResult_JSON(t *testing.T) {
	r := CompleteResult{
		SN:            "SN001",
		FromProcessID: 10,
		ToProcessID:   20,
		ToSeqOrder:    2,
		ToStatus:      StatusReady,
		ProcessName:   "Step2",
		IsCompleted:   false,
		IsNG:          false,
	}

	data, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var r2 CompleteResult
	if err := json.Unmarshal(data, &r2); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if r2.SN != r.SN || r2.ToProcessID != r.ToProcessID || r2.IsNG != r.IsNG {
		t.Errorf("round-trip mismatch: %+v vs %+v", r, r2)
	}
}
