package data

import (
	"context"
	"fmt"

	"feifanMES/services/process-engine/internal/biz"

	"gorm.io/gorm"
)

type processStepModel struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID    int64  `gorm:"column:tenant_id;not null"`
	RouteID     int64  `gorm:"column:route_id;not null"`
	SeqOrder    int    `gorm:"column:seq_order;not null"`
	ProcessCode string `gorm:"column:process_code;type:varchar(64);not null"`
	ProcessName string `gorm:"column:process_name;type:varchar(200);not null"`
	DeviceType  string `gorm:"column:device_type;type:varchar(64);not null;default:''"`
	TimeoutSec  int    `gorm:"column:timeout_sec;not null;default:0"`
	Remark      string `gorm:"column:remark;type:varchar(500);not null;default:''"`
}

func (processStepModel) TableName() string { return "process_step" }

func processStepToDomain(m *processStepModel) *biz.ProcessStep {
	if m == nil {
		return nil
	}
	return &biz.ProcessStep{
		ID:          m.ID,
		TenantID:    m.TenantID,
		RouteID:     m.RouteID,
		SeqOrder:    m.SeqOrder,
		ProcessCode: m.ProcessCode,
		ProcessName: m.ProcessName,
		DeviceType:  m.DeviceType,
		TimeoutSec:  m.TimeoutSec,
		Remark:      m.Remark,
	}
}

type processRepo struct {
	data *Data
}

func NewProcessRepo(d *Data) biz.ProcessRepo {
	return &processRepo{data: d}
}

func (r *processRepo) FindByID(ctx context.Context, id int64) (*biz.ProcessStep, error) {
	var m processStepModel
	err := r.data.DB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find process: %w", err)
	}
	return processStepToDomain(&m), nil
}

func (r *processRepo) ListByRouteID(ctx context.Context, routeID int64) ([]*biz.ProcessStep, error) {
	var rows []processStepModel
	err := r.data.DB(ctx).Where("route_id = ?", routeID).Order("seq_order ASC").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list process by route: %w", err)
	}
	out := make([]*biz.ProcessStep, 0, len(rows))
	for i := range rows {
		out = append(out, processStepToDomain(&rows[i]))
	}
	return out, nil
}

func (r *processRepo) FindByRouteAndSeq(ctx context.Context, routeID int64, seqOrder int) (*biz.ProcessStep, error) {
	var m processStepModel
	err := r.data.DB(ctx).Where("route_id = ? AND seq_order = ?", routeID, seqOrder).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find process by route and seq: %w", err)
	}
	return processStepToDomain(&m), nil
}
