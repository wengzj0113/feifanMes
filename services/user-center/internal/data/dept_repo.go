package data

import (
	"context"
	"errors"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type deptRepo struct {
	data *Data
	log  *log.Helper
}

// NewDeptRepo creates a new biz.DeptRepo implementation.
func NewDeptRepo(data *Data, logger log.Logger) biz.DeptRepo {
	return &deptRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *deptRepo) Create(ctx context.Context, d *biz.Dept) error {
	return r.data.DB.WithContext(ctx).Create(d).Error
}

func (r *deptRepo) Update(ctx context.Context, d *biz.Dept) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.Dept{}).
		Where("id = ? AND version = ?", d.ID, d.Version).
		Updates(map[string]interface{}{
			"dept_name":     d.DeptName,
			"dept_code":     d.DeptCode,
			"parent_id":     d.ParentId,
			"dept_level":    d.DeptLevel,
			"dept_type":     d.DeptType,
			"sort_order":    d.SortOrder,
			"status":        d.Status,
			"head_user_id":  d.HeadUserId,
			"contact_phone": d.ContactPhone,
			"location":      d.Location,
			"version":       d.Version + 1,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUpdateConflict
	}
	d.Version++
	return nil
}

func (r *deptRepo) Delete(ctx context.Context, id int64) error {
	result := r.data.DB.WithContext(ctx).Delete(&biz.Dept{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *deptRepo) FindById(ctx context.Context, id int64) (*biz.Dept, error) {
	var d biz.Dept
	err := r.data.DB.WithContext(ctx).
		Where("id = ?", id).
		First(&d).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *deptRepo) List(ctx context.Context, tenantId int64) ([]*biz.Dept, error) {
	var depts []*biz.Dept
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ?", tenantId).
		Order("sort_order ASC, id ASC").
		Find(&depts).Error
	if err != nil {
		return nil, err
	}
	return depts, nil
}

func (r *deptRepo) FindChildren(ctx context.Context, parentId int64) ([]*biz.Dept, error) {
	var depts []*biz.Dept
	err := r.data.DB.WithContext(ctx).
		Where("parent_id = ?", parentId).
		Order("sort_order ASC, id ASC").
		Find(&depts).Error
	if err != nil {
		return nil, err
	}
	return depts, nil
}
