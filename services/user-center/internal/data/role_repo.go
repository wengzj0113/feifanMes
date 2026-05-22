package data

import (
	"context"
	"errors"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type roleRepo struct {
	data *Data
	log  *log.Helper
}

// NewRoleRepo creates a new biz.RoleRepo implementation.
func NewRoleRepo(data *Data, logger log.Logger) biz.RoleRepo {
	return &roleRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *roleRepo) Create(ctx context.Context, role *biz.Role) error {
	return wrapDuplicateError(
		r.data.DB.WithContext(ctx).Create(role).Error,
		biz.ErrRoleCodeExists,
	)
}

func (r *roleRepo) Update(ctx context.Context, role *biz.Role) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.Role{}).
		Where("id = ?", role.ID).
		Updates(map[string]interface{}{
			"role_name":   role.RoleName,
			"description": role.Description,
			"permissions": role.Permissions,
			"status":      role.Status,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *roleRepo) Delete(ctx context.Context, id int64) error {
	result := r.data.DB.WithContext(ctx).Delete(&biz.Role{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *roleRepo) FindByCode(ctx context.Context, tenantId int64, roleCode string) (*biz.Role, error) {
	var role biz.Role
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND role_code = ?", tenantId, roleCode).
		First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleRepo) List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*biz.Role, int32, error) {
	var roles []*biz.Role
	var total int64

	query := r.data.DB.WithContext(ctx).Model(&biz.Role{}).
		Where("tenant_id = ?", tenantId)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := int((page - 1) * pageSize)
	if err := query.Offset(offset).Limit(int(pageSize)).Order("id ASC").Find(&roles).Error; err != nil {
		return nil, 0, err
	}

	return roles, int32(total), nil
}

func (r *roleRepo) AssignRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error {
	ur := &UserRole{
		UserId:   userId,
		RoleCode: roleCode,
		TenantId: tenantId,
	}
	return r.data.DB.WithContext(ctx).Create(ur).Error
}

func (r *roleRepo) RevokeRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error {
	result := r.data.DB.WithContext(ctx).
		Where("user_id = ? AND role_code = ? AND tenant_id = ?", userId, roleCode, tenantId).
		Delete(&UserRole{})
	return result.Error
}

func (r *roleRepo) FindUserRoles(ctx context.Context, userId int64) ([]*biz.Role, error) {
	var roles []*biz.Role
	err := r.data.DB.WithContext(ctx).
		Table("role").
		Joins("JOIN user_roles ON user_roles.role_code = role.role_code AND user_roles.tenant_id = role.tenant_id").
		Where("user_roles.user_id = ?", userId).
		Where("role.deleted_at IS NULL").
		Select("role.*").
		Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepo) BindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error {
	dr := &DeptRole{
		TenantId: tenantId,
		DeptId:   deptId,
		RoleCode: roleCode,
	}
	return r.data.DB.WithContext(ctx).Create(dr).Error
}

func (r *roleRepo) UnbindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error {
	result := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND dept_id = ? AND role_code = ?", tenantId, deptId, roleCode).
		Delete(&DeptRole{})
	return result.Error
}

func (r *roleRepo) ListDeptRoles(ctx context.Context, deptId int64) ([]*biz.Role, error) {
	var roles []*biz.Role
	err := r.data.DB.WithContext(ctx).
		Table("role").
		Joins("JOIN dept_role ON dept_role.role_code = role.role_code AND dept_role.tenant_id = role.tenant_id").
		Where("dept_role.dept_id = ?", deptId).
		Where("role.deleted_at IS NULL").
		Select("role.*").
		Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}
