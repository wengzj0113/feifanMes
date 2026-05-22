package data

import (
	"context"
	"errors"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type tenantRepo struct {
	data *Data
	log  *log.Helper
}

// NewTenantRepo creates a new biz.TenantRepo implementation.
func NewTenantRepo(data *Data, logger log.Logger) biz.TenantRepo {
	return &tenantRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *tenantRepo) Create(ctx context.Context, t *biz.Tenant) error {
	return wrapDuplicateError(
		r.data.DB.WithContext(ctx).Create(t).Error,
		biz.ErrTenantCodeExists,
	)
}

func (r *tenantRepo) Update(ctx context.Context, t *biz.Tenant) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.Tenant{}).
		Where("id = ? AND version = ?", t.ID, t.Version).
		Updates(map[string]interface{}{
			"tenant_name": t.TenantName,
			"contact":     t.Contact,
			"phone":       t.Phone,
			"status":      t.Status,
			"version":     t.Version + 1,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUpdateConflict
	}
	t.Version++
	return nil
}

func (r *tenantRepo) FindById(ctx context.Context, id int64) (*biz.Tenant, error) {
	var t biz.Tenant
	err := r.data.DB.WithContext(ctx).
		Where("id = ?", id).
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepo) FindByCode(ctx context.Context, code string) (*biz.Tenant, error) {
	var t biz.Tenant
	err := r.data.DB.WithContext(ctx).
		Where("tenant_code = ?", code).
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepo) List(ctx context.Context, page, pageSize int32) ([]*biz.Tenant, int32, error) {
	var tenants []*biz.Tenant
	var total int64

	query := r.data.DB.WithContext(ctx).Model(&biz.Tenant{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := int((page - 1) * pageSize)
	if err := query.Offset(offset).Limit(int(pageSize)).Order("id ASC").Find(&tenants).Error; err != nil {
		return nil, 0, err
	}

	return tenants, int32(total), nil
}
