package biz

import (
	"bytes"
	"context"
	"fmt"
	"text/template"
)

// Template represents a notification message template.
type Template struct {
	Id           int64
	TemplateCode string
	TemplateName string
	EventType    string
	TitleTpl     string
	ContentTpl   string
	Channels     []string
	Status       int32
	TenantId     int64
}

// Render renders the template with the given parameters.
// It uses text/template to fill in the title and content templates
// with values from the params map.
func (t *Template) Render(params map[string]string) (title, content string, err error) {
	title, err = t.renderString(t.TitleTpl, params)
	if err != nil {
		return "", "", fmt.Errorf("render title: %w", err)
	}
	content, err = t.renderString(t.ContentTpl, params)
	if err != nil {
		return "", "", fmt.Errorf("render content: %w", err)
	}
	return title, content, nil
}

func (t *Template) renderString(tpl string, params map[string]string) (string, error) {
	tmpl, err := template.New("").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, params); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// TemplateService handles template business logic.
type TemplateService struct {
	repo TemplateRepo
}

// NewTemplateService creates a new TemplateService.
func NewTemplateService(repo TemplateRepo) *TemplateService {
	return &TemplateService{repo: repo}
}

// Create creates a new template.
func (s *TemplateService) Create(ctx context.Context, t *Template) error {
	return s.repo.Create(ctx, t)
}

// Update updates an existing template.
func (s *TemplateService) Update(ctx context.Context, t *Template) error {
	return s.repo.Update(ctx, t)
}

// FindByCode finds a template by its code within a tenant.
func (s *TemplateService) FindByCode(ctx context.Context, tenantId int64, code string) (*Template, error) {
	return s.repo.FindByCode(ctx, tenantId, code)
}

// FindByEventType finds a template by event type within a tenant.
func (s *TemplateService) FindByEventType(ctx context.Context, tenantId int64, eventType string) (*Template, error) {
	return s.repo.FindByEventType(ctx, tenantId, eventType)
}

// List lists templates for a tenant with pagination.
func (s *TemplateService) List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Template, int32, error) {
	return s.repo.List(ctx, tenantId, page, pageSize)
}
