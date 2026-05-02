with open(r'D:\claudecode\feifanMES\doc\design\技术方案设计-V1.0.md', 'r', encoding='utf-8') as f:
    content = f.read()

# ===== B3: Add Auth API section before 工单管理API =====
auth_api_section = """
#### 认证API (api-gateway)

| 方法 | 路径 | 说明 | 权限 | 请求体 | 响应 |
|------|------|------|------|--------|------|
| POST | /api/v1/auth/login | 账号密码登录 | 无需认证 | LoginReq\{username,password,tenant_code\} | LoginVO\{token,refresh_token,expires_in\} |
| POST | /api/v1/auth/refresh | 刷新Token | 无需认证(使用refresh_token) | RefreshReq\{refresh_token\} | LoginVO |
| POST | /api/v1/auth/logout | 登出(失效当前token) | ALL(需登录) | — | — |
| GET | /api/v1/auth/me | 当前登录用户信息+权限 | ALL(需登录) | — | UserVO |

**认证流程说明**:
- login验证username+password+tenant_code，返回access_token(2h有效)+refresh_token(7天)
- refresh_token单次使用，每次刷新发放新refresh_token(轮转机制)
- logout将当前access_token加入Redis黑名单(剩余TTL内不可用)
- /api/v1/auth/* 前缀不在api-gateway的JWT校验范围内(白名单)，由auth handler自行处理

"""

old_work_order_api = "#### 工单管理API (work-order-service)"
new_work_order_api = auth_api_section + "#### 工单管理API (work-order-service)"
content = content.replace(old_work_order_api, new_work_order_api, 1)
print("B3: Auth API endpoints added")

# ===== C1 + C2 + C5: State machine fixes =====
# Replace the entire state machine code block
old_sm_code_start = "```go\n// state_machine.go — 依赖注入版(架构评审P0-02/03修正)"
old_sm_code_end = "    return nil\n}"

new_sm_code = """```go
// state_machine.go — 依赖注入版(架构评审P0-02/03+P0-13最终修正)

// 工单状态常量(类型安全)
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
)

// 合法状态转换矩阵(源状态→目标状态列表)
var validTransitions = map[OrderStatus][]OrderStatus{
    StatusDraft:       {StatusPublished, StatusCancelled},
    StatusPublished:   {StatusClaimed, StatusCancelled, StatusDraft}, // FIX-18: 撤销发布
    StatusClaimed:     {StatusInProgress, StatusPublished},           // 60min回收→published
    StatusInProgress:  {StatusCompleted, StatusPublished},            // 强制回收→published
    StatusCompleted:   {StatusClosed, StatusRework},
    StatusRework:      {StatusInProgress, StatusCompleted, StatusAdminReview},
    StatusAdminReview: {StatusClosed, StatusCompleted},               // 报废/让步接收
    StatusCancelled:   {},  // 终态
    StatusClosed:      {},  // 终态
}

// Transition定义
type Transition struct {
    Target    OrderStatus
    Condition func(*Context) bool
    Action    func(*Context) error
    Label     string // 操作名称,用于事件类型
}

// Context承载状态转换的上下文
type Context struct {
    Order      *WorkOrder
    OperatorId int64
    TenantId   int64
    Timestamp  time.Time
}

// WorkOrder核心字段(状态机关注)
type WorkOrder struct {
    Id      int64
    Status  OrderStatus
    Version int32
}

// OutboxItem
type OutboxItem struct {
    Id           int64
    AggregateId  int64
    EventType    string
    StreamName   string
    Payload      json.RawMessage
}

// 错误定义
var (
    ErrInvalidTransition = errors.New("invalid status transition")
    ErrConditionNotMet   = errors.New("transition condition not met")
    ErrConcurrentConflict = errors.New("concurrent modification conflict")
)

// StateMachine — 依赖注入版
type StateMachine struct {
    transitions map[OrderStatus]map[OrderStatus]*Transition
    orderRepo   OrderRepository
    statusLog   StatusLogRepository
    outbox      OutboxRepository
    eventBus    EventBus
}

type OrderRepository interface {
    FindById(ctx context.Context, id int64) (*WorkOrder, error)
    UpdateStatusAndVersion(ctx context.Context, id int64, currentStatus OrderStatus,
        targetStatus OrderStatus, currentVersion int32) (int64, error)
    BeginTx(ctx context.Context) (Tx, error)
}

type StatusLogRepository interface {
    Insert(ctx context.Context, orderId int64, from, to OrderStatus, operatorId int64) error
}

type OutboxRepository interface {
    Insert(ctx context.Context, aggregateId int64, aggregateType string,
        eventType string, payload json.RawMessage) error
    FindPending(ctx context.Context, limit int) ([]OutboxItem, error)
    MarkPublished(ctx context.Context, id int64) error
    MarkFailed(ctx context.Context, id int64) error
}

type EventBus interface {
    Publish(stream string, item OutboxItem) error
}

func NewStateMachine(orderRepo OrderRepository, statusLog StatusLogRepository,
    outbox OutboxRepository, eventBus EventBus) *StateMachine {
    sm := &StateMachine{
        orderRepo:  orderRepo,
        statusLog:  statusLog,
        outbox:     outbox,
        eventBus:   eventBus,
        transitions: make(map[OrderStatus]map[OrderStatus]*Transition),
    }
    sm.registerTransitions()
    return sm
}

// registerTransitions 注册所有合法转换路径及对应条件/动作
func (sm *StateMachine) registerTransitions() {
    // 草稿→发布
    sm.addTransition(StatusDraft, StatusPublished, func(c *Context) bool {
        return c.Order.Id > 0
    }, func(c *Context) error {
        return nil // 发布动作：状态已更新，联动由业务service处理
    }, "publish")

    // 发布→草稿(撤销发布,FIX-18: 5分钟内且无人抢单)
    sm.addTransition(StatusPublished, StatusDraft, func(c *Context) bool {
        return c.Order.Id > 0 // 具体5min+无人抢单条件在业务层校验
    }, nil, "unpublish")

    // 发布→取消
    sm.addTransition(StatusPublished, StatusCancelled, nil, nil, "cancel")

    // 发布→已抢
    sm.addTransition(StatusPublished, StatusClaimed, nil, nil, "grab")

    // 已抢→执行中(扫码开工)
    sm.addTransition(StatusClaimed, StatusInProgress, nil, nil, "start")

    // 已抢→发布(超时60分钟回收)
    sm.addTransition(StatusClaimed, StatusPublished, nil, nil, "recycle_timeout")

    // 执行中→待质检(报工完成)
    sm.addTransition(StatusInProgress, StatusCompleted, nil, nil, "report_complete")

    // 执行中→发布(强制回收)
    sm.addTransition(StatusInProgress, StatusPublished, nil, nil, "recycle_force")

    // 待质检→关闭(合格)
    sm.addTransition(StatusCompleted, StatusClosed, nil, nil, "qc_pass")

    // 待质检→返工(不合格)
    sm.addTransition(StatusCompleted, StatusRework, nil, nil, "qc_fail")

    // 返工→执行中(重新开工)
    sm.addTransition(StatusRework, StatusInProgress, nil, nil, "rework_start")

    // 返工→待质检(返工后重新报工)
    sm.addTransition(StatusRework, StatusCompleted, func(c *Context) bool {
        return true // rework_count < 3 在业务层校验
    }, nil, "rework_report")

    // 返工→待审核(3次返工后)
    sm.addTransition(StatusRework, StatusAdminReview, func(c *Context) bool {
        return true // rework_count >= 3 在业务层校验
    }, nil, "admin_review_trigger")

    // 待审核→关闭(报废)
    sm.addTransition(StatusAdminReview, StatusClosed, nil, nil, "scrap")

    // 待审核→关闭(让步接收)
    sm.addTransition(StatusAdminReview, StatusCompleted, nil, nil, "concession")
}

func (sm *StateMachine) addTransition(from, to OrderStatus, condition func(*Context) bool,
    action func(*Context) error, label string) {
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

// Execute 执行状态转换(P0-02/03事务+乐观锁+发件箱修正)
func (sm *StateMachine) Execute(ctx context.Context, c *Context, targetStatus OrderStatus) error {
    currentStatus := c.Order.Status

    // 1. 校验转换合法性
    transition, ok := sm.transitions[currentStatus][targetStatus]
    if !ok {
        return ErrInvalidTransition
    }

    // 2. 校验条件
    if transition.Condition != nil && !transition.Condition(c) {
        return ErrConditionNotMet
    }

    // 3. 开启DB事务
    tx, err := sm.orderRepo.BeginTx(ctx)
    if err != nil {
        return fmt.Errorf("begin tx: %w", err)
    }
    defer tx.Rollback() // Commit成功后defer自动变为no-op

    // 4. 乐观锁更新(version字段)
    affected, err := sm.orderRepo.UpdateStatusAndVersion(ctx, c.Order.Id,
        currentStatus, targetStatus, c.Order.Version)
    if err != nil {
        return fmt.Errorf("update status: %w", err)
    }
    if affected == 0 {
        return ErrConcurrentConflict
    }

    // 5. 执行联动动作(同一事务内)
    if transition.Action != nil {
        if err := transition.Action(c); err != nil {
            return fmt.Errorf("transition action: %w", err)
        }
    }

    // 6. 记录状态日志(同一事务)
    if err := sm.statusLog.Insert(ctx, c.Order.Id, int8(currentStatus), int8(targetStatus), c.OperatorId); err != nil {
        return fmt.Errorf("insert status log: %w", err)
    }

    // 7. 写入事务发件箱(同一事务)
    eventPayload, err := json.Marshal(map[string]interface{}{
        "order_id":    c.Order.Id,
        "from_status": currentStatus,
        "to_status":   targetStatus,
        "operator_id": c.OperatorId,
        "timestamp":   time.Now(),
    })
    if err != nil {
        return fmt.Errorf("marshal event payload: %w", err)
    }
    if err := sm.outbox.Insert(ctx, c.Order.Id, "work_order",
        "work-order."+transition.Label, eventPayload); err != nil {
        return fmt.Errorf("insert outbox: %w", err)
    }

    // 8. 提交事务
    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit tx: %w", err)
    }

    // 9. 事务已提交——由OutboxWorker定时扫描负责发布(去除了PublishDeferred避免双发)
    return nil
}

// OutboxWorker 独立协程:定期扫描outbox表,确保事件最终送达Redis Stream
func (sm *StateMachine) OutboxWorker(ctx context.Context) {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            items, err := sm.outbox.FindPending(ctx, 100)
            if err != nil {
                continue // DB错误跳过本轮,下次重试
            }
            for _, item := range items {
                if err := sm.eventBus.Publish(item.StreamName, item); err != nil {
                    sm.outbox.MarkFailed(ctx, item.Id)
                    continue
                }
                sm.outbox.MarkPublished(ctx, item.Id)
            }
        case <-ctx.Done():
            return
        }
    }
}"""

# Find the exact start of the state machine code block
sm_anchor = "// state_machine.go — 依赖注入版(架构评审P0-02/03修正)"
if sm_anchor in content:
    # Find the boundaries - from ```go above to the end of OutboxWorker
    # Replace everything from the ```go before our anchor to the closing ``` after OutboxWorker
    start_marker = "```go\n// state_machine.go"
    end_marker = "        }\n    }\n}"

    # Find the start
    start_idx = content.find(start_marker)
    if start_idx >= 0:
        # Find the end - after OutboxWorker function
        end_idx = content.find("```\n\n### 5.3", start_idx)
        if end_idx >= 0:
            before = content[:start_idx]
            after = content[end_idx:]
            content = before + new_sm_code + "\n```\n" + after
            print("C1+C2+C5: State machine code fully rewritten")
        else:
            print("ERROR: Could not find end of state machine section")
    else:
        print("ERROR: Could not find start of state machine code")
else:
    print("ERROR: State machine anchor not found")

with open(r'D:\claudecode\feifanMES\doc\design\技术方案设计-V1.0.md', 'w', encoding='utf-8') as f:
    f.write(content)

print(f"\nAll fixes applied. File size: {len(content)} chars")
