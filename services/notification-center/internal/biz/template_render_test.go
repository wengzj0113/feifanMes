package biz

import (
	"testing"
)

func TestTemplateRender(t *testing.T) {
	tests := []struct {
		name        string
		tpl         *Template
		params      map[string]string
		wantTitle   string
		wantContent string
		wantErr     bool
	}{
		{
			name: "simple substitution",
			tpl: &Template{
				TitleTpl:   "Hello {{.name}}",
				ContentTpl: "Welcome, {{.name}}!",
			},
			params:      map[string]string{"name": "Alice"},
			wantTitle:   "Hello Alice",
			wantContent: "Welcome, Alice!",
		},
		{
			name: "multiple params",
			tpl: &Template{
				TitleTpl:   "{{.action}} for {{.user}}",
				ContentTpl: "Details: {{.detail}}",
			},
			params:      map[string]string{"action": "Notification", "user": "Bob", "detail": "Test message body"},
			wantTitle:   "Notification for Bob",
			wantContent: "Details: Test message body",
		},
		{
			name: "missing params renders as <no value>",
			tpl: &Template{
				TitleTpl:   "Hello {{.name}}",
				ContentTpl: "Your role is {{.role}}",
			},
			params:      map[string]string{},
			wantTitle:   "Hello <no value>",
			wantContent: "Your role is <no value>",
		},
		{
			name: "partial params",
			tpl: &Template{
				TitleTpl:   "{{.greeting}} {{.name}}",
				ContentTpl: "Message: {{.content}}",
			},
			params:      map[string]string{"name": "Charlie"},
			wantTitle:   "<no value> Charlie",
			wantContent: "Message: <no value>",
		},
		{
			name: "empty template strings",
			tpl: &Template{
				TitleTpl:   "",
				ContentTpl: "",
			},
			params:      map[string]string{"name": "Alice"},
			wantTitle:   "",
			wantContent: "",
		},
		{
			name: "empty title template with content",
			tpl: &Template{
				TitleTpl:   "",
				ContentTpl: "Hello {{.name}}",
			},
			params:      map[string]string{"name": "Alice"},
			wantTitle:   "",
			wantContent: "Hello Alice",
		},
		{
			name: "template with special characters",
			tpl: &Template{
				TitleTpl:   "Price: ${{.amount}}",
				ContentTpl: "Path: /user/{{.id}}/profile",
			},
			params:      map[string]string{"amount": "99.99", "id": "42"},
			wantTitle:   "Price: $99.99",
			wantContent: "Path: /user/42/profile",
		},
		{
			name: "template with newlines",
			tpl: &Template{
				TitleTpl:   "Alert: {{.severity}}",
				ContentTpl: "Line1: {{.a}}\nLine2: {{.b}}",
			},
			params:      map[string]string{"severity": "HIGH", "a": "foo", "b": "bar"},
			wantTitle:   "Alert: HIGH",
			wantContent: "Line1: foo\nLine2: bar",
		},
		{
			name: "complex template with multiple variable references",
			tpl: &Template{
				TitleTpl:   "[{{.app}}] {{.event}} - {{.status}}",
				ContentTpl: "User {{.user}} performed {{.action}} on {{.resource}} at {{.time}}",
			},
			params: map[string]string{
				"app":      "MyApp",
				"event":    "Deployment",
				"status":   "Success",
				"user":     "admin",
				"action":   "deploy",
				"resource": "v3.2.1",
				"time":     "2024-01-15 10:00:00",
			},
			wantTitle:   "[MyApp] Deployment - Success",
			wantContent: "User admin performed deploy on v3.2.1 at 2024-01-15 10:00:00",
		},
		{
			name: "nil params",
			tpl: &Template{
				TitleTpl:   "Hello {{.name}}",
				ContentTpl: "World",
			},
			params:      nil,
			wantTitle:   "Hello <no value>",
			wantContent: "World",
		},
		{
			name: "invalid title template syntax",
			tpl: &Template{
				TitleTpl:   "Hello {{.name}",
				ContentTpl: "World",
			},
			params:  map[string]string{"name": "Alice"},
			wantErr: true,
		},
		{
			name: "invalid content template syntax",
			tpl: &Template{
				TitleTpl:   "Hello {{.name}}",
				ContentTpl: "World {{.content",
			},
			params:  map[string]string{"name": "Alice"},
			wantErr: true,
		},
		{
			name: "interpolated dot in key",
			tpl: &Template{
				TitleTpl:   "{{.key.with.dots}}",
				ContentTpl: "",
			},
			params:      map[string]string{"key.with.dots": "value"},
			wantTitle:   "<no value>",
			wantContent: "",
		},
		{
			name: "reuse same param multiple times",
			tpl: &Template{
				TitleTpl:   "{{.x}} + {{.x}} = {{.y}}",
				ContentTpl: "{{.y}} - {{.x}} = {{.z}}",
			},
			params:      map[string]string{"x": "1", "y": "2"},
			wantTitle:   "1 + 1 = 2",
			wantContent: "2 - 1 = <no value>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, content, err := tt.tpl.Render(tt.params)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if title != tt.wantTitle {
				t.Errorf("title: got %q, want %q", title, tt.wantTitle)
			}
			if content != tt.wantContent {
				t.Errorf("content: got %q, want %q", content, tt.wantContent)
			}
		})
	}
}
