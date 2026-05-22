package data

import (
	"context"
	"errors"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type userRepo struct {
	data *Data
	log  *log.Helper
}

// NewUserRepo creates a new biz.UserRepo implementation.
func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userRepo) Create(ctx context.Context, u *biz.User) error {
	return wrapDuplicateError(
		r.data.DB.WithContext(ctx).Create(u).Error,
		biz.ErrUsernameExists,
	)
}

func (r *userRepo) Update(ctx context.Context, u *biz.User) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.User{}).
		Where("id = ? AND version = ?", u.ID, u.Version).
		Updates(map[string]interface{}{
			"nickname": u.Nickname,
			"phone":    u.Phone,
			"email":    u.Email,
			"status":   u.Status,
			"dept_id":  u.DeptId,
			"version":  u.Version + 1,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUpdateConflict
	}
	u.Version++
	return nil
}

func (r *userRepo) FindById(ctx context.Context, id int64) (*biz.User, error) {
	var u biz.User
	err := r.data.DB.WithContext(ctx).
		Where("id = ?", id).
		First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByUsername(ctx context.Context, tenantId int64, username string) (*biz.User, error) {
	var u biz.User
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND username = ?", tenantId, username).
		First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) List(ctx context.Context, tenantId, deptId int64, page, pageSize int32) ([]*biz.User, int32, error) {
	var users []*biz.User
	var total int64

	query := r.data.DB.WithContext(ctx).Model(&biz.User{})
	if tenantId > 0 {
		query = query.Where("tenant_id = ?", tenantId)
	}
	if deptId > 0 {
		query = query.Where("dept_id = ?", deptId)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := int((page - 1) * pageSize)
	if err := query.Offset(offset).Limit(int(pageSize)).Order("id ASC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, int32(total), nil
}

func (r *userRepo) ResetPassword(ctx context.Context, userId int64, password string) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.User{}).
		Where("id = ?", userId).
		Update("password", password)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
