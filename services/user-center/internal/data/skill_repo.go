package data

import (
	"context"
	"errors"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type skillRepo struct {
	data *Data
	log  *log.Helper
}

// NewSkillRepo creates a new biz.SkillRepo implementation.
func NewSkillRepo(data *Data, logger log.Logger) biz.SkillRepo {
	return &skillRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *skillRepo) Create(ctx context.Context, s *biz.Skill) error {
	return wrapDuplicateError(
		r.data.DB.WithContext(ctx).Create(s).Error,
		biz.ErrSkillCodeExists,
	)
}

func (r *skillRepo) Update(ctx context.Context, s *biz.Skill) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.Skill{}).
		Where("id = ?", s.ID).
		Updates(map[string]interface{}{
			"skill_name": s.SkillName,
			"category":   s.Category,
			"status":     s.Status,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *skillRepo) FindByCode(ctx context.Context, tenantId int64, code string) (*biz.Skill, error) {
	var s biz.Skill
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND skill_code = ?", tenantId, code).
		First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *skillRepo) List(ctx context.Context, tenantId int64, category string, page, pageSize int32) ([]*biz.Skill, int32, error) {
	var skills []*biz.Skill
	var total int64

	query := r.data.DB.WithContext(ctx).Model(&biz.Skill{}).
		Where("tenant_id = ?", tenantId)
	if category != "" {
		query = query.Where("category = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := int((page - 1) * pageSize)
	if err := query.Offset(offset).Limit(int(pageSize)).Order("id ASC").Find(&skills).Error; err != nil {
		return nil, 0, err
	}

	return skills, int32(total), nil
}

func (r *skillRepo) AssignSkill(ctx context.Context, employeeId int64, skillCode string, tenantId int64, level string) error {
	us := &UserSkill{
		UserId:    employeeId,
		SkillCode: skillCode,
		TenantId:  tenantId,
		Level:     level,
	}
	return r.data.DB.WithContext(ctx).Create(us).Error
}

func (r *skillRepo) FindEmployeeSkills(ctx context.Context, employeeId int64) ([]*biz.Skill, error) {
	var skills []*biz.Skill
	err := r.data.DB.WithContext(ctx).
		Table("skills").
		Joins("JOIN user_skills ON user_skills.skill_code = skills.skill_code AND user_skills.tenant_id = skills.tenant_id").
		Where("user_skills.user_id = ?", employeeId).
		Where("skills.deleted_at IS NULL").
		Select("skills.*").
		Find(&skills).Error
	if err != nil {
		return nil, err
	}
	return skills, nil
}
