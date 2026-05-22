package biz

import "context"

// TenantRepo defines persistence operations for Tenant.
type TenantRepo interface {
	Create(ctx context.Context, t *Tenant) error
	Update(ctx context.Context, t *Tenant) error
	FindById(ctx context.Context, id int64) (*Tenant, error)
	FindByCode(ctx context.Context, code string) (*Tenant, error)
	List(ctx context.Context, page, pageSize int32) ([]*Tenant, int32, error)
}

// UserRepo defines persistence operations for User.
type UserRepo interface {
	Create(ctx context.Context, u *User) error
	Update(ctx context.Context, u *User) error
	FindById(ctx context.Context, id int64) (*User, error)
	FindByUsername(ctx context.Context, tenantId int64, username string) (*User, error)
	List(ctx context.Context, tenantId, deptId int64, page, pageSize int32) ([]*User, int32, error)
	ResetPassword(ctx context.Context, userId int64, password string) error
}

// RoleRepo defines persistence operations for Role.
type RoleRepo interface {
	Create(ctx context.Context, r *Role) error
	Update(ctx context.Context, r *Role) error
	FindByCode(ctx context.Context, tenantId int64, roleCode string) (*Role, error)
	List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Role, int32, error)
	Delete(ctx context.Context, id int64) error
	AssignRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error
	RevokeRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error
	FindUserRoles(ctx context.Context, userId int64) ([]*Role, error)

	// Department-role binding
	BindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error
	UnbindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error
	ListDeptRoles(ctx context.Context, deptId int64) ([]*Role, error)
}

// DeptRepo defines persistence operations for Dept.
type DeptRepo interface {
	Create(ctx context.Context, d *Dept) error
	Update(ctx context.Context, d *Dept) error
	Delete(ctx context.Context, id int64) error
	FindById(ctx context.Context, id int64) (*Dept, error)
	List(ctx context.Context, tenantId int64) ([]*Dept, error)
	FindChildren(ctx context.Context, parentId int64) ([]*Dept, error)
}

// MaterialRepo defines persistence operations for Material.
type MaterialRepo interface {
	Create(ctx context.Context, m *Material) error
	Update(ctx context.Context, m *Material) error
	Delete(ctx context.Context, id int64) error
	FindById(ctx context.Context, id int64) (*Material, error)
	FindByCode(ctx context.Context, tenantId int64, code string) (*Material, error)
	List(ctx context.Context, tenantId int64, keyword, category string, page, pageSize int32) ([]*Material, int32, error)
	Search(ctx context.Context, tenantId int64, q string, page, pageSize int32) ([]*Material, int32, error)
}
type DictRepo interface {
	CreateDict(ctx context.Context, d *Dictionary) error
	UpdateDict(ctx context.Context, d *Dictionary) error
	DeleteDict(ctx context.Context, tenantId int64, dictCode string) error
	FindDictByCode(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error)
	ListDicts(ctx context.Context, tenantId int64) ([]*Dictionary, error)

	CreateItem(ctx context.Context, item *DictionaryItem) error
	UpdateItem(ctx context.Context, item *DictionaryItem) error
	DeleteItem(ctx context.Context, id int64) error
	FindItemById(ctx context.Context, id int64) (*DictionaryItem, error)
	ListItems(ctx context.Context, tenantId int64, dictCode string) ([]*DictionaryItem, error)
	BatchGetItems(ctx context.Context, tenantId int64, dictCodes []string) (map[string][]*DictionaryItem, error)
}
type SkillRepo interface {
	Create(ctx context.Context, s *Skill) error
	Update(ctx context.Context, s *Skill) error
	FindByCode(ctx context.Context, tenantId int64, code string) (*Skill, error)
	List(ctx context.Context, tenantId int64, category string, page, pageSize int32) ([]*Skill, int32, error)
	AssignSkill(ctx context.Context, employeeId int64, skillCode string, tenantId int64, level string) error
	FindEmployeeSkills(ctx context.Context, employeeId int64) ([]*Skill, error)
}
