package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/api-gateway/internal/biz"

	"gorm.io/gorm"
)

// ---------- GORM models ----------

type userModel struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Username  string `gorm:"column:username;size:64;not null"`
	Password  string `gorm:"column:password;size:256;not null"`
	Nickname  string `gorm:"column:nickname;size:64;not null;default:''"`
	TenantID  int64  `gorm:"column:tenant_id;not null"`
	DeptID    int64  `gorm:"column:dept_id;not null;default:0"`
	Status    int32  `gorm:"column:status;not null;default:1"`
}

func (userModel) TableName() string {
	return "user"
}

type tenantModel struct {
	ID         int64  `gorm:"column:id;primaryKey;autoIncrement"`
	TenantCode string `gorm:"column:tenant_code;size:32;not null;uniqueIndex"`
	TenantName string `gorm:"column:tenant_name;size:128;not null"`
	Status     int32  `gorm:"column:status;not null;default:1"`
}

func (tenantModel) TableName() string {
	return "tenant"
}

type userRoleModel struct {
	UserID   int64  `gorm:"column:user_id;primaryKey"`
	RoleCode string `gorm:"column:role_code;size:32;primaryKey"`
}

func (userRoleModel) TableName() string {
	return "user_role"
}

type rolePermModel struct {
	RoleCode   string `gorm:"column:role_code;size:32;primaryKey"`
	Permission string `gorm:"column:permission;size:128;primaryKey"`
}

func (rolePermModel) TableName() string {
	return "sys_role_permission"
}

// ---------- Repository implementation ----------

// authRepo implements biz.AuthRepo.
type authRepo struct {
	data *Data
}

// NewAuthRepo creates a new AuthRepo backed by MySQL and Redis.
func NewAuthRepo(data *Data) biz.AuthRepo {
	return &authRepo{data: data}
}

// FindUserByUsername queries the first active user matching the tenant code and username.
func (r *authRepo) FindUserByUsername(ctx context.Context, tenantCode, username string) (*biz.User, error) {
	var t tenantModel
	if err := r.data.DB.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		First(&t).Error; err != nil {
		return nil, err
	}

	var u userModel
	if err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND username = ? AND status = 1", t.ID, username).
		First(&u).Error; err != nil {
		return nil, err
	}

	return &biz.User{
		ID:       u.ID,
		Username: u.Username,
		Password: u.Password,
		Nickname: u.Nickname,
		TenantID: u.TenantID,
		DeptID:   u.DeptID,
	}, nil
}

// FindUserByID queries the user by primary key.
func (r *authRepo) FindUserByID(ctx context.Context, tenantID, userID int64) (*biz.User, error) {
	var u userModel
	q := r.data.DB.WithContext(ctx).Where("id = ?", userID)
	if tenantID > 0 {
		q = q.Where("tenant_id = ?", tenantID)
	}
	if err := q.First(&u).Error; err != nil {
		return nil, err
	}
	return &biz.User{
		ID:       u.ID,
		Username: u.Username,
		Password: u.Password,
		Nickname: u.Nickname,
		TenantID: u.TenantID,
		DeptID:   u.DeptID,
	}, nil
}

// SaveRefreshToken persists a refresh token in Redis (SET with TTL).
func (r *authRepo) SaveRefreshToken(ctx context.Context, userID int64, token string, ttl time.Duration) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	return r.data.RDB.Set(ctx, key, userID, ttl).Err()
}

// ConsumeRefreshToken atomically deletes the token and returns the userID.
// Returns error if the token does not exist (already consumed).
func (r *authRepo) ConsumeRefreshToken(ctx context.Context, token string) (int64, error) {
	key := fmt.Sprintf("refresh_token:%s", token)
	// LUA script: GET then DEL atomically.
	const script = `
		local val = redis.call("GET", KEYS[1])
		if val then
			redis.call("DEL", KEYS[1])
			return val
		end
		return nil
	`
	val, err := r.data.RDB.Eval(ctx, script, []string{key}).Result()
	if err != nil {
		return 0, err
	}
	if val == nil {
		return 0, biz.ErrRefreshUsed
	}

	userID, ok := val.(int64)
	if !ok {
		// Lua returns integer as int64.
		f, ok2 := val.(float64)
		if !ok2 {
			return 0, fmt.Errorf("unexpected type %T for userID", val)
		}
		userID = int64(f)
	}
	return userID, nil
}

// AddToBlacklist adds the access token to the blacklist for the given TTL.
func (r *authRepo) AddToBlacklist(ctx context.Context, token string, ttl time.Duration) error {
	key := fmt.Sprintf("blacklist:%s", token)
	return r.data.RDB.Set(ctx, key, 1, ttl).Err()
}

// IsBlacklisted checks whether the access token is in the blacklist.
func (r *authRepo) IsBlacklisted(ctx context.Context, token string) bool {
	key := fmt.Sprintf("blacklist:%s", token)
	val, err := r.data.RDB.Exists(ctx, key).Result()
	return err == nil && val > 0
}

// FindTenantByCode looks up a tenant by tenant_code.
func (r *authRepo) FindTenantByCode(ctx context.Context, code string) (*biz.Tenant, error) {
	var t tenantModel
	if err := r.data.DB.WithContext(ctx).
		Where("tenant_code = ?", code).
		First(&t).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, biz.ErrTenantNotFound
		}
		return nil, err
	}
	return &biz.Tenant{
		ID:         t.ID,
		TenantCode: t.TenantCode,
		TenantName: t.TenantName,
		Status:     t.Status,
	}, nil
}

// FindUserRoles returns the role codes assigned to a user.
func (r *authRepo) FindUserRoles(ctx context.Context, tenantID, userID int64) ([]string, error) {
	var roles []string
	err := r.data.DB.WithContext(ctx).
		Model(&userRoleModel{}).
		Where("user_id = ?", userID).
		Pluck("role_code", &roles).Error
	return roles, err
}

// FindUserPermissions returns all permissions granted through the user's roles.
func (r *authRepo) FindUserPermissions(ctx context.Context, tenantID, userID int64) ([]string, error) {
	var perms []string
	// Role permissions are stored as JSON array in the role.permissions field.
	// MySQL JSON_EXTRACT extracts each matching element as a separate row.
	err := r.data.DB.WithContext(ctx).
		Table("role r").
		Joins("JOIN user_role ur ON ur.role_code = r.role_code").
		Where("ur.user_id = ? AND r.deleted_at IS NULL", userID).
		Pluck("r.permissions", &perms).Error
	return perms, err
}
