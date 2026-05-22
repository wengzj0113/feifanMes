package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/process-engine/internal/biz"
)

type processLogModel struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID       int64     `gorm:"column:tenant_id;not null"`
	SN             string    `gorm:"column:sn;type:varchar(128);not null;index"`
	RouteID        int64     `gorm:"column:route_id;not null"`
	ProcessID      int64     `gorm:"column:process_id;not null;index"`
	ProcessName    string    `gorm:"column:process_name;type:varchar(200);not null;default:''"`
	FromStatus     int8      `gorm:"column:from_status;not null"`
	ToStatus       int8      `gorm:"column:to_status;not null"`
	Action         string    `gorm:"column:action;type:varchar(32);not null"`
	OperatorID     int64     `gorm:"column:operator_id;not null;default:0"`
	EqpData        *string   `gorm:"column:eqp_data;type:json"`
	Remark         string    `gorm:"column:remark;type:varchar(500);not null;default:''"`
	IdempotencyKey string    `gorm:"column:idempotency_key;type:varchar(64);not null;default:'';index"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP(3)"`
}

func (processLogModel) TableName() string { return "process_log" }

func processLogToDomain(m *processLogModel) *biz.ProcessLog {
	return &biz.ProcessLog{
		ID:             m.ID,
		TenantID:       m.TenantID,
		SN:             m.SN,
		RouteID:        m.RouteID,
		ProcessID:      m.ProcessID,
		ProcessName:    m.ProcessName,
		FromStatus:     biz.ProcessStatus(m.FromStatus),
		ToStatus:       biz.ProcessStatus(m.ToStatus),
		Action:         m.Action,
		OperatorID:     m.OperatorID,
		EqpData:        m.EqpData,
		Remark:         m.Remark,
		IdempotencyKey: m.IdempotencyKey,
		CreatedAt:      m.CreatedAt,
	}
}

type processLogRepo struct {
	data *Data
}

func NewProcessLogRepo(d *Data) biz.ProcessLogRepo {
	return &processLogRepo{data: d}
}

func (r *processLogRepo) Insert(ctx context.Context, l *biz.ProcessLog) error {
	eqpStr := ""
	if l.EqpData != nil {
		eqpStr = *l.EqpData
	}
	m := &processLogModel{
		TenantID:       l.TenantID,
		SN:             l.SN,
		RouteID:        l.RouteID,
		ProcessID:      l.ProcessID,
		ProcessName:    l.ProcessName,
		FromStatus:     int8(l.FromStatus),
		ToStatus:       int8(l.ToStatus),
		Action:         l.Action,
		OperatorID:     l.OperatorID,
		EqpData:        &eqpStr,
		Remark:         l.Remark,
		IdempotencyKey: l.IdempotencyKey,
	}
	if err := r.data.DB(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("insert process_log: %w", err)
	}
	l.ID = m.ID
	return nil
}

func (r *processLogRepo) ListBySN(ctx context.Context, sn string) ([]*biz.ProcessLog, error) {
	var rows []processLogModel
	err := r.data.DB(ctx).Where("sn = ?", sn).Order("id ASC").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list process_log: %w", err)
	}
	out := make([]*biz.ProcessLog, 0, len(rows))
	for i := range rows {
		out = append(out, processLogToDomain(&rows[i]))
	}
	return out, nil
}

func (r *processLogRepo) ExistsByIdempotencyKey(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, nil
	}
	var cnt int64
	err := r.data.DB(ctx).Model(&processLogModel{}).Where("idempotency_key = ?", key).Count(&cnt).Error
	if err != nil {
		return false, fmt.Errorf("check idempotency: %w", err)
	}
	return cnt > 0, nil
}
