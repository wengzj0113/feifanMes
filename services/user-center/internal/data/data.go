package data

import (
	"errors"
	"strings"
	"time"

	"feifanMES/services/user-center/internal/biz"
	"feifanMES/services/user-center/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Sentinel errors for the data layer.
var (
	ErrNotFound       = errors.New("record not found")
	ErrUpdateConflict = errors.New("update conflict detected")
)

// Data holds the database connection.
type Data struct {
	DB *gorm.DB
}

// UserRole is the join table linking users to roles.
type UserRole struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	UserId    int64     `gorm:"column:user_id;not null;index"`
	RoleCode  string    `gorm:"column:role_code;type:varchar(50);not null"`
	TenantId  int64     `gorm:"column:tenant_id;not null;index"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

// TableName specifies the table name for UserRole.
func (UserRole) TableName() string {
	return "user_role"
}

// UserSkill is the join table linking users (employees) to skills.
type UserSkill struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	UserId    int64     `gorm:"column:user_id;not null;index"`
	SkillCode string    `gorm:"column:skill_code;type:varchar(50);not null"`
	TenantId  int64     `gorm:"column:tenant_id;not null;index"`
	Level     string    `gorm:"column:level;type:varchar(20);default:beginner"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

// TableName specifies the table name for UserSkill.
func (UserSkill) TableName() string {
	return "employee_skill"
}

// DeptRole is the join table linking departments to roles.
type DeptRole struct {
	ID       int64     `gorm:"primaryKey;autoIncrement"`
	TenantId int64     `gorm:"column:tenant_id;not null;uniqueIndex:idx_dept_role"`
	DeptId   int64     `gorm:"column:dept_id;not null;uniqueIndex:idx_dept_role"`
	RoleCode string    `gorm:"column:role_code;type:varchar(50);not null;uniqueIndex:idx_dept_role"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

// TableName specifies the table name for DeptRole.
func (DeptRole) TableName() string {
	return "dept_role"
}

// ProviderSet is a Wire DI provider set for the data layer.
var ProviderSet = wire.NewSet(
	NewData,
	NewTenantRepo,
	NewUserRepo,
	NewRoleRepo,
	NewDeptRepo,
	NewSkillRepo,
	NewDictRepo,
	NewMaterialRepo,
)

// NewData creates a Data instance and runs auto-migration.
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	db, err := gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, nil, err
	}

	if err := db.AutoMigrate(
		&biz.Tenant{},
		&biz.User{},
		&biz.Role{},
		&biz.Dept{},
		&biz.Skill{},
		&biz.Dictionary{},
		&biz.DictionaryItem{},
		&biz.Material{},
		&UserRole{},
		&UserSkill{},
		&DeptRole{},
	); err != nil {
		return nil, nil, err
	}

	d := &Data{DB: db}
	cleanup := func() {
		sqlDB, err := db.DB()
		if err != nil {
			log.NewHelper(logger).Error(err)
			return
		}
		sqlDB.Close()
	}
	return d, cleanup, nil
}

// wrapDuplicateError converts a MySQL duplicate key error (1062) into a domain error.
// Returns the original error if it's not a duplicate key violation.
func wrapDuplicateError(err error, domainErr error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "Error 1062") || strings.Contains(msg, "Duplicate entry") {
		return domainErr
	}
	return err
}
