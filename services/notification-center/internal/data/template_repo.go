package data

import (
	"context"
	"encoding/json"
	"fmt"

	"feifanMES/services/notification-center/internal/biz"

	"gorm.io/gorm"
)

// templateModel is the database model for notification templates.
type templateModel struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"`
	TemplateCode string `gorm:"column:template_code;type:varchar(64);not null;uniqueIndex:idx_tenant_code"`
	TemplateName string `gorm:"column:template_name;type:varchar(128);not null"`
	EventType    string `gorm:"column:event_type;type:varchar(64);not null;index"`
	TitleTpl     string `gorm:"column:title_tpl;type:text;not null"`
	ContentTpl   string `gorm:"column:content_tpl;type:text;not null"`
	ChannelsJSON string `gorm:"column:channels;type:text;not null"`
	Status       int32  `gorm:"column:status;default:1"`
	TenantId     int64  `gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_code"`
}

func (templateModel) TableName() string {
	return "notification_template"
}

func toTemplateModel(t *biz.Template) *templateModel {
	chJSON, _ := json.Marshal(t.Channels)
	return &templateModel{
		ID:           t.Id,
		TemplateCode: t.TemplateCode,
		TemplateName: t.TemplateName,
		EventType:    t.EventType,
		TitleTpl:     t.TitleTpl,
		ContentTpl:   t.ContentTpl,
		ChannelsJSON: string(chJSON),
		Status:       t.Status,
		TenantId:     t.TenantId,
	}
}

func toBizTemplate(m *templateModel) *biz.Template {
	var channels []string
	_ = json.Unmarshal([]byte(m.ChannelsJSON), &channels)
	return &biz.Template{
		Id:           m.ID,
		TemplateCode: m.TemplateCode,
		TemplateName: m.TemplateName,
		EventType:    m.EventType,
		TitleTpl:     m.TitleTpl,
		ContentTpl:   m.ContentTpl,
		Channels:     channels,
		Status:       m.Status,
		TenantId:     m.TenantId,
	}
}

// templateRepo implements biz.TemplateRepo.
type templateRepo struct {
	data *Data
}

// NewTemplateRepo creates a new TemplateRepo.
func NewTemplateRepo(data *Data) biz.TemplateRepo {
	return &templateRepo{data: data}
}

func (r *templateRepo) Create(ctx context.Context, t *biz.Template) error {
	m := toTemplateModel(t)
	return r.data.DB.WithContext(ctx).Create(m).Error
}

func (r *templateRepo) Update(ctx context.Context, t *biz.Template) error {
	m := toTemplateModel(t)
	return r.data.DB.WithContext(ctx).Model(&templateModel{}).Where("id = ?", m.ID).Updates(map[string]interface{}{
		"template_name": m.TemplateName,
		"event_type":    m.EventType,
		"title_tpl":     m.TitleTpl,
		"content_tpl":   m.ContentTpl,
		"channels":      m.ChannelsJSON,
		"status":        m.Status,
	}).Error
}

func (r *templateRepo) FindByCode(ctx context.Context, tenantId int64, code string) (*biz.Template, error) {
	var m templateModel
	err := r.data.DB.WithContext(ctx).Where("tenant_id = ? AND template_code = ?", tenantId, code).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return toBizTemplate(&m), nil
}

func (r *templateRepo) FindByEventType(ctx context.Context, tenantId int64, eventType string) (*biz.Template, error) {
	var m templateModel
	err := r.data.DB.WithContext(ctx).Where("tenant_id = ? AND event_type = ?", tenantId, eventType).First(&m).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return toBizTemplate(&m), nil
}

func (r *templateRepo) List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*biz.Template, int32, error) {
	var total int64
	if err := r.data.DB.WithContext(ctx).Model(&templateModel{}).Where("tenant_id = ?", tenantId).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count templates: %w", err)
	}

	offset := int((page - 1) * pageSize)
	var models []templateModel
	if err := r.data.DB.WithContext(ctx).Where("tenant_id = ?", tenantId).Offset(offset).Limit(int(pageSize)).Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("list templates: %w", err)
	}

	templates := make([]*biz.Template, 0, len(models))
	for i := range models {
		templates = append(templates, toBizTemplate(&models[i]))
	}
	return templates, int32(total), nil
}
