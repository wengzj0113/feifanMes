package biz

import "context"

// mockMessageRepo implements MessageRepo for testing.
type mockMessageRepo struct {
	createFn          func(ctx context.Context, msgs []*Message) error
	findByUserIdFn    func(ctx context.Context, userId, isRead, page, pageSize int32) ([]*Message, int32, error)
	markReadFn        func(ctx context.Context, messageId, userId int64) error
	markAllReadFn     func(ctx context.Context, userId int64) error
	getUnreadCountFn  func(ctx context.Context, userId int64) (int32, error)
}

func (m *mockMessageRepo) Create(ctx context.Context, msgs []*Message) error {
	return m.createFn(ctx, msgs)
}

func (m *mockMessageRepo) FindByUserId(ctx context.Context, userId, isRead, page, pageSize int32) ([]*Message, int32, error) {
	return m.findByUserIdFn(ctx, userId, isRead, page, pageSize)
}

func (m *mockMessageRepo) MarkRead(ctx context.Context, messageId, userId int64) error {
	return m.markReadFn(ctx, messageId, userId)
}

func (m *mockMessageRepo) MarkAllRead(ctx context.Context, userId int64) error {
	return m.markAllReadFn(ctx, userId)
}

func (m *mockMessageRepo) GetUnreadCount(ctx context.Context, userId int64) (int32, error) {
	return m.getUnreadCountFn(ctx, userId)
}

// mockTemplateRepo implements TemplateRepo for testing.
type mockTemplateRepo struct {
	createFn          func(ctx context.Context, t *Template) error
	updateFn          func(ctx context.Context, t *Template) error
	findByCodeFn      func(ctx context.Context, tenantId int64, code string) (*Template, error)
	findByEventTypeFn func(ctx context.Context, tenantId int64, eventType string) (*Template, error)
	listFn            func(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Template, int32, error)
}

func (m *mockTemplateRepo) Create(ctx context.Context, t *Template) error {
	return m.createFn(ctx, t)
}

func (m *mockTemplateRepo) Update(ctx context.Context, t *Template) error {
	return m.updateFn(ctx, t)
}

func (m *mockTemplateRepo) FindByCode(ctx context.Context, tenantId int64, code string) (*Template, error) {
	return m.findByCodeFn(ctx, tenantId, code)
}

func (m *mockTemplateRepo) FindByEventType(ctx context.Context, tenantId int64, eventType string) (*Template, error) {
	return m.findByEventTypeFn(ctx, tenantId, eventType)
}

func (m *mockTemplateRepo) List(ctx context.Context, tenantId int64, page, pageSize int32) ([]*Template, int32, error) {
	return m.listFn(ctx, tenantId, page, pageSize)
}

// mockPushChannelRepo implements PushChannelRepo for testing.
type mockPushChannelRepo struct {
	getByTenantFn func(ctx context.Context, tenantId int64) ([]*PushChannel, error)
	updateFn      func(ctx context.Context, c *PushChannel) error
}

func (m *mockPushChannelRepo) GetByTenant(ctx context.Context, tenantId int64) ([]*PushChannel, error) {
	return m.getByTenantFn(ctx, tenantId)
}

func (m *mockPushChannelRepo) Update(ctx context.Context, c *PushChannel) error {
	return m.updateFn(ctx, c)
}

// mockUserPreferenceRepo implements UserPreferenceRepo for testing.
type mockUserPreferenceRepo struct {
	getFn    func(ctx context.Context, userId, tenantId int64) ([]*UserPreference, error)
	updateFn func(ctx context.Context, prefs []*UserPreference) error
}

func (m *mockUserPreferenceRepo) Get(ctx context.Context, userId, tenantId int64) ([]*UserPreference, error) {
	return m.getFn(ctx, userId, tenantId)
}

func (m *mockUserPreferenceRepo) Update(ctx context.Context, prefs []*UserPreference) error {
	return m.updateFn(ctx, prefs)
}

// mockSender implements Sender for testing.
type mockSender struct {
	sendFn func(tenantId int64, userIds []int64, title, content string) error
}

func (m *mockSender) Send(tenantId int64, userIds []int64, title, content string) error {
	return m.sendFn(tenantId, userIds, title, content)
}
