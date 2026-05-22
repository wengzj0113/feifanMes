package biz

import (
	"context"
	"errors"
	"time"
)

var (
	ErrSNNotFound      = errors.New("SN not found")
	ErrProcessNotFound = errors.New("process step not found")
	ErrAntiJump        = errors.New("anti-jump: SN is not at the requested process step")
	ErrInvalidStatus   = errors.New("invalid status transition for current SN state")
	ErrVersionConflict = errors.New("optimistic lock conflict, retry later")
	ErrDuplicateReq    = errors.New("duplicate request detected by idempotency key")
	ErrSNLockFailed    = errors.New("failed to acquire SN lock, concurrent operation in progress")
	ErrRouteNotFound   = errors.New("route not found")
)

type Route struct {
	ID       int64
	TenantID int64
	Name     string
	Version  int32
	IsActive bool
	Remark   string
}

type ProcessStep struct {
	ID          int64
	TenantID    int64
	RouteID     int64
	SeqOrder    int
	ProcessCode string
	ProcessName string
	DeviceType  string
	TimeoutSec  int
	Remark      string
}

type SNStatus struct {
	ID               int64
	TenantID         int64
	SN               string
	RouteID          int64
	CurrentProcessID int64
	CurrentSeqOrder  int
	Status           ProcessStatus
	NGReason         string
	ReworkCount      int
	StartedAt        *time.Time
	CompletedAt      *time.Time
	OperatorID       int64
	Version          int
}

type ProcessLog struct {
	ID             int64
	TenantID       int64
	SN             string
	RouteID        int64
	ProcessID      int64
	ProcessName    string
	FromStatus     ProcessStatus
	ToStatus       ProcessStatus
	Action         string
	OperatorID     int64
	EqpData        *string
	Remark         string
	IdempotencyKey string
	CreatedAt      time.Time
}

type CompleteResult struct {
	SN            string        `json:"sn"`
	FromProcessID int64         `json:"from_process_id"`
	ToProcessID   int64         `json:"to_process_id"`
	ToSeqOrder    int           `json:"to_seq_order"`
	ToStatus      ProcessStatus `json:"to_status"`
	ProcessName   string        `json:"process_name"`
	IsCompleted   bool          `json:"is_completed"`
	IsNG          bool          `json:"is_ng"`
}

type RouteRepo interface {
	FindByID(context.Context, int64) (*Route, error)
}

type ProcessRepo interface {
	FindByID(context.Context, int64) (*ProcessStep, error)
	ListByRouteID(context.Context, int64) ([]*ProcessStep, error)
	FindByRouteAndSeq(context.Context, int64, int) (*ProcessStep, error)
}

type SNStatusRepo interface {
	FindBySN(context.Context, string) (*SNStatus, error)
	Create(context.Context, *SNStatus) error
	UpdateStatus(ctx context.Context, id int64, status ProcessStatus, startedAt, completedAt *time.Time, operatorID int64, ngReason string, version int) (int64, error)
	UpdateProcess(ctx context.Context, id int64, processID int64, seqOrder int, status ProcessStatus, version int) (int64, error)
	BeginTx(context.Context) (context.Context, Tx, error)
}

type ProcessLogRepo interface {
	Insert(context.Context, *ProcessLog) error
	ListBySN(context.Context, string) ([]*ProcessLog, error)
	ExistsByIdempotencyKey(context.Context, string) (bool, error)
}

type Tx interface {
	Commit() error
	Rollback() error
}

type RedisLocker interface {
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	Del(ctx context.Context, keys ...string) error
}
