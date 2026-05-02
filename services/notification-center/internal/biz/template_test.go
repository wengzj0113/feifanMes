package biz

import (
	"context"
	"fmt"
	"testing"
)

func TestTemplateServiceCreate(t *testing.T) {
	tests := []struct {
		name    string
		tpl     *Template
		wantErr bool
	}{
		{
			name: "success",
			tpl: &Template{
				TemplateCode: "order_created",
				TemplateName: "Order Created",
				EventType:    "order.created",
				TitleTpl:     "Order {{.order_id}} Created",
				ContentTpl:   "Your order {{.order_id}} has been created.",
				Channels:     []string{"internal", "wecom"},
				Status:       1,
				TenantId:     1,
			},
		},
		{
			name: "repo error",
			tpl: &Template{
				TemplateCode: "duplicate",
				TenantId:     1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var created *Template
			repo := &mockTemplateRepo{
				createFn: func(_ context.Context, t *Template) error {
					if tt.wantErr {
						return fmt.Errorf("duplicate template code: %s", t.TemplateCode)
					}
					created = t
					return nil
				},
			}
			svc := NewTemplateService(repo)
			err := svc.Create(context.Background(), tt.tpl)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if created == nil {
				t.Fatal("repo.Create was not called")
			}
			if created.TemplateCode != tt.tpl.TemplateCode {
				t.Errorf("TemplateCode: got %s, want %s", created.TemplateCode, tt.tpl.TemplateCode)
			}
		})
	}
}

func TestTemplateServiceUpdate(t *testing.T) {
	tests := []struct {
		name    string
		tpl     *Template
		wantErr bool
	}{
		{
			name: "success",
			tpl: &Template{
				Id:           1,
				TemplateCode: "order_created",
				TemplateName: "Order Created Updated",
				TitleTpl:     "New Title {{.id}}",
				Status:       1,
				TenantId:     1,
			},
		},
		{
			name: "repo error",
			tpl: &Template{
				Id:       999,
				TenantId: 1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updated *Template
			repo := &mockTemplateRepo{
				updateFn: func(_ context.Context, t *Template) error {
					if tt.wantErr {
						return fmt.Errorf("template %d not found", t.Id)
					}
					updated = t
					return nil
				},
			}
			svc := NewTemplateService(repo)
			err := svc.Update(context.Background(), tt.tpl)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if updated == nil {
				t.Fatal("repo.Update was not called")
			}
			if updated.Id != tt.tpl.Id {
				t.Errorf("Id: got %d, want %d", updated.Id, tt.tpl.Id)
			}
		})
	}
}

func TestTemplateServiceFindByCode(t *testing.T) {
	tests := []struct {
		name      string
		tenantId  int64
		code      string
		want      *Template
		wantErr   bool
	}{
		{
			name:     "success",
			tenantId: 1,
			code:     "order_created",
			want: &Template{
				Id: 1, TemplateCode: "order_created", TemplateName: "Order Created",
				EventType: "order.created", TenantId: 1, Status: 1,
			},
		},
		{
			name:     "not found",
			tenantId: 1,
			code:     "nonexistent",
			want:     nil,
		},
		{
			name:     "repo error",
			tenantId: 1,
			code:     "error",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTemplateRepo{
				findByCodeFn: func(_ context.Context, tenantId int64, code string) (*Template, error) {
					if tt.wantErr {
						return nil, fmt.Errorf("db error")
					}
					if code != tt.code || tenantId != tt.tenantId {
						return nil, nil
					}
					return tt.want, nil
				},
			}
			svc := NewTemplateService(repo)
			got, err := svc.FindByCode(context.Background(), tt.tenantId, tt.code)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.want == nil && got != nil {
				t.Fatalf("expected nil, got %+v", got)
			}
			if tt.want != nil && got == nil {
				t.Fatal("expected template, got nil")
			}
			if tt.want != nil && got.TemplateCode != tt.want.TemplateCode {
				t.Errorf("TemplateCode: got %s, want %s", got.TemplateCode, tt.want.TemplateCode)
			}
		})
	}
}

func TestTemplateServiceFindByEventType(t *testing.T) {
	tests := []struct {
		name      string
		tenantId  int64
		eventType string
		want      *Template
		wantErr   bool
	}{
		{
			name:      "success",
			tenantId:  1,
			eventType: "order.created",
			want: &Template{
				Id: 1, TemplateCode: "order_created", EventType: "order.created",
				TenantId: 1, Status: 1,
			},
		},
		{
			name:      "not found",
			tenantId:  1,
			eventType: "unknown.event",
			want:      nil,
		},
		{
			name:      "repo error",
			tenantId:  1,
			eventType: "error",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTemplateRepo{
				findByEventTypeFn: func(_ context.Context, tenantId int64, eventType string) (*Template, error) {
					if tt.wantErr {
						return nil, fmt.Errorf("db error")
					}
					if eventType != tt.eventType || tenantId != tt.tenantId {
						return nil, nil
					}
					return tt.want, nil
				},
			}
			svc := NewTemplateService(repo)
			got, err := svc.FindByEventType(context.Background(), tt.tenantId, tt.eventType)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.want == nil && got != nil {
				t.Fatalf("expected nil, got %+v", got)
			}
			if tt.want != nil && got == nil {
				t.Fatal("expected template, got nil")
			}
			if tt.want != nil && got.EventType != tt.want.EventType {
				t.Errorf("EventType: got %s, want %s", got.EventType, tt.want.EventType)
			}
		})
	}
}

func TestTemplateServiceList(t *testing.T) {
	tests := []struct {
		name       string
		tenantId   int64
		page       int32
		pageSize   int32
		want       []*Template
		wantTotal  int32
		wantErr    bool
	}{
		{
			name:     "success",
			tenantId: 1,
			page:     1,
			pageSize: 10,
			want: []*Template{
				{Id: 1, TemplateCode: "order_created", TenantId: 1},
				{Id: 2, TemplateCode: "order_shipped", TenantId: 1},
			},
			wantTotal: 2,
		},
		{
			name:     "empty list",
			tenantId: 2,
			page:     1,
			pageSize: 10,
			want:     []*Template{},
		},
		{
			name:     "pagination",
			tenantId: 1,
			page:     2,
			pageSize: 1,
			want: []*Template{
				{Id: 2, TemplateCode: "order_shipped", TenantId: 1},
			},
			wantTotal: 2,
		},
		{
			name:     "repo error",
			tenantId: 999,
			page:     1,
			pageSize: 10,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTemplateRepo{
				listFn: func(_ context.Context, tenantId int64, page, pageSize int32) ([]*Template, int32, error) {
					if tt.wantErr {
						return nil, 0, fmt.Errorf("db error")
					}
					return tt.want, tt.wantTotal, nil
				},
			}
			svc := NewTemplateService(repo)
			got, total, err := svc.List(context.Background(), tt.tenantId, tt.page, tt.pageSize)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tt.wantTotal {
				t.Errorf("total: got %d, want %d", total, tt.wantTotal)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("templates len: got %d, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i].Id != tt.want[i].Id {
					t.Errorf("templates[%d].Id: got %d, want %d", i, got[i].Id, tt.want[i].Id)
				}
			}
		})
	}
}

func TestNewTemplateService(t *testing.T) {
	repo := &mockTemplateRepo{
		createFn: func(_ context.Context, _ *Template) error { return nil },
	}
	svc := NewTemplateService(repo)
	if svc == nil {
		t.Fatal("expected non-nil service")
	}
}
