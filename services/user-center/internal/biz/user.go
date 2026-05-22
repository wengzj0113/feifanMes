package biz

import (
	"context"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User represents a user account within a tenant.
type User struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string         `gorm:"column:username;type:varchar(50);not null;uniqueIndex:idx_tenant_username" json:"username"`
	Password  string         `gorm:"column:password;type:varchar(200);not null" json:"-"`
	Nickname  string         `gorm:"column:nickname;type:varchar(100)" json:"nickname"`
	Phone     string         `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Email     string         `gorm:"column:email;type:varchar(100)" json:"email"`
	Status    int32          `gorm:"column:status;default:1" json:"status"`
	TenantId  int64          `gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_username" json:"tenant_id"`
	DeptId    int64          `gorm:"column:dept_id;default:0" json:"dept_id"`
	Version   int32          `gorm:"column:version;default:1" json:"version"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

// TableName specifies the table name for User.
func (User) TableName() string {
	return "user"
}

// UserUseCase contains business logic for user management.
type UserUseCase struct {
	repo UserRepo
}

// NewUserUseCase creates a new UserUseCase.
func NewUserUseCase(repo UserRepo) *UserUseCase {
	return &UserUseCase{repo: repo}
}

// Create validates and creates a new user with a bcrypt-hashed password.
func (uc *UserUseCase) Create(ctx context.Context, u *User) error {
	if u.Username == "" {
		return ErrUsernameReq
	}
	if u.Password == "" {
		return ErrPasswordReq
	}
	if u.TenantId == 0 {
		return ErrTenantIDReq
	}
	existing, _ := uc.repo.FindByUsername(ctx, u.TenantId, u.Username)
	if existing != nil {
		return ErrUsernameExists
	}
	// If FindByUsername returned an error (e.g. DB issue), the duplicate check is
	// skipped here. The repo.Create below will still catch duplicate keys via the
	// MySQL 1062 → ErrUsernameExists mapping in the data layer.
	hashed, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashed)
	return uc.repo.Create(ctx, u)
}

// Update validates and updates an existing user.
func (uc *UserUseCase) Update(ctx context.Context, u *User) error {
	if u.ID == 0 {
		return ErrUserIDReq
	}
	return uc.repo.Update(ctx, u)
}

// Get retrieves a user by ID.
func (uc *UserUseCase) Get(ctx context.Context, id int64) (*User, error) {
	if id <= 0 {
		return nil, ErrInvalidUserID
	}
	return uc.repo.FindById(ctx, id)
}

// List retrieves a paginated list of users filtered by tenant and optional department.
func (uc *UserUseCase) List(ctx context.Context, tenantId, deptId int64, page, pageSize int32) ([]*User, int32, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.List(ctx, tenantId, deptId, page, pageSize)
}

// ResetPassword hashes and updates the user's password.
func (uc *UserUseCase) ResetPassword(ctx context.Context, userId int64, password string) error {
	if userId <= 0 {
		return ErrInvalidUserID
	}
	if password == "" {
		return ErrPasswordReq
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return uc.repo.ResetPassword(ctx, userId, string(hashed))
}

// ChangePassword verifies the old password and sets a new one.
func (uc *UserUseCase) ChangePassword(ctx context.Context, userId int64, oldPassword, newPassword string) error {
	if userId <= 0 {
		return ErrInvalidUserID
	}
	if oldPassword == "" || newPassword == "" {
		return ErrPasswordReq
	}

	user, err := uc.repo.FindById(ctx, userId)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserIDReq
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return ErrInvalidPassword
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return uc.repo.ResetPassword(ctx, userId, string(hashed))
}
