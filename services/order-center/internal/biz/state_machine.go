package biz

import (
	"context"
	"fmt"
	"time"
)

// OrderStatus represents the status of a work order.
type OrderStatus int8

const (
	StatusDraft       OrderStatus = 1
	StatusPublished   OrderStatus = 2
	StatusClaimed     OrderStatus = 3
	StatusInProgress  OrderStatus = 4
	StatusCompleted   OrderStatus = 5
	StatusRework      OrderStatus = 6
	StatusClosed      OrderStatus = 7
	StatusCancelled   OrderStatus = 8
	StatusAdminReview OrderStatus = 9
	StatusPaused      OrderStatus = 10
)

// ValidTransitions defines all allowed state transitions.
var ValidTransitions = map[OrderStatus][]OrderStatus{
	StatusDraft:       {StatusPublished, StatusCancelled},
	StatusPublished:   {StatusClaimed, StatusCancelled, StatusDraft},
	StatusClaimed:     {StatusInProgress, StatusPublished},
	StatusInProgress:  {StatusCompleted, StatusPublished},
	StatusCompleted:   {StatusClosed, StatusRework},
	StatusRework:      {StatusInProgress, StatusCompleted, StatusAdminReview},
	StatusAdminReview: {StatusClosed, StatusCompleted},
	StatusPaused:      {StatusInProgress, StatusCompleted},
	StatusCancelled:   {},
	StatusClosed:      {},
}

// Transition event type constants.
const (
	EventPublish            = "publish"
	EventUnpublish          = "unpublish"
	EventCancel             = "cancel"
	EventGrab               = "grab"
	EventStart              = "start"
	EventRecycleTimeout     = "recycle_timeout"
	EventRecycleForce       = "recycle_force"
	EventReportComplete     = "report_complete"
	EventQCPass             = "qc_pass"
	EventQCFail             = "qc_fail"
	EventReworkStart        = "rework_start"
	EventReworkReport       = "rework_report"
	EventAdminReviewTrigger = "admin_review_trigger"
	EventPause              = "pause"
	EventResume             = "resume"
	EventScrap              = "scrap"
	EventConcession         = "concession"
)

// Transition defines a state transition with optional condition and action.
type Transition struct {
	Target    OrderStatus
	Condition func(*Context) bool
	Action    func(*Context) error
	Label     string
}

// Context carries the execution context for a state transition.
type Context struct {
	Order      *WorkOrder
	OperatorID int64
	TenantID   int64
	Timestamp  time.Time
}

// StatusLog records a work order status change.
type StatusLog struct {
	ID          int64       `json:"id"`
	TenantID    int64       `json:"tenant_id"`
	WorkOrderID int64       `json:"work_order_id"`
	FromStatus  OrderStatus `json:"from_status"`
	ToStatus    OrderStatus `json:"to_status"`
	OperatorID  int64       `json:"operator_id"`
	Remark      string      `json:"remark"`
	CreatedAt   time.Time   `json:"created_at"`
}

// OutboxItem represents a transactional outbox message.
type OutboxItem struct {
	ID            int64      `json:"id"`
	TenantID      int64      `json:"tenant_id"`
	AggregateID   int64      `json:"aggregate_id"`
	AggregateType string     `json:"aggregate_type"`
	EventType     string     `json:"event_type"`
	StreamName    string     `json:"stream_name"`
	Payload       string     `json:"payload"`
	Status        string     `json:"status"`
	RetryCount    int8       `json:"retry_count"`
	ErrorMessage  string     `json:"error_message"`
	PublishedAt   *time.Time `json:"published_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

// Outbox status constants.
const (
	OutboxStatusPending   = "0"
	OutboxStatusPublished = "1"
	OutboxStatusFailed    = "2"
)

// StateMachine manages work order state transitions with transactional guarantees.
type StateMachine struct {
	transitions map[OrderStatus]map[OrderStatus]*Transition
	orderRepo   OrderRepo
	statusLog   StatusLogRepo
	outbox      OutboxRepo
}

// NewStateMachine creates a new StateMachine and initializes all valid transitions.
func NewStateMachine(orderRepo OrderRepo, statusLog StatusLogRepo, outbox OutboxRepo) *StateMachine {
	sm := &StateMachine{
		transitions: make(map[OrderStatus]map[OrderStatus]*Transition),
		orderRepo:   orderRepo,
		statusLog:   statusLog,
		outbox:      outbox,
	}
	sm.initTransitions()
	sm.registerActions()
	return sm
}

// initTransitions populates the transitions map from ValidTransitions.
func (sm *StateMachine) initTransitions() {
	for from, toList := range ValidTransitions {
		if sm.transitions[from] == nil {
			sm.transitions[from] = make(map[OrderStatus]*Transition)
		}
		for _, to := range toList {
			sm.transitions[from][to] = &Transition{
				Target: to,
				Label:  fmt.Sprintf("%d->%d", from, to),
			}
		}
	}
}

// registerActions attaches conditions and actions to specific transitions.
func (sm *StateMachine) registerActions() {
	// Draft -> Published: validate order completeness
	sm.addTransition(StatusDraft, StatusPublished, sm.canPublish, nil, EventPublish)

	// Published -> Claimed: grab action records the grab
	sm.addTransition(StatusPublished, StatusClaimed, nil, sm.onClaim, EventGrab)

	// Published -> Draft: unpublish (no special handling needed)
	sm.addTransition(StatusPublished, StatusDraft, nil, nil, EventUnpublish)

	// Claimed -> InProgress: start working
	sm.addTransition(StatusClaimed, StatusInProgress, nil, sm.onStart, EventStart)

	// Claimed -> Published: release back to pool (recycle / abandon)
	sm.addTransition(StatusClaimed, StatusPublished, nil, sm.onUnclaim, EventRecycleTimeout)

	// InProgress -> Completed: report completion
	sm.addTransition(StatusInProgress, StatusCompleted, nil, sm.onComplete, EventReportComplete)

	// InProgress -> Published: force recycle
	sm.addTransition(StatusInProgress, StatusPublished, nil, sm.onUnclaim, EventRecycleForce)

	// Completed -> Closed: close order (no condition)
	sm.addTransition(StatusCompleted, StatusClosed, nil, sm.onClose, EventQCPass)

	// Completed -> Rework: QC failed, return for rework
	sm.addTransition(StatusCompleted, StatusRework, nil, sm.onRework, EventQCFail)

	// Rework -> InProgress: restart rework
	sm.addTransition(StatusRework, StatusInProgress, nil, nil, EventReworkStart)

	// Rework -> Completed: rework done report
	sm.addTransition(StatusRework, StatusCompleted, nil, nil, EventReworkReport)

	// Rework -> AdminReview: escalate to admin
	sm.addTransition(StatusRework, StatusAdminReview, nil, nil, EventAdminReviewTrigger)

	// Pause / Resume (FIX-04, technical design 5.8)
	sm.addTransition(StatusInProgress, StatusPaused, nil, sm.onPause, EventPause)
	sm.addTransition(StatusPaused, StatusInProgress, nil, sm.onResume, EventResume)
	sm.addTransition(StatusPaused, StatusCompleted, nil, nil, EventQCPass) // QC while paused

	// AdminReview -> Closed: scrap or concession closes the order
	sm.addTransition(StatusAdminReview, StatusClosed, nil, sm.onScrap, EventScrap)

	// AdminReview -> Completed: admin approves as completed
	sm.addTransition(StatusAdminReview, StatusCompleted, nil, nil, EventConcession)
}

// addTransition registers a transition with condition and action overrides.
func (sm *StateMachine) addTransition(from, to OrderStatus, condition func(*Context) bool, action func(*Context) error, label string) {
	if sm.transitions[from] == nil {
		sm.transitions[from] = make(map[OrderStatus]*Transition)
	}
	sm.transitions[from][to] = &Transition{
		Target:    to,
		Condition: condition,
		Action:    action,
		Label:     label,
	}
}

// Execute performs a state transition within a database transaction.
// It validates the transition, checks conditions, updates the order status
// with an optimistic lock, executes custom actions, logs the status change,
// and inserts an outbox event -- all atomically.
func (sm *StateMachine) Execute(ctx context.Context, c *Context, targetStatus OrderStatus) error {
	fromStatus := c.Order.Status

	// Validate the transition exists.
	toMap, ok := sm.transitions[fromStatus]
	if !ok {
		return fmt.Errorf("%w: no transitions from %d", ErrInvalidTransition, fromStatus)
	}
	trans, ok := toMap[targetStatus]
	if !ok {
		return fmt.Errorf("%w: transition %d -> %d is not allowed", ErrInvalidTransition, fromStatus, targetStatus)
	}

	// Check the condition if present.
	if trans.Condition != nil && !trans.Condition(c) {
		return fmt.Errorf("%w: condition failed for transition %d -> %d (%s)", ErrConditionNotMet, fromStatus, targetStatus, trans.Label)
	}

	// Begin transaction.
	txCtx, tx, err := sm.orderRepo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Optimistic lock update: update status only if version matches.
	rows, err := sm.orderRepo.UpdateStatusAndVersion(txCtx, c.Order.ID, fromStatus, targetStatus, c.Order.Version)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: order %d version conflict", ErrConcurrentModify, c.Order.ID)
	}

	// Execute the action if present.
	if trans.Action != nil {
		if err := trans.Action(c); err != nil {
			return fmt.Errorf("execute action %s: %w", trans.Label, err)
		}
		// Persist domain fields that the action may have modified.
		if err := sm.persistActionFields(txCtx, c, targetStatus); err != nil {
			return fmt.Errorf("persist action fields: %w", err)
		}
	}

	// Insert status log.
	statusLog := &StatusLog{
		TenantID:    c.TenantID,
		WorkOrderID: c.Order.ID,
		FromStatus:  fromStatus,
		ToStatus:    targetStatus,
		OperatorID:  c.OperatorID,
		Remark:      trans.Label,
		CreatedAt:   c.Timestamp,
	}
	if err := sm.statusLog.Insert(txCtx, statusLog); err != nil {
		return fmt.Errorf("insert status log: %w", err)
	}

	// Insert outbox event.
	outboxItem := &OutboxItem{
		TenantID:      c.TenantID,
		AggregateID:   c.Order.ID,
		AggregateType: "work_order",
		EventType:     trans.Label,
		StreamName:    "work_order_events",
		Payload:       fmt.Sprintf(`{"order_id":%d,"order_no":"%s","from_status":%d,"to_status":%d,"operator_id":%d}`, c.Order.ID, c.Order.OrderNo, fromStatus, targetStatus, c.OperatorID),
		Status:        OutboxStatusPending,
		CreatedAt:     c.Timestamp,
	}
	if err := sm.outbox.Insert(txCtx, outboxItem); err != nil {
		return fmt.Errorf("insert outbox item: %w", err)
	}

	// Commit the transaction.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	// Update the context order status on success.
	c.Order.Status = targetStatus
	c.Order.Version++

	return nil
}

// -- Transition conditions --

func (sm *StateMachine) canPublish(c *Context) bool {
	return c.Order.Title != "" && c.Order.PlanStart != "" && c.Order.PlanEnd != ""
}

// -- Transition actions --

func (sm *StateMachine) onClaim(c *Context) error {
	c.Order.AssigneeID = c.OperatorID
	return nil
}

func (sm *StateMachine) onStart(c *Context) error {
	// Additional logic when work starts.
	return nil
}

func (sm *StateMachine) onUnclaim(c *Context) error {
	// Release the employee assignment when order goes back to pool.
	c.Order.AssigneeID = 0
	return nil
}

func (sm *StateMachine) onComplete(c *Context) error {
	// Additional logic on completion (triggers reporting).
	return nil
}

func (sm *StateMachine) onClose(c *Context) error {
	// Final close hook.
	return nil
}

func (sm *StateMachine) onRework(c *Context) error {
	// Increment rework counter (handled by the caller in practice).
	return nil
}

func (sm *StateMachine) onScrap(c *Context) error {
	// Scrap action hook.
	return nil
}

func (sm *StateMachine) onPause(c *Context) error {
	c.Order.Paused = true
	if c.Timestamp.IsZero() {
		c.Timestamp = time.Now()
	}
	c.Order.PausedAt = &c.Timestamp
	// total_pause_seconds will be updated on resume or periodic sync
	return nil
}

func (sm *StateMachine) onResume(c *Context) error {
	if c.Order.Paused && c.Order.PausedAt != nil {
		pausedDuration := time.Since(*c.Order.PausedAt).Seconds()
		c.Order.TotalPauseSeconds += int(pausedDuration)
	}
	c.Order.Paused = false
	c.Order.PausedAt = nil
	return nil
}

// persistActionFields persists domain fields modified by a transition action.
// Must be called within the Execute() transaction.
func (sm *StateMachine) persistActionFields(ctx context.Context, c *Context, targetStatus OrderStatus) error {
	fields := make(map[string]interface{})

	switch targetStatus {
	case StatusClaimed:
		// onClaim set AssigneeID = OperatorID
		fields["grab_employee_id"] = c.Order.AssigneeID
	case StatusPublished:
		// onUnclaim reset AssigneeID = 0
		fields["grab_employee_id"] = c.Order.AssigneeID
	case StatusCompleted:
		// onComplete / ReportComplete may set completed_qty
		if c.Order.CompletedQty > 0 {
			fields["completed_qty"] = c.Order.CompletedQty
		}
		if c.Order.ScrappedQty > 0 {
			fields["scrapped_qty"] = c.Order.ScrappedQty
		}
	case StatusPaused:
		fields["paused"] = true
		if c.Order.PausedAt != nil {
			fields["paused_at"] = c.Order.PausedAt
		}
		if c.Order.PauseReason != "" {
			fields["pause_reason"] = c.Order.PauseReason
		}
	case StatusInProgress: // resume from paused
		if c.Order.Paused {
			fields["paused"] = false
			fields["paused_at"] = nil
			fields["total_pause_seconds"] = c.Order.TotalPauseSeconds
		}
	}

	if len(fields) > 0 {
		return sm.orderRepo.UpdateOrderFields(ctx, c.Order.ID, fields)
	}
	return nil
}

// GetStatusLogs returns status change logs for a work order.
func (sm *StateMachine) GetStatusLogs(ctx context.Context, orderID int64) ([]*StatusLog, error) {
	return sm.statusLog.ListByOrderID(ctx, orderID)
}
