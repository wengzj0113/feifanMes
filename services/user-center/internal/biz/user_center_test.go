package biz

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// ---------------------------------------------------------------------------
// Mock repo implementations (inline structs)
// ---------------------------------------------------------------------------

type mockTenantRepo struct {
	CreateFn     func(ctx context.Context, t *Tenant) error
	UpdateFn     func(ctx context.Context, t *Tenant) error
	FindByIdFn   func(ctx context.Context, id int64) (*Tenant, error)
	FindByCodeFn func(ctx context.Context, code string) (*Tenant, error)
	ListFn       func(ctx context.Context, page, pageSize int32) ([]*Tenant, int32, error)
}

func (m *mockTenantRepo) Create(ctx context.Context, t *Tenant) error   { return m.CreateFn(ctx, t) }
func (m *mockTenantRepo) Update(ctx context.Context, t *Tenant) error   { return m.UpdateFn(ctx, t) }
func (m *mockTenantRepo) FindById(ctx context.Context, id int64) (*Tenant, error) { return m.FindByIdFn(ctx, id) }
func (m *mockTenantRepo) FindByCode(ctx context.Context, code string) (*Tenant, error) { return m.FindByCodeFn(ctx, code) }
func (m *mockTenantRepo) List(ctx context.Context, page, pageSize int32) ([]*Tenant, int32, error) { return m.ListFn(ctx, page, pageSize) }

type mockUserRepo struct {
	CreateFn         func(ctx context.Context, u *User) error
	UpdateFn         func(ctx context.Context, u *User) error
	FindByIdFn       func(ctx context.Context, id int64) (*User, error)
	FindByUsernameFn func(ctx context.Context, tenantId int64, username string) (*User, error)
	ListFn           func(ctx context.Context, tenantId, deptId int64, page, pageSize int32) ([]*User, int32, error)
	ResetPasswordFn  func(ctx context.Context, userId int64, password string) error
}

func (m *mockUserRepo) Create(ctx context.Context, u *User) error { return m.CreateFn(ctx, u) }
func (m *mockUserRepo) Update(ctx context.Context, u *User) error { return m.UpdateFn(ctx, u) }
func (m *mockUserRepo) FindById(ctx context.Context, id int64) (*User, error) { return m.FindByIdFn(ctx, id) }
func (m *mockUserRepo) FindByUsername(ctx context.Context, tenantId int64, username string) (*User, error) { return m.FindByUsernameFn(ctx, tenantId, username) }
func (m *mockUserRepo) List(ctx context.Context, tenantId, deptId int64, page, pageSize int32) ([]*User, int32, error) { return m.ListFn(ctx, tenantId, deptId, page, pageSize) }
func (m *mockUserRepo) ResetPassword(ctx context.Context, userId int64, password string) error { return m.ResetPasswordFn(ctx, userId, password) }

type mockRoleRepo struct {
	CreateFn          func(ctx context.Context, r *Role) error
	UpdateFn          func(ctx context.Context, r *Role) error
	DeleteFn          func(ctx context.Context, id int64) error
	FindByCodeFn      func(ctx context.Context, tenantId int64, roleCode string) (*Role, error)
	ListFn            func(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Role, int32, error)
	AssignRoleFn      func(ctx context.Context, userId int64, roleCode string, tenantId int64) error
	RevokeRoleFn      func(ctx context.Context, userId int64, roleCode string, tenantId int64) error
	FindUserRolesFn   func(ctx context.Context, userId int64) ([]*Role, error)
	BindDeptRoleFn    func(ctx context.Context, tenantId int64, deptId int64, roleCode string) error
	UnbindDeptRoleFn  func(ctx context.Context, tenantId int64, deptId int64, roleCode string) error
	ListDeptRolesFn   func(ctx context.Context, deptId int64) ([]*Role, error)
}

func (m *mockRoleRepo) Create(ctx context.Context, r *Role) error { return m.CreateFn(ctx, r) }
func (m *mockRoleRepo) Update(ctx context.Context, r *Role) error { return m.UpdateFn(ctx, r) }
func (m *mockRoleRepo) Delete(ctx context.Context, id int64) error { return m.DeleteFn(ctx, id) }
func (m *mockRoleRepo) FindByCode(ctx context.Context, tenantId int64, roleCode string) (*Role, error) { return m.FindByCodeFn(ctx, tenantId, roleCode) }
func (m *mockRoleRepo) List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Role, int32, error) { return m.ListFn(ctx, tenantId, page, pageSize) }
func (m *mockRoleRepo) AssignRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error { return m.AssignRoleFn(ctx, userId, roleCode, tenantId) }
func (m *mockRoleRepo) RevokeRole(ctx context.Context, userId int64, roleCode string, tenantId int64) error { return m.RevokeRoleFn(ctx, userId, roleCode, tenantId) }
func (m *mockRoleRepo) FindUserRoles(ctx context.Context, userId int64) ([]*Role, error) { return m.FindUserRolesFn(ctx, userId) }
func (m *mockRoleRepo) BindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error { return m.BindDeptRoleFn(ctx, tenantId, deptId, roleCode) }
func (m *mockRoleRepo) UnbindDeptRole(ctx context.Context, tenantId int64, deptId int64, roleCode string) error { return m.UnbindDeptRoleFn(ctx, tenantId, deptId, roleCode) }
func (m *mockRoleRepo) ListDeptRoles(ctx context.Context, deptId int64) ([]*Role, error) { return m.ListDeptRolesFn(ctx, deptId) }

type mockDeptRepo struct {
	CreateFn       func(ctx context.Context, d *Dept) error
	UpdateFn       func(ctx context.Context, d *Dept) error
	DeleteFn       func(ctx context.Context, id int64) error
	FindByIdFn     func(ctx context.Context, id int64) (*Dept, error)
	ListFn         func(ctx context.Context, tenantId int64) ([]*Dept, error)
	FindChildrenFn func(ctx context.Context, parentId int64) ([]*Dept, error)
}

func (m *mockDeptRepo) Create(ctx context.Context, d *Dept) error    { return m.CreateFn(ctx, d) }
func (m *mockDeptRepo) Update(ctx context.Context, d *Dept) error    { return m.UpdateFn(ctx, d) }
func (m *mockDeptRepo) Delete(ctx context.Context, id int64) error   { return m.DeleteFn(ctx, id) }
func (m *mockDeptRepo) FindById(ctx context.Context, id int64) (*Dept, error) { return m.FindByIdFn(ctx, id) }
func (m *mockDeptRepo) List(ctx context.Context, tenantId int64) ([]*Dept, error) { return m.ListFn(ctx, tenantId) }
func (m *mockDeptRepo) FindChildren(ctx context.Context, parentId int64) ([]*Dept, error) { return m.FindChildrenFn(ctx, parentId) }

type mockSkillRepo struct {
	CreateFn             func(ctx context.Context, s *Skill) error
	UpdateFn             func(ctx context.Context, s *Skill) error
	FindByCodeFn         func(ctx context.Context, tenantId int64, code string) (*Skill, error)
	ListFn               func(ctx context.Context, tenantId int64, category string, page, pageSize int32) ([]*Skill, int32, error)
	AssignSkillFn        func(ctx context.Context, employeeId int64, skillCode string, tenantId int64, level string) error
	FindEmployeeSkillsFn func(ctx context.Context, employeeId int64) ([]*Skill, error)
}

func (m *mockSkillRepo) Create(ctx context.Context, s *Skill) error { return m.CreateFn(ctx, s) }
func (m *mockSkillRepo) Update(ctx context.Context, s *Skill) error { return m.UpdateFn(ctx, s) }
func (m *mockSkillRepo) FindByCode(ctx context.Context, tenantId int64, code string) (*Skill, error) { return m.FindByCodeFn(ctx, tenantId, code) }
func (m *mockSkillRepo) List(ctx context.Context, tenantId int64, category string, page, pageSize int32) ([]*Skill, int32, error) { return m.ListFn(ctx, tenantId, category, page, pageSize) }
func (m *mockSkillRepo) AssignSkill(ctx context.Context, employeeId int64, skillCode string, tenantId int64, level string) error { return m.AssignSkillFn(ctx, employeeId, skillCode, tenantId, level) }
func (m *mockSkillRepo) FindEmployeeSkills(ctx context.Context, employeeId int64) ([]*Skill, error) { return m.FindEmployeeSkillsFn(ctx, employeeId) }

type mockMaterialRepo struct {
	CreateFn     func(ctx context.Context, m *Material) error
	UpdateFn     func(ctx context.Context, m *Material) error
	DeleteFn     func(ctx context.Context, id int64) error
	FindByIdFn   func(ctx context.Context, id int64) (*Material, error)
	FindByCodeFn func(ctx context.Context, tenantId int64, code string) (*Material, error)
	ListFn       func(ctx context.Context, tenantId int64, keyword, category string, page, pageSize int32) ([]*Material, int32, error)
	SearchFn     func(ctx context.Context, tenantId int64, q string, page, pageSize int32) ([]*Material, int32, error)
}

func (m *mockMaterialRepo) Create(ctx context.Context, ma *Material) error { return m.CreateFn(ctx, ma) }
func (m *mockMaterialRepo) Update(ctx context.Context, ma *Material) error { return m.UpdateFn(ctx, ma) }
func (m *mockMaterialRepo) Delete(ctx context.Context, id int64) error     { return m.DeleteFn(ctx, id) }
func (m *mockMaterialRepo) FindById(ctx context.Context, id int64) (*Material, error) { return m.FindByIdFn(ctx, id) }
func (m *mockMaterialRepo) FindByCode(ctx context.Context, tenantId int64, code string) (*Material, error) { return m.FindByCodeFn(ctx, tenantId, code) }
func (m *mockMaterialRepo) List(ctx context.Context, tenantId int64, keyword, category string, page, pageSize int32) ([]*Material, int32, error) { return m.ListFn(ctx, tenantId, keyword, category, page, pageSize) }
func (m *mockMaterialRepo) Search(ctx context.Context, tenantId int64, q string, page, pageSize int32) ([]*Material, int32, error) { return m.SearchFn(ctx, tenantId, q, page, pageSize) }

type mockDictRepo struct {
	CreateDictFn     func(ctx context.Context, d *Dictionary) error
	UpdateDictFn     func(ctx context.Context, d *Dictionary) error
	DeleteDictFn     func(ctx context.Context, tenantId int64, dictCode string) error
	FindDictByCodeFn func(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error)
	ListDictsFn      func(ctx context.Context, tenantId int64) ([]*Dictionary, error)
	CreateItemFn     func(ctx context.Context, item *DictionaryItem) error
	UpdateItemFn     func(ctx context.Context, item *DictionaryItem) error
	DeleteItemFn     func(ctx context.Context, id int64) error
	FindItemByIdFn   func(ctx context.Context, id int64) (*DictionaryItem, error)
	ListItemsFn      func(ctx context.Context, tenantId int64, dictCode string) ([]*DictionaryItem, error)
	BatchGetItemsFn  func(ctx context.Context, tenantId int64, dictCodes []string) (map[string][]*DictionaryItem, error)
}

func (m *mockDictRepo) CreateDict(ctx context.Context, d *Dictionary) error     { return m.CreateDictFn(ctx, d) }
func (m *mockDictRepo) UpdateDict(ctx context.Context, d *Dictionary) error     { return m.UpdateDictFn(ctx, d) }
func (m *mockDictRepo) DeleteDict(ctx context.Context, tenantId int64, dictCode string) error { return m.DeleteDictFn(ctx, tenantId, dictCode) }
func (m *mockDictRepo) FindDictByCode(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error) { return m.FindDictByCodeFn(ctx, tenantId, dictCode) }
func (m *mockDictRepo) ListDicts(ctx context.Context, tenantId int64) ([]*Dictionary, error) { return m.ListDictsFn(ctx, tenantId) }
func (m *mockDictRepo) CreateItem(ctx context.Context, item *DictionaryItem) error { return m.CreateItemFn(ctx, item) }
func (m *mockDictRepo) UpdateItem(ctx context.Context, item *DictionaryItem) error { return m.UpdateItemFn(ctx, item) }
func (m *mockDictRepo) DeleteItem(ctx context.Context, id int64) error     { return m.DeleteItemFn(ctx, id) }
func (m *mockDictRepo) FindItemById(ctx context.Context, id int64) (*DictionaryItem, error) { return m.FindItemByIdFn(ctx, id) }
func (m *mockDictRepo) ListItems(ctx context.Context, tenantId int64, dictCode string) ([]*DictionaryItem, error) { return m.ListItemsFn(ctx, tenantId, dictCode) }
func (m *mockDictRepo) BatchGetItems(ctx context.Context, tenantId int64, dictCodes []string) (map[string][]*DictionaryItem, error) { return m.BatchGetItemsFn(ctx, tenantId, dictCodes) }

// ---------------------------------------------------------------------------
// CapPage captures pagination parameters passed to mock List functions.
// ---------------------------------------------------------------------------
type capPage struct {
	page     int32
	pageSize int32
}

var ctxbg = context.Background()

// ---------------------------------------------------------------------------
// UserUseCase
// ---------------------------------------------------------------------------

func TestUserUseCase(t *testing.T) {
	t.Parallel()

	t.Run("Create", func(t *testing.T) {
		t.Parallel()
		const rawPass = "SecurePass123!"
		tests := []struct {
			name      string
			user      *User
			mockFind  func(ctx context.Context, tenantId int64, username string) (*User, error)
			wantErr   error
			wantHashed bool // true = expect password to be bcrypt-hashed
		}{
			{
				name:    "success",
				user:    &User{Username: "alice", Password: rawPass, TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*User, error) { return nil, nil },
				wantHashed: true,
			},
			{
				name:    "empty username",
				user:    &User{Username: "", Password: rawPass, TenantId: 1},
				wantErr: ErrUsernameReq,
			},
			{
				name:    "empty password",
				user:    &User{Username: "alice", Password: "", TenantId: 1},
				wantErr: ErrPasswordReq,
			},
			{
				name:    "missing tenantID",
				user:    &User{Username: "alice", Password: rawPass, TenantId: 0},
				wantErr: ErrTenantIDReq,
			},
			{
				name:    "duplicate username",
				user:    &User{Username: "alice", Password: rawPass, TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*User, error) {
					return &User{ID: 99, Username: "alice"}, nil
				},
				wantErr: ErrUsernameExists,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockUserRepo{
					FindByUsernameFn: func(ctx context.Context, tenantId int64, username string) (*User, error) {
						if tt.mockFind == nil {
							return nil, nil
						}
						return tt.mockFind(ctx, tenantId, username)
					},
					CreateFn: func(_ context.Context, _ *User) error {
						created = true
						return nil
					},
				}
				uc := NewUserUseCase(mock)
				err := uc.Create(ctxbg, tt.user)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Create() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("Create() expected repo.Create to be called")
				}
				if tt.wantHashed {
					if err := bcrypt.CompareHashAndPassword([]byte(tt.user.Password), []byte(rawPass)); err != nil {
						t.Error("password was not bcrypt-hashed correctly")
					}
				}
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name    string
			user    *User
			wantErr error
		}{
			{name: "success", user: &User{ID: 1, Username: "alice"}, wantErr: nil},
			{name: "missing user ID", user: &User{ID: 0, Username: "alice"}, wantErr: ErrUserIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockUserRepo{
					UpdateFn: func(_ context.Context, _ *User) error {
						updated = true
						return nil
					},
				}
				uc := NewUserUseCase(mock)
				err := uc.Update(ctxbg, tt.user)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Update() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.Update to be called")
				}
			})
		}
	})

	t.Run("Get", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
			{name: "success", id: 1, wantErr: nil},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidUserID},
			{name: "invalid ID negative", id: -5, wantErr: ErrInvalidUserID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockUserRepo{
					FindByIdFn: func(_ context.Context, id int64) (*User, error) {
						return &User{ID: id}, nil
					},
				}
				uc := NewUserUseCase(mock)
				user, err := uc.Get(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Get() unexpected error = %v", err)
				}
				if user == nil || user.ID != tt.id {
					t.Errorf("Get() returned user = %+v, want ID %d", user, tt.id)
				}
			})
		}
	})

	t.Run("List", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		page     int32
		pageSize int32
		wantPage int32
		wantSize int32
	}{
			{name: "valid page/size", page: 2, pageSize: 10, wantPage: 2, wantSize: 10},
			{name: "page zero defaults to 1", page: 0, pageSize: 20, wantPage: 1, wantSize: 20},
			{name: "pageSize zero defaults to 20", page: 1, pageSize: 0, wantPage: 1, wantSize: 20},
			{name: "pageSize negative defaults to 20", page: 1, pageSize: -5, wantPage: 1, wantSize: 20},
			{name: "pageSize over 100 defaults to 20", page: 1, pageSize: 200, wantPage: 1, wantSize: 20},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var captured capPage
				mock := &mockUserRepo{
					ListFn: func(_ context.Context, _, _ int64, page, pageSize int32) ([]*User, int32, error) {
						captured = capPage{page, pageSize}
						return nil, 0, nil
					},
				}
				uc := NewUserUseCase(mock)
				_, _, err := uc.List(ctxbg, 1, 0, tt.page, tt.pageSize)
				if err != nil {
					t.Fatalf("List() unexpected error = %v", err)
				}
				if captured.page != tt.wantPage {
					t.Errorf("List() repo called with page = %d, want %d", captured.page, tt.wantPage)
				}
				if captured.pageSize != tt.wantSize {
					t.Errorf("List() repo called with pageSize = %d, want %d", captured.pageSize, tt.wantSize)
				}
			})
		}
	})

	t.Run("ResetPassword", func(t *testing.T) {
		t.Parallel()
		const newPass = "NewPass456!"
		tests := []struct {
			name     string
			userId   int64
			password string
			wantErr  error
		}{
			{name: "success", userId: 1, password: newPass, wantErr: nil},
			{name: "missing password", userId: 1, password: "", wantErr: ErrPasswordReq},
			{name: "invalid user ID", userId: 0, password: newPass, wantErr: ErrInvalidUserID},
			{name: "negative user ID", userId: -1, password: newPass, wantErr: ErrInvalidUserID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var capturedPass string
				mock := &mockUserRepo{
					ResetPasswordFn: func(_ context.Context, _ int64, password string) error {
						capturedPass = password
						return nil
					},
				}
				uc := NewUserUseCase(mock)
				err := uc.ResetPassword(ctxbg, tt.userId, tt.password)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("ResetPassword() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("ResetPassword() unexpected error = %v", err)
				}
				// Verify password was hashed
				if err := bcrypt.CompareHashAndPassword([]byte(capturedPass), []byte(newPass)); err != nil {
					t.Error("password was not bcrypt-hashed correctly")
				}
			})
		}
	})
}

// ---------------------------------------------------------------------------
// RoleUseCase
// ---------------------------------------------------------------------------

func TestRoleUseCase(t *testing.T) {
	t.Parallel()

	t.Run("Create", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name     string
			role     *Role
			mockFind func(ctx context.Context, tenantId int64, roleCode string) (*Role, error)
			wantErr  error
		}{
			{
				name: "success",
				role: &Role{RoleCode: "admin", RoleName: "Administrator", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Role, error) { return nil, nil },
			},
			{
				name:    "empty role code",
				role:    &Role{RoleCode: "", RoleName: "Admin", TenantId: 1},
				wantErr: ErrRoleCodeReq,
			},
			{
				name:    "empty role name",
				role:    &Role{RoleCode: "admin", RoleName: "", TenantId: 1},
				wantErr: ErrRoleNameReq,
			},
			{
				name:    "missing tenant",
				role:    &Role{RoleCode: "admin", RoleName: "Admin", TenantId: 0},
				wantErr: ErrTenantIDReq,
			},
			{
				name: "duplicate code",
				role: &Role{RoleCode: "admin", RoleName: "Admin", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Role, error) {
					return &Role{RoleCode: "admin"}, nil
				},
				wantErr: ErrRoleCodeExists,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockRoleRepo{
					FindByCodeFn: func(ctx context.Context, tenantId int64, roleCode string) (*Role, error) {
						if tt.mockFind == nil {
							return nil, nil
						}
						return tt.mockFind(ctx, tenantId, roleCode)
					},
					CreateFn: func(_ context.Context, _ *Role) error {
						created = true
						return nil
					},
				}
				uc := NewRoleUseCase(mock)
				err := uc.Create(ctxbg, tt.role)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Create() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("expected repo.Create to be called")
				}
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name    string
			role    *Role
			wantErr error
		}{
			{name: "success", role: &Role{ID: 1, RoleCode: "admin", RoleName: "Admin"}, wantErr: nil},
			{name: "missing ID", role: &Role{ID: 0, RoleCode: "admin"}, wantErr: ErrRoleIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockRoleRepo{
					UpdateFn: func(_ context.Context, _ *Role) error {
						updated = true
						return nil
					},
				}
				uc := NewRoleUseCase(mock)
				err := uc.Update(ctxbg, tt.role)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Update() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.Update to be called")
				}
			})
		}
	})

	t.Run("Get", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		roleCode string
		wantErr  error
	}{
			{name: "success", roleCode: "admin", wantErr: nil},
			{name: "empty code", roleCode: "", wantErr: ErrRoleCodeReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockRoleRepo{
					FindByCodeFn: func(_ context.Context, _ int64, code string) (*Role, error) {
						return &Role{RoleCode: code}, nil
					},
				}
				uc := NewRoleUseCase(mock)
				role, err := uc.Get(ctxbg, 1, tt.roleCode)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Get() unexpected error = %v", err)
				}
				if role == nil || role.RoleCode != tt.roleCode {
					t.Errorf("Get() returned role = %+v, want code %s", role, tt.roleCode)
				}
			})
		}
	})

	t.Run("List", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		page     int32
		pageSize int32
		wantPage int32
		wantSize int32
	}{
			{name: "valid", page: 2, pageSize: 10, wantPage: 2, wantSize: 10},
			{name: "defaults", page: 0, pageSize: 0, wantPage: 1, wantSize: 20},
			{name: "oversized pageSize", page: 1, pageSize: 200, wantPage: 1, wantSize: 20},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var captured capPage
				mock := &mockRoleRepo{
					ListFn: func(_ context.Context, _ int64, page, pageSize int32) ([]*Role, int32, error) {
						captured = capPage{page, pageSize}
						return nil, 0, nil
					},
				}
				uc := NewRoleUseCase(mock)
				_, _, err := uc.List(ctxbg, 1, tt.page, tt.pageSize)
				if err != nil {
					t.Fatalf("List() unexpected error = %v", err)
				}
				if captured.page != tt.wantPage {
					t.Errorf("List() repo called with page = %d, want %d", captured.page, tt.wantPage)
				}
				if captured.pageSize != tt.wantSize {
					t.Errorf("List() repo called with pageSize = %d, want %d", captured.pageSize, tt.wantSize)
				}
			})
		}
	})

	t.Run("AssignRole", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		userId   int64
		roleCode string
		wantErr  error
	}{
			{name: "success", userId: 1, roleCode: "admin", wantErr: nil},
			{name: "invalid user ID", userId: 0, roleCode: "admin", wantErr: ErrInvalidUserID},
			{name: "negative user ID", userId: -1, roleCode: "admin", wantErr: ErrInvalidUserID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var called bool
				mock := &mockRoleRepo{
					AssignRoleFn: func(_ context.Context, _ int64, _ string, _ int64) error {
						called = true
						return nil
					},
				}
				uc := NewRoleUseCase(mock)
				err := uc.AssignRole(ctxbg, tt.userId, tt.roleCode, 1)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("AssignRole() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("AssignRole() unexpected error = %v", err)
				}
				if !called {
					t.Fatal("expected repo.AssignRole to be called")
				}
			})
		}
	})

	t.Run("RevokeRole", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		userId   int64
		roleCode string
		wantErr  error
	}{
			{name: "success", userId: 1, roleCode: "admin", wantErr: nil},
			{name: "invalid user ID", userId: 0, roleCode: "admin", wantErr: ErrInvalidUserID},
			{name: "negative user ID", userId: -1, roleCode: "admin", wantErr: ErrInvalidUserID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var called bool
				mock := &mockRoleRepo{
					RevokeRoleFn: func(_ context.Context, _ int64, _ string, _ int64) error {
						called = true
						return nil
					},
				}
				uc := NewRoleUseCase(mock)
				err := uc.RevokeRole(ctxbg, tt.userId, tt.roleCode, 1)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("RevokeRole() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("RevokeRole() unexpected error = %v", err)
				}
				if !called {
					t.Fatal("expected repo.RevokeRole to be called")
				}
			})
		}
	})

	t.Run("FindUserRoles", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name   string
		userId int64
		wantErr error
	}{
			{name: "success", userId: 1, wantErr: nil},
			{name: "invalid user ID", userId: 0, wantErr: ErrInvalidUserID},
			{name: "negative user ID", userId: -1, wantErr: ErrInvalidUserID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockRoleRepo{
					FindUserRolesFn: func(_ context.Context, _ int64) ([]*Role, error) {
						return []*Role{{RoleCode: "admin"}}, nil
					},
				}
				uc := NewRoleUseCase(mock)
				roles, err := uc.FindUserRoles(ctxbg, tt.userId)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("FindUserRoles() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("FindUserRoles() unexpected error = %v", err)
				}
				if len(roles) == 0 {
					t.Fatal("FindUserRoles() expected non-empty roles")
				}
			})
		}
	})

	t.Run("BindDeptRole", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		tenantId int64
		deptId   int64
		roleCode string
		wantErr  error
	}{
			{name: "success", tenantId: 1, deptId: 10, roleCode: "dept_admin", wantErr: nil},
			{name: "missing tenant", tenantId: 0, deptId: 10, roleCode: "dept_admin", wantErr: ErrTenantIDReq},
			{name: "invalid dept ID", tenantId: 1, deptId: 0, roleCode: "dept_admin", wantErr: ErrInvalidDeptID},
			{name: "negative dept ID", tenantId: 1, deptId: -1, roleCode: "dept_admin", wantErr: ErrInvalidDeptID},
			{name: "empty role code", tenantId: 1, deptId: 10, roleCode: "", wantErr: ErrRoleCodeReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var called bool
				mock := &mockRoleRepo{
					BindDeptRoleFn: func(_ context.Context, _ int64, _ int64, _ string) error {
						called = true
						return nil
					},
				}
				uc := NewRoleUseCase(mock)
				err := uc.BindDeptRole(ctxbg, tt.tenantId, tt.deptId, tt.roleCode)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("BindDeptRole() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("BindDeptRole() unexpected error = %v", err)
				}
				if !called {
					t.Fatal("expected repo.BindDeptRole to be called")
				}
			})
		}
	})

	t.Run("UnbindDeptRole", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		tenantId int64
		deptId   int64
		roleCode string
		wantErr  error
	}{
			{name: "success", tenantId: 1, deptId: 10, roleCode: "dept_admin", wantErr: nil},
			{name: "missing tenant", tenantId: 0, deptId: 10, roleCode: "dept_admin", wantErr: ErrTenantIDReq},
			{name: "invalid dept ID", tenantId: 1, deptId: 0, roleCode: "dept_admin", wantErr: ErrInvalidDeptID},
			{name: "empty role code", tenantId: 1, deptId: 10, roleCode: "", wantErr: ErrRoleCodeReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var called bool
				mock := &mockRoleRepo{
					UnbindDeptRoleFn: func(_ context.Context, _ int64, _ int64, _ string) error {
						called = true
						return nil
					},
				}
				uc := NewRoleUseCase(mock)
				err := uc.UnbindDeptRole(ctxbg, tt.tenantId, tt.deptId, tt.roleCode)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("UnbindDeptRole() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("UnbindDeptRole() unexpected error = %v", err)
				}
				if !called {
					t.Fatal("expected repo.UnbindDeptRole to be called")
				}
			})
		}
	})

	t.Run("ListDeptRoles", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name   string
		deptId int64
		wantErr error
	}{
			{name: "success", deptId: 10, wantErr: nil},
			{name: "invalid dept ID", deptId: 0, wantErr: ErrInvalidDeptID},
			{name: "negative dept ID", deptId: -1, wantErr: ErrInvalidDeptID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockRoleRepo{
					ListDeptRolesFn: func(_ context.Context, _ int64) ([]*Role, error) {
						return []*Role{{RoleCode: "dept_admin"}}, nil
					},
				}
				uc := NewRoleUseCase(mock)
				roles, err := uc.ListDeptRoles(ctxbg, tt.deptId)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("ListDeptRoles() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("ListDeptRoles() unexpected error = %v", err)
				}
				if len(roles) == 0 {
					t.Fatal("ListDeptRoles() expected non-empty result")
				}
			})
		}
	})
}

// ---------------------------------------------------------------------------
// DeptUseCase
// ---------------------------------------------------------------------------

func TestDeptUseCase(t *testing.T) {
	t.Parallel()

	t.Run("Create", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		dept    *Dept
		wantErr error
	}{
			{name: "success", dept: &Dept{DeptName: "Engineering", TenantId: 1}, wantErr: nil},
			{name: "empty name", dept: &Dept{DeptName: "", TenantId: 1}, wantErr: ErrDeptNameReq},
			{name: "missing tenant", dept: &Dept{DeptName: "Engineering", TenantId: 0}, wantErr: ErrTenantIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockDeptRepo{
					CreateFn: func(_ context.Context, _ *Dept) error {
						created = true
						return nil
					},
				}
				uc := NewDeptUseCase(mock)
				err := uc.Create(ctxbg, tt.dept)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Create() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("expected repo.Create to be called")
				}
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		dept    *Dept
		wantErr error
	}{
			{name: "success", dept: &Dept{ID: 1, DeptName: "Engineering"}, wantErr: nil},
			{name: "missing ID", dept: &Dept{ID: 0, DeptName: "Engineering"}, wantErr: ErrDeptIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockDeptRepo{
					UpdateFn: func(_ context.Context, _ *Dept) error {
						updated = true
						return nil
					},
				}
				uc := NewDeptUseCase(mock)
				err := uc.Update(ctxbg, tt.dept)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Update() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.Update to be called")
				}
			})
		}
	})

	t.Run("Delete", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name          string
		id            int64
		mockChildren  []*Dept
		mockChildErr  error
		wantErr       error
	}{
			{name: "success", id: 1, mockChildren: nil, wantErr: nil},
			{name: "with children", id: 1, mockChildren: []*Dept{{ID: 2, DeptName: "Child"}}, wantErr: ErrDeptHasChildren},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidDeptID},
			{name: "invalid ID negative", id: -5, wantErr: ErrInvalidDeptID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var deleted bool
				mock := &mockDeptRepo{
					FindChildrenFn: func(_ context.Context, _ int64) ([]*Dept, error) {
						return tt.mockChildren, tt.mockChildErr
					},
					DeleteFn: func(_ context.Context, _ int64) error {
						deleted = true
						return nil
					},
				}
				uc := NewDeptUseCase(mock)
				err := uc.Delete(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Delete() unexpected error = %v", err)
				}
				if !deleted {
					t.Fatal("expected repo.Delete to be called")
				}
			})
		}
	})

	t.Run("Get", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
			{name: "success", id: 1, wantErr: nil},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidDeptID},
			{name: "invalid ID negative", id: -1, wantErr: ErrInvalidDeptID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockDeptRepo{
					FindByIdFn: func(_ context.Context, id int64) (*Dept, error) {
						return &Dept{ID: id, DeptName: "Dept"}, nil
					},
				}
				uc := NewDeptUseCase(mock)
				dept, err := uc.Get(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Get() unexpected error = %v", err)
				}
				if dept == nil || dept.ID != tt.id {
					t.Errorf("Get() returned dept = %+v, want ID %d", dept, tt.id)
				}
			})
		}
	})

	t.Run("List", func(t *testing.T) {
		t.Parallel()
		mock := &mockDeptRepo{
			ListFn: func(_ context.Context, _ int64) ([]*Dept, error) {
				return []*Dept{{ID: 1, DeptName: "Engineering"}}, nil
			},
		}
		uc := NewDeptUseCase(mock)
		depts, err := uc.List(ctxbg, 1)
		if err != nil {
			t.Fatalf("List() unexpected error = %v", err)
		}
		if len(depts) != 1 {
			t.Errorf("List() got %d depts, want 1", len(depts))
		}
	})

	t.Run("Tree", func(t *testing.T) {
		t.Parallel()
		mock := &mockDeptRepo{
			ListFn: func(_ context.Context, _ int64) ([]*Dept, error) {
				return []*Dept{
					{ID: 1, DeptName: "Root", ParentId: 0},
					{ID: 2, DeptName: "Child", ParentId: 1},
				}, nil
			},
		}
		uc := NewDeptUseCase(mock)
		tree, err := uc.Tree(ctxbg, 1)
		if err != nil {
			t.Fatalf("Tree() unexpected error = %v", err)
		}
		if len(tree) != 1 {
			t.Fatalf("Tree() got %d roots, want 1", len(tree))
		}
		if tree[0].ID != 1 {
			t.Errorf("Tree() root ID = %d, want 1", tree[0].ID)
		}
		if len(tree[0].Children) != 1 {
			t.Errorf("Tree() root children = %d, want 1", len(tree[0].Children))
		}
	})

	t.Run("FindChildren", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		parentId int64
		wantErr  error
	}{
			{name: "success", parentId: 1, wantErr: nil},
			{name: "invalid parent ID 0", parentId: 0, wantErr: ErrInvalidDeptID},
			{name: "invalid parent ID negative", parentId: -1, wantErr: ErrInvalidDeptID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockDeptRepo{
					FindChildrenFn: func(_ context.Context, _ int64) ([]*Dept, error) {
						return []*Dept{{ID: 2, DeptName: "Child", ParentId: tt.parentId}}, nil
					},
				}
				uc := NewDeptUseCase(mock)
				children, err := uc.FindChildren(ctxbg, tt.parentId)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("FindChildren() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("FindChildren() unexpected error = %v", err)
				}
				if len(children) == 0 {
					t.Fatal("FindChildren() expected non-empty result")
				}
			})
		}
	})
}

// ---------------------------------------------------------------------------
// BuildDeptTree (pure function)
// ---------------------------------------------------------------------------

func TestBuildDeptTree(t *testing.T) {
	t.Parallel()

	t.Run("empty list", func(t *testing.T) {
		result := BuildDeptTree(nil)
		if len(result) != 0 {
			t.Errorf("got %d roots, want 0", len(result))
		}
		result = BuildDeptTree([]*Dept{})
		if len(result) != 0 {
			t.Errorf("got %d roots, want 0", len(result))
		}
	})

	t.Run("single root", func(t *testing.T) {
		depts := []*Dept{{ID: 1, DeptName: "Root", ParentId: 0}}
		result := BuildDeptTree(depts)
		if len(result) != 1 {
			t.Fatalf("got %d roots, want 1", len(result))
		}
		if result[0].ID != 1 {
			t.Errorf("root ID = %d, want 1", result[0].ID)
		}
	})

	t.Run("multi-level hierarchy", func(t *testing.T) {
		depts := []*Dept{
			{ID: 1, DeptName: "Root", ParentId: 0},
			{ID: 2, DeptName: "Child", ParentId: 1},
			{ID: 3, DeptName: "Grandchild", ParentId: 2},
		}
		result := BuildDeptTree(depts)
		if len(result) != 1 {
			t.Fatalf("got %d roots, want 1", len(result))
		}
		if len(result[0].Children) != 1 {
			t.Fatalf("root children = %d, want 1", len(result[0].Children))
		}
		if len(result[0].Children[0].Children) != 1 {
			t.Fatalf("child children = %d, want 1", len(result[0].Children[0].Children))
		}
		grandchild := result[0].Children[0].Children[0]
		if grandchild.ID != 3 {
			t.Errorf("grandchild ID = %d, want 3", grandchild.ID)
		}
	})

	t.Run("orphan nodes", func(t *testing.T) {
		// Nodes whose parent does not exist in the list are treated as roots.
		depts := []*Dept{
			{ID: 1, DeptName: "Root", ParentId: 0},
			{ID: 2, DeptName: "Orphan", ParentId: 999},
		}
		result := BuildDeptTree(depts)
		if len(result) != 2 {
			t.Fatalf("got %d roots, want 2 (one root, one orphan)", len(result))
		}
	})

	t.Run("no root", func(t *testing.T) {
		// When no node has ParentId == 0 and no parent is in the list,
		// all nodes are treated as roots.
		depts := []*Dept{
			{ID: 1, DeptName: "A", ParentId: 10},
			{ID: 2, DeptName: "B", ParentId: 20},
		}
		result := BuildDeptTree(depts)
		if len(result) != 2 {
			t.Fatalf("got %d roots, want 2", len(result))
		}
	})
}

// ---------------------------------------------------------------------------
// TenantUseCase
// ---------------------------------------------------------------------------

func TestTenantUseCase(t *testing.T) {
	t.Parallel()

	t.Run("Create", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name     string
			tenant   *Tenant
			mockFind func(ctx context.Context, code string) (*Tenant, error)
			wantErr  error
		}{
			{
				name:   "success",
				tenant: &Tenant{TenantCode: "ACME", TenantName: "Acme Corp"},
				mockFind: func(_ context.Context, _ string) (*Tenant, error) { return nil, nil },
			},
			{
				name:    "empty code",
				tenant:  &Tenant{TenantCode: "", TenantName: "Acme Corp"},
				wantErr: ErrTenantCodeReq,
			},
			{
				name:    "empty name",
				tenant:  &Tenant{TenantCode: "ACME", TenantName: ""},
				wantErr: ErrTenantNameReq,
			},
			{
				name:   "duplicate code",
				tenant: &Tenant{TenantCode: "ACME", TenantName: "Acme Corp"},
				mockFind: func(_ context.Context, _ string) (*Tenant, error) {
					return &Tenant{TenantCode: "ACME"}, nil
				},
				wantErr: ErrTenantCodeExists,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockTenantRepo{
					FindByCodeFn: func(ctx context.Context, code string) (*Tenant, error) {
						if tt.mockFind == nil {
							return nil, nil
						}
						return tt.mockFind(ctx, code)
					},
					CreateFn: func(_ context.Context, _ *Tenant) error {
						created = true
						return nil
					},
				}
				uc := NewTenantUseCase(mock)
				err := uc.Create(ctxbg, tt.tenant)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Create() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("expected repo.Create to be called")
				}
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		tenant  *Tenant
		wantErr error
	}{
			{name: "success", tenant: &Tenant{ID: 1, TenantCode: "ACME"}, wantErr: nil},
			{name: "missing ID", tenant: &Tenant{ID: 0, TenantCode: "ACME"}, wantErr: ErrTenantIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockTenantRepo{
					UpdateFn: func(_ context.Context, _ *Tenant) error {
						updated = true
						return nil
					},
				}
				uc := NewTenantUseCase(mock)
				err := uc.Update(ctxbg, tt.tenant)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Update() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.Update to be called")
				}
			})
		}
	})

	t.Run("Get", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
			{name: "success", id: 1, wantErr: nil},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidTenantID},
			{name: "invalid ID negative", id: -5, wantErr: ErrInvalidTenantID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockTenantRepo{
					FindByIdFn: func(_ context.Context, id int64) (*Tenant, error) {
						return &Tenant{ID: id}, nil
					},
				}
				uc := NewTenantUseCase(mock)
				tenant, err := uc.Get(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Get() unexpected error = %v", err)
				}
				if tenant == nil || tenant.ID != tt.id {
					t.Errorf("Get() returned tenant = %+v, want ID %d", tenant, tt.id)
				}
			})
		}
	})

	t.Run("List", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		page     int32
		pageSize int32
		wantPage int32
		wantSize int32
	}{
			{name: "valid", page: 3, pageSize: 15, wantPage: 3, wantSize: 15},
			{name: "page zero", page: 0, pageSize: 20, wantPage: 1, wantSize: 20},
			{name: "pageSize zero", page: 1, pageSize: 0, wantPage: 1, wantSize: 20},
			{name: "pageSize oversized", page: 1, pageSize: 200, wantPage: 1, wantSize: 20},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var captured capPage
				mock := &mockTenantRepo{
					ListFn: func(_ context.Context, page, pageSize int32) ([]*Tenant, int32, error) {
						captured = capPage{page, pageSize}
						return nil, 0, nil
					},
				}
				uc := NewTenantUseCase(mock)
				_, _, err := uc.List(ctxbg, tt.page, tt.pageSize)
				if err != nil {
					t.Fatalf("List() unexpected error = %v", err)
				}
				if captured.page != tt.wantPage {
					t.Errorf("List() page = %d, want %d", captured.page, tt.wantPage)
				}
				if captured.pageSize != tt.wantSize {
					t.Errorf("List() pageSize = %d, want %d", captured.pageSize, tt.wantSize)
				}
			})
		}
	})
}

// ---------------------------------------------------------------------------
// SkillUseCase
// ---------------------------------------------------------------------------

func TestSkillUseCase(t *testing.T) {
	t.Parallel()

	t.Run("Create", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name     string
			skill    *Skill
			mockFind func(ctx context.Context, tenantId int64, code string) (*Skill, error)
			wantErr  error
		}{
			{
				name:  "success",
				skill: &Skill{SkillCode: "WELD", SkillName: "Welding", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Skill, error) { return nil, nil },
			},
			{
				name:    "empty code",
				skill:   &Skill{SkillCode: "", SkillName: "Welding", TenantId: 1},
				wantErr: ErrSkillCodeReq,
			},
			{
				name:    "empty name",
				skill:   &Skill{SkillCode: "WELD", SkillName: "", TenantId: 1},
				wantErr: ErrSkillNameReq,
			},
			{
				name:  "duplicate",
				skill: &Skill{SkillCode: "WELD", SkillName: "Welding", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Skill, error) {
					return &Skill{SkillCode: "WELD"}, nil
				},
				wantErr: ErrSkillCodeExists,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockSkillRepo{
					FindByCodeFn: func(ctx context.Context, tenantId int64, code string) (*Skill, error) {
						if tt.mockFind == nil {
							return nil, nil
						}
						return tt.mockFind(ctx, tenantId, code)
					},
					CreateFn: func(_ context.Context, _ *Skill) error {
						created = true
						return nil
					},
				}
				uc := NewSkillUseCase(mock)
				err := uc.Create(ctxbg, tt.skill)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Create() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("expected repo.Create to be called")
				}
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		skill   *Skill
		wantErr error
	}{
			{name: "success", skill: &Skill{ID: 1, SkillCode: "WELD"}, wantErr: nil},
			{name: "missing ID", skill: &Skill{ID: 0, SkillCode: "WELD"}, wantErr: ErrSkillIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockSkillRepo{
					UpdateFn: func(_ context.Context, _ *Skill) error {
						updated = true
						return nil
					},
				}
				uc := NewSkillUseCase(mock)
				err := uc.Update(ctxbg, tt.skill)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Update() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.Update to be called")
				}
			})
		}
	})

	t.Run("Get", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name  string
		code  string
		wantErr error
	}{
			{name: "success", code: "WELD", wantErr: nil},
			{name: "empty code", code: "", wantErr: ErrSkillCodeReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockSkillRepo{
					FindByCodeFn: func(_ context.Context, _ int64, code string) (*Skill, error) {
						return &Skill{SkillCode: code}, nil
					},
				}
				uc := NewSkillUseCase(mock)
				skill, err := uc.Get(ctxbg, 1, tt.code)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Get() unexpected error = %v", err)
				}
				if skill == nil || skill.SkillCode != tt.code {
					t.Errorf("Get() returned skill = %+v, want code %s", skill, tt.code)
				}
			})
		}
	})

	t.Run("List", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		page     int32
		pageSize int32
		wantPage int32
		wantSize int32
	}{
			{name: "valid", page: 2, pageSize: 10, wantPage: 2, wantSize: 10},
			{name: "defaults", page: 0, pageSize: 0, wantPage: 1, wantSize: 20},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var captured capPage
				mock := &mockSkillRepo{
					ListFn: func(_ context.Context, _ int64, _ string, page, pageSize int32) ([]*Skill, int32, error) {
						captured = capPage{page, pageSize}
						return nil, 0, nil
					},
				}
				uc := NewSkillUseCase(mock)
				_, _, err := uc.List(ctxbg, 1, "", tt.page, tt.pageSize)
				if err != nil {
					t.Fatalf("List() unexpected error = %v", err)
				}
				if captured.page != tt.wantPage {
					t.Errorf("List() page = %d, want %d", captured.page, tt.wantPage)
				}
				if captured.pageSize != tt.wantSize {
					t.Errorf("List() pageSize = %d, want %d", captured.pageSize, tt.wantSize)
				}
			})
		}
	})

	t.Run("AssignSkill", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name       string
		employeeId int64
		skillCode  string
		level      string
		wantErr    error
		wantLevel  string // expected level passed to repo (empty means don't check)
	}{
			{name: "success with level", employeeId: 1, skillCode: "WELD", level: "expert", wantErr: nil, wantLevel: "expert"},
			{name: "success with default level", employeeId: 1, skillCode: "WELD", level: "", wantErr: nil, wantLevel: "beginner"},
			{name: "invalid employee ID 0", employeeId: 0, skillCode: "WELD", level: "beginner", wantErr: ErrInvalidEmployeeID},
			{name: "invalid employee ID negative", employeeId: -1, skillCode: "WELD", level: "beginner", wantErr: ErrInvalidEmployeeID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var capturedLevel string
				mock := &mockSkillRepo{
					AssignSkillFn: func(_ context.Context, _ int64, _ string, _ int64, level string) error {
						capturedLevel = level
						return nil
					},
				}
				uc := NewSkillUseCase(mock)
				err := uc.AssignSkill(ctxbg, tt.employeeId, tt.skillCode, 1, tt.level)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("AssignSkill() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("AssignSkill() unexpected error = %v", err)
				}
				if tt.wantLevel != "" && capturedLevel != tt.wantLevel {
					t.Errorf("AssignSkill() level = %s, want %s", capturedLevel, tt.wantLevel)
				}
			})
		}
	})

	t.Run("FindEmployeeSkills", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name       string
		employeeId int64
		wantErr    error
	}{
			{name: "success", employeeId: 1, wantErr: nil},
			{name: "invalid employee ID 0", employeeId: 0, wantErr: ErrInvalidEmployeeID},
			{name: "invalid employee ID negative", employeeId: -1, wantErr: ErrInvalidEmployeeID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockSkillRepo{
					FindEmployeeSkillsFn: func(_ context.Context, _ int64) ([]*Skill, error) {
						return []*Skill{{SkillCode: "WELD"}}, nil
					},
				}
				uc := NewSkillUseCase(mock)
				skills, err := uc.FindEmployeeSkills(ctxbg, tt.employeeId)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("FindEmployeeSkills() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("FindEmployeeSkills() unexpected error = %v", err)
				}
				if len(skills) == 0 {
					t.Fatal("FindEmployeeSkills() expected non-empty result")
				}
			})
		}
	})
}

// ---------------------------------------------------------------------------
// MaterialUseCase
// ---------------------------------------------------------------------------

func TestMaterialUseCase(t *testing.T) {
	t.Parallel()

	t.Run("Create", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name     string
			material *Material
			mockFind func(ctx context.Context, tenantId int64, code string) (*Material, error)
			wantErr  error
		}{
			{
				name:     "success",
				material: &Material{MaterialCode: "MT001", MaterialName: "Steel Plate", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Material, error) { return nil, nil },
			},
			{
				name:     "empty code",
				material: &Material{MaterialCode: "", MaterialName: "Steel Plate", TenantId: 1},
				wantErr:  ErrMaterialCodeReq,
			},
			{
				name:     "empty name",
				material: &Material{MaterialCode: "MT001", MaterialName: "", TenantId: 1},
				wantErr:  ErrMaterialNameReq,
			},
			{
				name:     "duplicate",
				material: &Material{MaterialCode: "MT001", MaterialName: "Steel Plate", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Material, error) {
					return &Material{MaterialCode: "MT001"}, nil
				},
				wantErr: ErrMaterialCodeExists,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockMaterialRepo{
					FindByCodeFn: func(ctx context.Context, tenantId int64, code string) (*Material, error) {
						if tt.mockFind == nil {
							return nil, nil
						}
						return tt.mockFind(ctx, tenantId, code)
					},
					CreateFn: func(_ context.Context, _ *Material) error {
						created = true
						return nil
					},
				}
				uc := NewMaterialUseCase(mock)
				err := uc.Create(ctxbg, tt.material)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Create() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("expected repo.Create to be called")
				}
			})
		}
	})

	t.Run("Update", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		material *Material
		wantErr  error
	}{
			{name: "success", material: &Material{ID: 1, MaterialCode: "MT001"}, wantErr: nil},
			{name: "missing ID", material: &Material{ID: 0, MaterialCode: "MT001"}, wantErr: ErrMaterialIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockMaterialRepo{
					UpdateFn: func(_ context.Context, _ *Material) error {
						updated = true
						return nil
					},
				}
				uc := NewMaterialUseCase(mock)
				err := uc.Update(ctxbg, tt.material)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Update() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.Update to be called")
				}
			})
		}
	})

	t.Run("Get", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
			{name: "success", id: 1, wantErr: nil},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidMaterialID},
			{name: "invalid ID negative", id: -5, wantErr: ErrInvalidMaterialID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockMaterialRepo{
					FindByIdFn: func(_ context.Context, id int64) (*Material, error) {
						return &Material{ID: id}, nil
					},
				}
				uc := NewMaterialUseCase(mock)
				m, err := uc.Get(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Get() unexpected error = %v", err)
				}
				if m == nil || m.ID != tt.id {
					t.Errorf("Get() returned material = %+v, want ID %d", m, tt.id)
				}
			})
		}
	})

	t.Run("GetByCode", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		code    string
		wantErr error
	}{
			{name: "success", code: "MT001", wantErr: nil},
			{name: "empty code", code: "", wantErr: ErrMaterialCodeReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockMaterialRepo{
					FindByCodeFn: func(_ context.Context, _ int64, code string) (*Material, error) {
						return &Material{MaterialCode: code}, nil
					},
				}
				uc := NewMaterialUseCase(mock)
				m, err := uc.GetByCode(ctxbg, 1, tt.code)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("GetByCode() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("GetByCode() unexpected error = %v", err)
				}
				if m == nil || m.MaterialCode != tt.code {
					t.Errorf("GetByCode() returned material = %+v, want code %s", m, tt.code)
				}
			})
		}
	})

	t.Run("Delete", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
			{name: "success", id: 1, wantErr: nil},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidMaterialID},
			{name: "invalid ID negative", id: -1, wantErr: ErrInvalidMaterialID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var deleted bool
				mock := &mockMaterialRepo{
					DeleteFn: func(_ context.Context, _ int64) error {
						deleted = true
						return nil
					},
				}
				uc := NewMaterialUseCase(mock)
				err := uc.Delete(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("Delete() unexpected error = %v", err)
				}
				if !deleted {
					t.Fatal("expected repo.Delete to be called")
				}
			})
		}
	})

	t.Run("List", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		page     int32
		pageSize int32
		wantPage int32
		wantSize int32
	}{
			{name: "valid", page: 2, pageSize: 10, wantPage: 2, wantSize: 10},
			{name: "defaults", page: 0, pageSize: 0, wantPage: 1, wantSize: 20},
			{name: "oversized", page: 1, pageSize: 150, wantPage: 1, wantSize: 20},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var captured capPage
				mock := &mockMaterialRepo{
					ListFn: func(_ context.Context, _ int64, _, _ string, page, pageSize int32) ([]*Material, int32, error) {
						captured = capPage{page, pageSize}
						return nil, 0, nil
					},
				}
				uc := NewMaterialUseCase(mock)
				_, _, err := uc.List(ctxbg, 1, "", "", tt.page, tt.pageSize)
				if err != nil {
					t.Fatalf("List() unexpected error = %v", err)
				}
				if captured.page != tt.wantPage {
					t.Errorf("List() page = %d, want %d", captured.page, tt.wantPage)
				}
				if captured.pageSize != tt.wantSize {
					t.Errorf("List() pageSize = %d, want %d", captured.pageSize, tt.wantSize)
				}
			})
		}
	})

	t.Run("Search", func(t *testing.T) {
		t.Parallel()
		var captured struct{ q string }
		mock := &mockMaterialRepo{
			SearchFn: func(_ context.Context, _ int64, q string, _, _ int32) ([]*Material, int32, error) {
				captured.q = q
				return []*Material{{MaterialCode: "MT001"}}, 1, nil
			},
		}
		uc := NewMaterialUseCase(mock)
		results, total, err := uc.Search(ctxbg, 1, "steel", 1, 20)
		if err != nil {
			t.Fatalf("Search() unexpected error = %v", err)
		}
		if total != 1 || len(results) != 1 {
			t.Errorf("Search() results = %d, total = %d, want 1", len(results), total)
		}
		if captured.q != "steel" {
			t.Errorf("Search() query = %s, want steel", captured.q)
		}
	})
}

// ---------------------------------------------------------------------------
// DictUseCase
// ---------------------------------------------------------------------------

func TestDictUseCase(t *testing.T) {
	t.Parallel()

	t.Run("CreateDict", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name     string
			dict     *Dictionary
			mockFind func(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error)
			wantErr  error
		}{
			{
				name: "success",
				dict: &Dictionary{DictCode: "ORDER_STATUS", DictName: "Order Status", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Dictionary, error) { return nil, nil },
			},
			{
				name:    "empty code",
				dict:    &Dictionary{DictCode: "", DictName: "Order Status", TenantId: 1},
				wantErr: ErrDictCodeReq,
			},
			{
				name:    "empty name",
				dict:    &Dictionary{DictCode: "ORDER_STATUS", DictName: "", TenantId: 1},
				wantErr: ErrDictNameReq,
			},
			{
				name: "duplicate",
				dict: &Dictionary{DictCode: "ORDER_STATUS", DictName: "Order Status", TenantId: 1},
				mockFind: func(_ context.Context, _ int64, _ string) (*Dictionary, error) {
					return &Dictionary{DictCode: "ORDER_STATUS"}, nil
				},
				wantErr: ErrDictCodeExists,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockDictRepo{
					FindDictByCodeFn: func(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error) {
						if tt.mockFind == nil {
							return nil, nil
						}
						return tt.mockFind(ctx, tenantId, dictCode)
					},
					CreateDictFn: func(_ context.Context, _ *Dictionary) error {
						created = true
						return nil
					},
				}
				uc := NewDictUseCase(mock)
				err := uc.CreateDict(ctxbg, tt.dict)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("CreateDict() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("CreateDict() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("expected repo.CreateDict to be called")
				}
			})
		}
	})

	t.Run("UpdateDict", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		dict    *Dictionary
		wantErr error
	}{
			{name: "success", dict: &Dictionary{ID: 1, DictCode: "ORDER_STATUS"}, wantErr: nil},
			{name: "missing ID", dict: &Dictionary{ID: 0, DictCode: "ORDER_STATUS"}, wantErr: ErrDictIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockDictRepo{
					UpdateDictFn: func(_ context.Context, _ *Dictionary) error {
						updated = true
						return nil
					},
				}
				uc := NewDictUseCase(mock)
				err := uc.UpdateDict(ctxbg, tt.dict)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("UpdateDict() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("UpdateDict() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.UpdateDict to be called")
				}
			})
		}
	})

	t.Run("GetDict", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		dictCode string
		wantErr  error
	}{
			{name: "success", dictCode: "ORDER_STATUS", wantErr: nil},
			{name: "empty code", dictCode: "", wantErr: ErrDictCodeReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockDictRepo{
					FindDictByCodeFn: func(_ context.Context, _ int64, code string) (*Dictionary, error) {
						return &Dictionary{DictCode: code}, nil
					},
				}
				uc := NewDictUseCase(mock)
				d, err := uc.GetDict(ctxbg, 1, tt.dictCode)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("GetDict() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("GetDict() unexpected error = %v", err)
				}
				if d == nil || d.DictCode != tt.dictCode {
					t.Errorf("GetDict() = %+v, want code %s", d, tt.dictCode)
				}
			})
		}
	})

	t.Run("DeleteDict", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name     string
		dictCode string
		wantErr  error
	}{
			{name: "success", dictCode: "ORDER_STATUS", wantErr: nil},
			{name: "empty code", dictCode: "", wantErr: ErrDictCodeReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var deleted bool
				mock := &mockDictRepo{
					DeleteDictFn: func(_ context.Context, _ int64, _ string) error {
						deleted = true
						return nil
					},
				}
				uc := NewDictUseCase(mock)
				err := uc.DeleteDict(ctxbg, 1, tt.dictCode)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("DeleteDict() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("DeleteDict() unexpected error = %v", err)
				}
				if !deleted {
					t.Fatal("expected repo.DeleteDict to be called")
				}
			})
		}
	})

	t.Run("ListDicts", func(t *testing.T) {
		t.Parallel()
		mock := &mockDictRepo{
			ListDictsFn: func(_ context.Context, _ int64) ([]*Dictionary, error) {
				return []*Dictionary{{DictCode: "ORDER_STATUS"}}, nil
			},
		}
		uc := NewDictUseCase(mock)
		dicts, err := uc.ListDicts(ctxbg, 1)
		if err != nil {
			t.Fatalf("ListDicts() unexpected error = %v", err)
		}
		if len(dicts) != 1 {
			t.Errorf("ListDicts() got %d dicts, want 1", len(dicts))
		}
	})

	t.Run("CreateItem", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name      string
			item      *DictionaryItem
			mockFind  func(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error)
			wantErr   error
		}{
			{
				name: "success",
				item: &DictionaryItem{TenantId: 1, DictCode: "ORDER_STATUS", ItemCode: "PENDING", ItemName: "Pending"},
				mockFind: func(_ context.Context, _ int64, _ string) (*Dictionary, error) {
					return &Dictionary{DictCode: "ORDER_STATUS"}, nil
				},
			},
			{
				name:    "empty dict code",
				item:    &DictionaryItem{TenantId: 1, DictCode: "", ItemCode: "PENDING", ItemName: "Pending"},
				wantErr: ErrDictCodeReq,
			},
			{
				name:    "empty item code",
				item:    &DictionaryItem{TenantId: 1, DictCode: "ORDER_STATUS", ItemCode: "", ItemName: "Pending"},
				wantErr: ErrItemCodeReq,
			},
			{
				name:    "empty item name",
				item:    &DictionaryItem{TenantId: 1, DictCode: "ORDER_STATUS", ItemCode: "PENDING", ItemName: ""},
				wantErr: ErrItemNameReq,
			},
			{
				name:    "missing tenant",
				item:    &DictionaryItem{TenantId: 0, DictCode: "ORDER_STATUS", ItemCode: "PENDING", ItemName: "Pending"},
				wantErr: ErrTenantIDReq,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var created bool
				mock := &mockDictRepo{
					FindDictByCodeFn: func(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error) {
						if tt.mockFind == nil {
							return nil, nil
						}
						return tt.mockFind(ctx, tenantId, dictCode)
					},
					CreateItemFn: func(_ context.Context, _ *DictionaryItem) error {
						created = true
						return nil
					},
				}
				uc := NewDictUseCase(mock)
				err := uc.CreateItem(ctxbg, tt.item)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("CreateItem() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("CreateItem() unexpected error = %v", err)
				}
				if !created {
					t.Fatal("expected repo.CreateItem to be called")
				}
			})
		}
	})

	t.Run("UpdateItem", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		item    *DictionaryItem
		wantErr error
	}{
			{name: "success", item: &DictionaryItem{ID: 1, ItemName: "Updated"}, wantErr: nil},
			{name: "missing ID", item: &DictionaryItem{ID: 0, ItemName: "Updated"}, wantErr: ErrItemIDReq},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var updated bool
				mock := &mockDictRepo{
					UpdateItemFn: func(_ context.Context, _ *DictionaryItem) error {
						updated = true
						return nil
					},
				}
				uc := NewDictUseCase(mock)
				err := uc.UpdateItem(ctxbg, tt.item)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("UpdateItem() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("UpdateItem() unexpected error = %v", err)
				}
				if !updated {
					t.Fatal("expected repo.UpdateItem to be called")
				}
			})
		}
	})

	t.Run("GetItem", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
			{name: "success", id: 1, wantErr: nil},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidItemID},
			{name: "invalid ID negative", id: -5, wantErr: ErrInvalidItemID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mock := &mockDictRepo{
					FindItemByIdFn: func(_ context.Context, id int64) (*DictionaryItem, error) {
						return &DictionaryItem{ID: id}, nil
					},
				}
				uc := NewDictUseCase(mock)
				item, err := uc.GetItem(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("GetItem() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("GetItem() unexpected error = %v", err)
				}
				if item == nil || item.ID != tt.id {
					t.Errorf("GetItem() = %+v, want ID %d", item, tt.id)
				}
			})
		}
	})

	t.Run("DeleteItem", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
			{name: "success", id: 1, wantErr: nil},
			{name: "invalid ID 0", id: 0, wantErr: ErrInvalidItemID},
			{name: "invalid ID negative", id: -1, wantErr: ErrInvalidItemID},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var deleted bool
				mock := &mockDictRepo{
					DeleteItemFn: func(_ context.Context, _ int64) error {
						deleted = true
						return nil
					},
				}
				uc := NewDictUseCase(mock)
				err := uc.DeleteItem(ctxbg, tt.id)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("DeleteItem() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("DeleteItem() unexpected error = %v", err)
				}
				if !deleted {
					t.Fatal("expected repo.DeleteItem to be called")
				}
			})
		}
	})

	t.Run("ListItems", func(t *testing.T) {
		t.Parallel()
		mock := &mockDictRepo{
			ListItemsFn: func(_ context.Context, _ int64, _ string) ([]*DictionaryItem, error) {
				return []*DictionaryItem{{ItemCode: "PENDING"}}, nil
			},
		}
		uc := NewDictUseCase(mock)
		items, err := uc.ListItems(ctxbg, 1, "ORDER_STATUS")
		if err != nil {
			t.Fatalf("ListItems() unexpected error = %v", err)
		}
		if len(items) != 1 {
			t.Errorf("ListItems() got %d items, want 1", len(items))
		}
	})

	t.Run("BatchGetItems", func(t *testing.T) {
		t.Parallel()
		mock := &mockDictRepo{
			BatchGetItemsFn: func(_ context.Context, _ int64, _ []string) (map[string][]*DictionaryItem, error) {
				return map[string][]*DictionaryItem{
					"ORDER_STATUS": {{ItemCode: "PENDING"}},
				}, nil
			},
		}
		uc := NewDictUseCase(mock)
		result, err := uc.BatchGetItems(ctxbg, 1, []string{"ORDER_STATUS"})
		if err != nil {
			t.Fatalf("BatchGetItems() unexpected error = %v", err)
		}
		if len(result) != 1 {
			t.Errorf("BatchGetItems() got %d entries, want 1", len(result))
		}
	})
}

// ---------------------------------------------------------------------------
// Permissions (Value / Scan)
// ---------------------------------------------------------------------------

func TestPermissions(t *testing.T) {
	t.Parallel()

	t.Run("Value", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name string
		p    Permissions
		wantVal driver.Value
		wantErr bool
	}{
			{name: "nil", p: nil, wantVal: nil},
			{name: "empty", p: Permissions{}, wantVal: mustJSON(`[]`)},
			{name: "populated", p: Permissions{"read", "write"}, wantVal: mustJSON(`["read","write"]`)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, err := tt.p.Value()
				if (err != nil) != tt.wantErr {
					t.Errorf("Value() error = %v, wantErr %v", err, tt.wantErr)
				}
				if tt.wantVal == nil && got != nil {
					t.Errorf("Value() = %v (%T), want nil", got, got)
				} else if tt.wantVal != nil {
					wantBytes, _ := tt.wantVal.([]byte)
					gotBytes, ok := got.([]byte)
					if !ok {
						t.Fatalf("Value() returned type %T, want []byte", got)
					}
					if string(gotBytes) != string(wantBytes) {
						t.Errorf("Value() = %s, want %s", string(gotBytes), string(wantBytes))
					}
				}
			})
		}
	})

	t.Run("Scan", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		value   interface{}
		want    Permissions
		wantErr bool
	}{
			{name: "nil", value: nil, want: nil},
			{name: "JSON array", value: []byte(`["read","write"]`), want: Permissions{"read", "write"}},
			{name: "type error", value: 42, wantErr: true},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var p Permissions
				err := p.Scan(tt.value)
				if (err != nil) != tt.wantErr {
					t.Errorf("Scan() error = %v, wantErr %v", err, tt.wantErr)
				}
				if tt.wantErr {
					return
				}
				if tt.want == nil && p != nil {
					t.Errorf("Scan() got %v, want nil", p)
				} else if tt.want != nil {
					if len(p) != len(tt.want) {
						t.Errorf("Scan() len = %d, want %d", len(p), len(tt.want))
					}
					for i := range tt.want {
						if p[i] != tt.want[i] {
							t.Errorf("Scan()[%d] = %s, want %s", i, p[i], tt.want[i])
						}
					}
				}
			})
		}
	})
}

func mustJSON(v string) []byte {
	b, err := json.Marshal(json.RawMessage(v))
	if err != nil {
		panic(err)
	}
	return b
}

// ---------------------------------------------------------------------------
// DictExtra (Value / Scan)
// ---------------------------------------------------------------------------

func TestDictExtra(t *testing.T) {
	t.Parallel()

	t.Run("Value", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name string
		e    DictExtra
		wantVal driver.Value
		wantErr bool
	}{
			{name: "nil", e: nil, wantVal: nil},
			{name: "empty", e: DictExtra{}, wantVal: mustJSON(`{}`)},
			{name: "populated", e: DictExtra{"key": "value"}, wantVal: mustJSON(`{"key":"value"}`)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, err := tt.e.Value()
				if (err != nil) != tt.wantErr {
					t.Errorf("Value() error = %v, wantErr %v", err, tt.wantErr)
				}
				if tt.wantVal == nil && got != nil {
					t.Errorf("Value() = %v (%T), want nil", got, got)
				} else if tt.wantVal != nil {
					wantBytes, _ := tt.wantVal.([]byte)
					gotBytes, ok := got.([]byte)
					if !ok {
						t.Fatalf("Value() returned type %T, want []byte", got)
					}
					if string(gotBytes) != string(wantBytes) {
						t.Errorf("Value() = %s, want %s", string(gotBytes), string(wantBytes))
					}
				}
			})
		}
	})

	t.Run("Scan", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
		name    string
		value   interface{}
		want    DictExtra
		wantErr bool
	}{
			{name: "nil", value: nil, want: nil},
			{name: "JSON object", value: []byte(`{"key":"value"}`), want: DictExtra{"key": "value"}},
			{name: "type error", value: "not bytes", wantErr: true},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var e DictExtra
				err := e.Scan(tt.value)
				if (err != nil) != tt.wantErr {
					t.Errorf("Scan() error = %v, wantErr %v", err, tt.wantErr)
				}
				if tt.wantErr {
					return
				}
				if tt.want == nil && e != nil {
					t.Errorf("Scan() got %v, want nil", e)
				} else if tt.want != nil {
					if len(e) != len(tt.want) {
						t.Errorf("Scan() len = %d, want %d", len(e), len(tt.want))
					}
					for k, v := range tt.want {
						if e[k] != v {
							t.Errorf("Scan()[%s] = %v, want %v", k, e[k], v)
						}
					}
				}
			})
		}
	})
}
