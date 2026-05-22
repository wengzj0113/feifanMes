package biz

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Permissions is a slice of permission strings that implements sql.Scanner
// and driver.Valuer for MySQL JSON column support.
type Permissions []string

// Value implements driver.Valuer for writing to MySQL JSON column.
func (p Permissions) Value() (driver.Value, error) {
	if p == nil {
		return nil, nil
	}
	return json.Marshal(p)
}

// Scan implements sql.Scanner for reading from MySQL JSON column.
func (p *Permissions) Scan(value interface{}) error {
	if value == nil {
		*p = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed for Permissions")
	}
	return json.Unmarshal(bytes, p)
}

// Role defines a named set of permissions within a tenant.
type Role struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleCode    string         `gorm:"column:role_code;type:varchar(50);not null;uniqueIndex:idx_tenant_role" json:"role_code"`
	RoleName    string         `gorm:"column:role_name;type:varchar(100);not null" json:"role_name"`
	Description string         `gorm:"column:description;type:varchar(500)" json:"description"`
	Permissions Permissions    `gorm:"column:permissions;type:json" json:"permissions"`
	Status      int32          `gorm:"column:status;default:1" json:"status"`
	TenantId    int64          `gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_role" json:"tenant_id"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

// TableName specifies the table name for Role.
func (Role) TableName() string {
	return "role"
}

// RoleUseCase contains business logic for role management.
type RoleUseCase struct {
	repo RoleRepo
}

// NewRoleUseCase creates a new RoleUseCase.
func NewRoleUseCase(repo RoleRepo) *RoleUseCase {
	return &RoleUseCase{repo: repo}
}

// Create validates and creates a new role.
func (uc *RoleUseCase) Create(ctx context.Context, r *Role) error {
	if r.RoleCode == "" {
		return ErrRoleCodeReq
	}
	if r.RoleName == "" {
		return ErrRoleNameReq
	}
	if r.TenantId == 0 {
		return ErrTenantIDReq
	}
	existing, _ := uc.repo.FindByCode(ctx, r.TenantId, r.RoleCode)
	if existing != nil {
		return ErrRoleCodeExists
	}
	return uc.repo.Create(ctx, r)
}

// Update validates and updates an existing role.
func (uc *RoleUseCase) Update(ctx context.Context, r *Role) error {
	if r.ID == 0 {
		return ErrRoleIDReq
	}
	return uc.repo.Update(ctx, r)
}

// Get retrieves a role by tenant ID and role code.
func (uc *RoleUseCase) Get(ctx context.Context, tenantId int64, roleCode string) (*Role, error) {
	if roleCode == "" {
		return nil, ErrRoleCodeReq
	}
	return uc.repo.FindByCode(ctx, tenantId, roleCode)
}

// Delete soft-deletes a role by ID.
func (uc *RoleUseCase) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrRoleIDReq
	}
	return uc.repo.Delete(ctx, id)
}

// List retrieves a paginated list of roles for a tenant.
func (uc *RoleUseCase) List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Role, int32, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.List(ctx, tenantId, page, pageSize)
}

// AssignRole assigns a role to a user within a tenant.
func (uc *RoleUseCase) AssignRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error {
	if userId <= 0 {
		return ErrInvalidUserID
	}
	if roleCode == "" {
		return ErrRoleCodeReq
	}
	return uc.repo.AssignRole(ctx, userId, roleCode, tenantId)
}

// RevokeRole removes a role assignment from a user within a tenant.
func (uc *RoleUseCase) RevokeRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error {
	if userId <= 0 {
		return ErrInvalidUserID
	}
	if roleCode == "" {
		return ErrRoleCodeReq
	}
	return uc.repo.RevokeRole(ctx, userId, roleCode, tenantId)
}

// FindUserRoles retrieves all roles assigned to a user.
func (uc *RoleUseCase) FindUserRoles(ctx context.Context, userId int64) ([]*Role, error) {
	if userId <= 0 {
		return nil, ErrInvalidUserID
	}
	return uc.repo.FindUserRoles(ctx, userId)
}

// BindDeptRole binds a role to a department.
func (uc *RoleUseCase) BindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error {
	if tenantId == 0 {
		return ErrTenantIDReq
	}
	if deptId <= 0 {
		return ErrInvalidDeptID
	}
	if roleCode == "" {
		return ErrRoleCodeReq
	}
	return uc.repo.BindDeptRole(ctx, tenantId, deptId, roleCode)
}

// UnbindDeptRole removes a role binding from a department.
func (uc *RoleUseCase) UnbindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error {
	if tenantId == 0 {
		return ErrTenantIDReq
	}
	if deptId <= 0 {
		return ErrInvalidDeptID
	}
	if roleCode == "" {
		return ErrRoleCodeReq
	}
	return uc.repo.UnbindDeptRole(ctx, tenantId, deptId, roleCode)
}

// ListDeptRoles retrieves all roles bound to a department.
func (uc *RoleUseCase) ListDeptRoles(ctx context.Context, deptId int64) ([]*Role, error) {
	if deptId <= 0 {
		return nil, ErrInvalidDeptID
	}
	return uc.repo.ListDeptRoles(ctx, deptId)
}
