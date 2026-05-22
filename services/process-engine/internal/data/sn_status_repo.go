package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/process-engine/internal/biz"

	"gorm.io/gorm"
)

type snStatusModel struct {
	ID               int64      `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID         int64      `gorm:"column:tenant_id;not null"`
	SN               string     `gorm:"column:sn;type:varchar(128);uniqueIndex;not null"`
	RouteID          int64      `gorm:"column:route_id;not null"`
	CurrentProcessID int64      `gorm:"column:current_process_id;not null"`
	CurrentSeqOrder  int        `gorm:"column:current_seq_order;not null;default:0"`
	Status           int8       `gorm:"column:status;not null;default:0"`
	NGReason         string     `gorm:"column:ng_reason;type:varchar(500);not null;default:''"`
	ReworkCount      int        `gorm:"column:rework_count;not null;default:0"`
	StartedAt        *time.Time `gorm:"column:started_at"`
	CompletedAt      *time.Time `gorm:"column:completed_at"`
	OperatorID       int64      `gorm:"column:operator_id;not null;default:0"`
	Version          int        `gorm:"column:version;not null;default:0"`
}

func (snStatusModel) TableName() string { return "sn_status" }

func snStatusToDomain(m *snStatusModel) *biz.SNStatus {
	if m == nil {
		return nil
	}
	return &biz.SNStatus{
		ID:               m.ID,
		TenantID:         m.TenantID,
		SN:               m.SN,
		RouteID:          m.RouteID,
		CurrentProcessID: m.CurrentProcessID,
		CurrentSeqOrder:  m.CurrentSeqOrder,
		Status:           biz.ProcessStatus(m.Status),
		NGReason:         m.NGReason,
		ReworkCount:      m.ReworkCount,
		StartedAt:        m.StartedAt,
		CompletedAt:      m.CompletedAt,
		OperatorID:       m.OperatorID,
		Version:          m.Version,
	}
}

type snStatusRepo struct {
	data *Data
}

func NewSNStatusRepo(d *Data) biz.SNStatusRepo {
	return &snStatusRepo{data: d}
}

func (r *snStatusRepo) FindBySN(ctx context.Context, sn string) (*biz.SNStatus, error) {
	var m snStatusModel
	err := r.data.DB(ctx).Where("sn = ?", sn).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find sn_status: %w", err)
	}
	return snStatusToDomain(&m), nil
}

func (r *snStatusRepo) Create(ctx context.Context, s *biz.SNStatus) error {
	m := &snStatusModel{
		TenantID:         s.TenantID,
		SN:               s.SN,
		RouteID:          s.RouteID,
		CurrentProcessID: s.CurrentProcessID,
		CurrentSeqOrder:  s.CurrentSeqOrder,
		Status:           int8(s.Status),
		NGReason:         s.NGReason,
		ReworkCount:      s.ReworkCount,
		OperatorID:       s.OperatorID,
	}
	if err := r.data.DB(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("create sn_status: %w", err)
	}
	s.ID = m.ID
	s.Version = m.Version
	return nil
}

// UpdateStatus atomically updates SN status using optimistic lock on version.
// Returns rows affected (0 = version conflict).
func (r *snStatusRepo) UpdateStatus(ctx context.Context, id int64, status biz.ProcessStatus, startedAt, completedAt *time.Time, operatorID int64, ngReason string, version int) (int64, error) {
	updates := map[string]interface{}{
		"status":    int8(status),
		"version":   gorm.Expr("version + 1"),
		"ng_reason": ngReason,
	}
	if startedAt != nil {
		updates["started_at"] = *startedAt
	}
	if completedAt != nil {
		updates["completed_at"] = *completedAt
	}
	if operatorID > 0 {
		updates["operator_id"] = operatorID
	}

	result := r.data.DB(ctx).Model(&snStatusModel{}).
		Where("id = ? AND version = ?", id, version).
		Updates(updates)
	if result.Error != nil {
		return 0, fmt.Errorf("update sn_status: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// UpdateProcess transitions SN to the next process step.
func (r *snStatusRepo) UpdateProcess(ctx context.Context, id int64, processID int64, seqOrder int, status biz.ProcessStatus, version int) (int64, error) {
	result := r.data.DB(ctx).Model(&snStatusModel{}).
		Where("id = ? AND version = ?", id, version).
		Updates(map[string]interface{}{
			"current_process_id": processID,
			"current_seq_order":  seqOrder,
			"status":             int8(status),
			"version":            gorm.Expr("version + 1"),
		})
	if result.Error != nil {
		return 0, fmt.Errorf("update process transition: %w", result.Error)
	}
	return result.RowsAffected, nil
}

func (r *snStatusRepo) BeginTx(ctx context.Context) (context.Context, biz.Tx, error) {
	tx := r.data.db.Begin()
	if tx.Error != nil {
		return ctx, nil, fmt.Errorf("begin tx: %w", tx.Error)
	}
	ctx = injectTx(ctx, tx)
	return ctx, &gormTx{db: tx}, nil
}
