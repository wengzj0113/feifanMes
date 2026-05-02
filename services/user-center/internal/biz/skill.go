package biz

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Skill represents a skill or competency within a tenant.
type Skill struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	SkillCode string         `gorm:"column:skill_code;type:varchar(50);not null;uniqueIndex:idx_tenant_skill" json:"skill_code"`
	SkillName string         `gorm:"column:skill_name;type:varchar(100);not null" json:"skill_name"`
	Category  string         `gorm:"column:category;type:varchar(50);index" json:"category"`
	Status    int32          `gorm:"column:status;default:1" json:"status"`
	TenantId  int64          `gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_skill" json:"tenant_id"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

// TableName specifies the table name for Skill.
func (Skill) TableName() string {
	return "skill"
}

// SkillUseCase contains business logic for skill management.
type SkillUseCase struct {
	repo SkillRepo
}

// NewSkillUseCase creates a new SkillUseCase.
func NewSkillUseCase(repo SkillRepo) *SkillUseCase {
	return &SkillUseCase{repo: repo}
}

// Create validates and creates a new skill.
func (uc *SkillUseCase) Create(ctx context.Context, s *Skill) error {
	if s.SkillCode == "" {
		return ErrSkillCodeReq
	}
	if s.SkillName == "" {
		return ErrSkillNameReq
	}
	if s.TenantId == 0 {
		return ErrTenantIDReq
	}
	existing, _ := uc.repo.FindByCode(ctx, s.TenantId, s.SkillCode)
	if existing != nil {
		return ErrSkillCodeExists
	}
	return uc.repo.Create(ctx, s)
}

// Update validates and updates an existing skill.
func (uc *SkillUseCase) Update(ctx context.Context, s *Skill) error {
	if s.ID == 0 {
		return ErrSkillIDReq
	}
	return uc.repo.Update(ctx, s)
}

// Get retrieves a skill by tenant ID and skill code.
func (uc *SkillUseCase) Get(ctx context.Context, tenantId int64, code string) (*Skill, error) {
	if code == "" {
		return nil, ErrSkillCodeReq
	}
	return uc.repo.FindByCode(ctx, tenantId, code)
}

// List retrieves a paginated list of skills filtered by tenant and optional category.
func (uc *SkillUseCase) List(ctx context.Context, tenantId int64, category string, page, pageSize int32) ([]*Skill, int32, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.List(ctx, tenantId, category, page, pageSize)
}

// AssignSkill assigns a skill to an employee with a proficiency level.
func (uc *SkillUseCase) AssignSkill(ctx context.Context, employeeId int64, skillCode string, tenantId int64, level string) error {
	if employeeId <= 0 {
		return ErrInvalidEmployeeID
	}
	if skillCode == "" {
		return ErrSkillCodeReq
	}
	if level == "" {
		level = "beginner"
	}
	return uc.repo.AssignSkill(ctx, employeeId, skillCode, tenantId, level)
}

// FindEmployeeSkills retrieves all skills assigned to an employee.
func (uc *SkillUseCase) FindEmployeeSkills(ctx context.Context, employeeId int64) ([]*Skill, error) {
	if employeeId <= 0 {
		return nil, ErrInvalidEmployeeID
	}
	return uc.repo.FindEmployeeSkills(ctx, employeeId)
}
