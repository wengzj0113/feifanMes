package biz

import (
	"context"
	"errors"
	"sync"
)

// -- Shared mock types --

// mockTx implements Tx for testing.
type mockTx struct {
	commitErr   error
	rollbackErr error
	committed   bool
	rolledBack  bool
}

func (m *mockTx) Commit() error {
	m.committed = true
	return m.commitErr
}

func (m *mockTx) Rollback() error {
	m.rolledBack = true
	return m.rollbackErr
}

// mockOrderRepo provides a stateful flexible mock of OrderRepo.
type mockOrderRepo struct {
	mu     sync.Mutex
	orders map[int64]*WorkOrder
	seq    int64

	beginTxFunc               func(ctx context.Context) (context.Context, Tx, error)
	createFunc                func(ctx context.Context, o *WorkOrder) error
	updateFunc                func(ctx context.Context, o *WorkOrder) error
	updateStatusAndVersionFunc func(ctx context.Context, id int64, currentStatus, targetStatus OrderStatus, currentVersion int32) (int64, error)
	listFunc                  func(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error)
	incrementGrabCountFunc    func(ctx context.Context, id int64) error
	listByRouteBatchFunc      func(ctx context.Context, tenantID int64, batch string) ([]*WorkOrder, error)
}

func newMockOrderRepo() *mockOrderRepo {
	return &mockOrderRepo{
		orders: make(map[int64]*WorkOrder),
		seq:    0,
	}
}

func (m *mockOrderRepo) createOrder(o *WorkOrder) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if o.ID == 0 {
		m.seq++
		o.ID = m.seq
	}
	cp := *o
	m.orders[o.ID] = &cp
}

func (m *mockOrderRepo) Create(ctx context.Context, o *WorkOrder) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, o)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if o.ID == 0 {
		m.seq++
		o.ID = m.seq
	}
	cp := *o
	m.orders[o.ID] = &cp
	return nil
}

func (m *mockOrderRepo) Update(ctx context.Context, o *WorkOrder) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, o)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.orders[o.ID]; !ok {
		return errors.New("not found")
	}
	cp := *o
	m.orders[o.ID] = &cp
	return nil
}

func (m *mockOrderRepo) FindByID(ctx context.Context, id int64) (*WorkOrder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if o, ok := m.orders[id]; ok {
		return o, nil
	}
	return nil, nil
}

func (m *mockOrderRepo) FindByOrderNo(ctx context.Context, orderNo string) (*WorkOrder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.orders {
		if o.OrderNo == orderNo {
			return o, nil
		}
	}
	return nil, nil
}

func (m *mockOrderRepo) List(ctx context.Context, tenantID int64, filter OrderFilter, page, pageSize int32) ([]*WorkOrder, int32, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, tenantID, filter, page, pageSize)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*WorkOrder
	for _, o := range m.orders {
		if o.TenantID != tenantID {
			continue
		}
		if filter.Status != nil && o.Status != *filter.Status {
			continue
		}
		result = append(result, o)
	}
	return result, int32(len(result)), nil
}

func (m *mockOrderRepo) UpdateStatusAndVersion(ctx context.Context, id int64, currentStatus, targetStatus OrderStatus, currentVersion int32) (int64, error) {
	if m.updateStatusAndVersionFunc != nil {
		return m.updateStatusAndVersionFunc(ctx, id, currentStatus, targetStatus, currentVersion)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if o, ok := m.orders[id]; ok && o.Status == currentStatus && o.Version == currentVersion {
		o.Status = targetStatus
		return 1, nil
	}
	return 0, nil
}

func (m *mockOrderRepo) BeginTx(ctx context.Context) (context.Context, Tx, error) {
	if m.beginTxFunc != nil {
		return m.beginTxFunc(ctx)
	}
	return ctx, &mockTx{}, nil
}

func (m *mockOrderRepo) UpdateOrderFields(ctx context.Context, id int64, fields map[string]interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if o, ok := m.orders[id]; ok {
		if v, ok := fields["grab_employee_id"]; ok {
			o.AssigneeID, _ = v.(int64)
		}
		if v, ok := fields["completed_qty"]; ok {
			o.CompletedQty, _ = v.(int)
		}
		if v, ok := fields["scrapped_qty"]; ok {
			o.ScrappedQty, _ = v.(int)
		}
	}
	return nil
}

func (m *mockOrderRepo) IncrementGrabCount(ctx context.Context, id int64) error {
	if m.incrementGrabCountFunc != nil {
		return m.incrementGrabCountFunc(ctx, id)
	}
	return nil
}

func (m *mockOrderRepo) ListByRouteBatch(ctx context.Context, tenantID int64, batch string) ([]*WorkOrder, error) {
	if m.listByRouteBatchFunc != nil {
		return m.listByRouteBatchFunc(ctx, tenantID, batch)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*WorkOrder
	for _, o := range m.orders {
		if o.TenantID == tenantID && o.RouteBatchID == batch {
			result = append(result, o)
		}
	}
	return result, nil
}

// mockStatusLogRepo provides a stateful mock of StatusLogRepo.
type mockStatusLogRepo struct {
	mu     sync.Mutex
	logs   []*StatusLog
	insertFunc func(ctx context.Context, log *StatusLog) error
}

func newMockStatusLogRepo() *mockStatusLogRepo {
	return &mockStatusLogRepo{}
}

func (m *mockStatusLogRepo) Insert(ctx context.Context, log *StatusLog) error {
	if m.insertFunc != nil {
		return m.insertFunc(ctx, log)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	log.ID = int64(len(m.logs) + 1)
	m.logs = append(m.logs, log)
	return nil
}

func (m *mockStatusLogRepo) ListByOrderID(ctx context.Context, orderID int64) ([]*StatusLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*StatusLog
	for _, l := range m.logs {
		if l.WorkOrderID == orderID {
			result = append(result, l)
		}
	}
	return result, nil
}

// mockOutboxRepo provides a stateful mock of OutboxRepo.
type mockOutboxRepo struct {
	mu       sync.Mutex
	items    []*OutboxItem
	insertFunc    func(ctx context.Context, item *OutboxItem) error
	findPendingFunc func(ctx context.Context, limit int) ([]*OutboxItem, error)
}

func newMockOutboxRepo() *mockOutboxRepo {
	return &mockOutboxRepo{}
}

func (m *mockOutboxRepo) Insert(ctx context.Context, item *OutboxItem) error {
	if m.insertFunc != nil {
		return m.insertFunc(ctx, item)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	item.ID = int64(len(m.items) + 1)
	m.items = append(m.items, item)
	return nil
}

func (m *mockOutboxRepo) FindPending(ctx context.Context, limit int) ([]*OutboxItem, error) {
	if m.findPendingFunc != nil {
		return m.findPendingFunc(ctx, limit)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*OutboxItem
	for _, item := range m.items {
		if item.Status == OutboxStatusPending || item.Status == "" {
			result = append(result, item)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func (m *mockOutboxRepo) MarkPublished(ctx context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, item := range m.items {
		if item.ID == id {
			item.Status = OutboxStatusPublished
			break
		}
	}
	return nil
}

func (m *mockOutboxRepo) MarkFailed(ctx context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, item := range m.items {
		if item.ID == id {
			item.Status = OutboxStatusFailed
			break
		}
	}
	return nil
}

// mockGrabRecordRepo provides a stateful mock of GrabRecordRepo.
type mockGrabRecordRepo struct {
	mu      sync.Mutex
	records map[int64]*GrabRecord
	seq     int64
	insertFunc func(ctx context.Context, record *GrabRecord) error
}

func newMockGrabRecordRepo() *mockGrabRecordRepo {
	return &mockGrabRecordRepo{
		records: make(map[int64]*GrabRecord),
	}
}

func (m *mockGrabRecordRepo) Insert(ctx context.Context, record *GrabRecord) error {
	if m.insertFunc != nil {
		return m.insertFunc(ctx, record)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	record.ID = m.seq
	cp := *record
	m.records[record.ID] = &cp
	return nil
}

func (m *mockGrabRecordRepo) FindByOrderID(ctx context.Context, orderID int64) (*GrabRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.records {
		if r.WorkOrderID == orderID {
			return r, nil
		}
	}
	return nil, nil
}

func (m *mockGrabRecordRepo) UpdateStatus(ctx context.Context, id int64, status int8) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.records[id]; ok {
		r.Status = status
	}
	return nil
}

// mockHoursRepo provides a stateful mock of HoursRepo.
type mockHoursRepo struct {
	mu    sync.Mutex
	hours []*WorkHours
	recordFunc func(ctx context.Context, h *WorkHours) error
}

func newMockHoursRepo() *mockHoursRepo {
	return &mockHoursRepo{}
}

func (m *mockHoursRepo) Record(ctx context.Context, h *WorkHours) error {
	if m.recordFunc != nil {
		return m.recordFunc(ctx, h)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	h.ID = int64(len(m.hours) + 1)
	m.hours = append(m.hours, h)
	return nil
}

func (m *mockHoursRepo) GetByOrderID(ctx context.Context, orderID int64) ([]*WorkHours, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*WorkHours
	for _, h := range m.hours {
		if h.WorkOrderID == orderID {
			result = append(result, h)
		}
	}
	return result, nil
}

func (m *mockHoursRepo) GetEmployeeMonthly(ctx context.Context, employeeID, tenantID int64, month string) ([]*WorkHours, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*WorkHours
	for _, h := range m.hours {
		if h.EmployeeID == employeeID && h.TenantID == tenantID && h.YearMonth == month {
			result = append(result, h)
		}
	}
	return result, nil
}

// mockInspectionRepo provides a stateful mock of InspectionRepo.
type mockInspectionRepo struct {
	mu           sync.Mutex
	inspections  []*Inspection
	createFunc   func(ctx context.Context, i *Inspection) error
	findByIDFunc func(ctx context.Context, id int64) (*Inspection, error)
	listFunc     func(ctx context.Context, orderID int64, page, pageSize int32) ([]*Inspection, int32, error)
}

func newMockInspectionRepo() *mockInspectionRepo {
	return &mockInspectionRepo{}
}

func (m *mockInspectionRepo) Create(ctx context.Context, i *Inspection) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, i)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	i.ID = int64(len(m.inspections) + 1)
	m.inspections = append(m.inspections, i)
	return nil
}

func (m *mockInspectionRepo) FindByID(ctx context.Context, id int64) (*Inspection, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ins := range m.inspections {
		if ins.ID == id {
			return ins, nil
		}
	}
	return nil, nil
}

func (m *mockInspectionRepo) ListByOrderID(ctx context.Context, orderID int64, page, pageSize int32) ([]*Inspection, int32, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, orderID, page, pageSize)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*Inspection
	for _, ins := range m.inspections {
		if ins.WorkOrderID == orderID {
			result = append(result, ins)
		}
	}
	return result, int32(len(result)), nil
}

func (m *mockInspectionRepo) List(ctx context.Context, tenantID int64, page, pageSize int32, status string) ([]*Inspection, int32, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.inspections, int32(len(m.inspections)), nil
}

// mockEventBus provides a mock of EventBus.
type mockEventBus struct {
	published []struct {
		Stream  string
		Payload []byte
	}
	publishFunc func(stream string, payload []byte) error
}

func newMockEventBus() *mockEventBus {
	return &mockEventBus{}
}

func (m *mockEventBus) Publish(stream string, payload []byte) error {
	if m.publishFunc != nil {
		return m.publishFunc(stream, payload)
	}
	m.published = append(m.published, struct {
		Stream  string
		Payload []byte
	}{stream, payload})
	return nil
}
