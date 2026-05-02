-- ============================================================================
-- V1.0__init_schema.sql
-- feifanMES 初始表结构
-- MySQL 8.0
-- ============================================================================

-- 1. 租户表
CREATE TABLE IF NOT EXISTS tenant (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_code     VARCHAR(32) NOT NULL COMMENT '租户编码',
    tenant_name     VARCHAR(100) NOT NULL COMMENT '租户名称',
    contact         VARCHAR(50) COMMENT '联系人',
    phone           VARCHAR(20) COMMENT '联系电话',
    status          TINYINT DEFAULT 1 COMMENT '1-正常 0-禁用',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_code (tenant_code, deleted_at),
    UNIQUE KEY uk_tenant_code (tenant_code)
) COMMENT '租户表';

-- 2. 用户表
CREATE TABLE IF NOT EXISTS user (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL COMMENT '租户ID',
    username        VARCHAR(64) NOT NULL COMMENT '登录名',
    password        VARCHAR(256) NOT NULL COMMENT 'bcrypt哈希',
    nickname        VARCHAR(100) COMMENT '显示名',
    phone           VARCHAR(20) COMMENT '手机号',
    email           VARCHAR(100) COMMENT '邮箱',
    avatar          VARCHAR(500) COMMENT '头像URL',
    status          TINYINT DEFAULT 1 COMMENT '1-正常 0-禁用',
    dept_id         BIGINT COMMENT '部门ID',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_username (tenant_id, username, deleted_at),
    INDEX idx_tenant (tenant_id),
    INDEX idx_dept (tenant_id, dept_id)
) COMMENT '用户表';

-- 3. 角色表
CREATE TABLE IF NOT EXISTS role (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL COMMENT '租户ID',
    role_code       VARCHAR(32) NOT NULL COMMENT '角色编码(ROLE_ADMIN/PLANNER/WORKER/QC/QC_SUPER/MANAGER)',
    role_name       VARCHAR(100) NOT NULL COMMENT '角色名称',
    description     VARCHAR(500) COMMENT '角色描述',
    permissions     JSON COMMENT '权限列表',
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_role (tenant_id, role_code, deleted_at)
) COMMENT '角色表';

-- 4. 用户角色关联表
CREATE TABLE IF NOT EXISTS user_role (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    user_id         BIGINT NOT NULL,
    role_code       VARCHAR(32) NOT NULL COMMENT 'ROLE_ADMIN/PLANNER/WORKER/QC/QC_SUPER/MANAGER',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_user_role (tenant_id, user_id, role_code, deleted_at),
    INDEX idx_role (tenant_id, role_code)
) COMMENT '用户角色关联表';

-- 5. 部门表
CREATE TABLE IF NOT EXISTS department (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    dept_name       VARCHAR(100) NOT NULL,
    parent_id       BIGINT DEFAULT 0 COMMENT '父部门ID',
    dept_level      TINYINT DEFAULT 1 COMMENT '层级',
    sort_order      INT DEFAULT 0,
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_dept_name (tenant_id, dept_name, deleted_at),
    INDEX idx_parent (tenant_id, parent_id),
    INDEX idx_level (tenant_id, dept_level)
) COMMENT '部门表';

-- 6. 工单表
CREATE TABLE IF NOT EXISTS work_order (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_no        VARCHAR(32) NOT NULL COMMENT '工单编号(WO+日期+序列)',
    order_type      TINYINT NOT NULL COMMENT '1-PS工序 2-BJ部件加工 3-JS技术开发 4-SH售后 5-BM部门岗位',
    title           VARCHAR(200) NOT NULL COMMENT '工单标题',
    description     TEXT COMMENT '工单描述',
    status          TINYINT NOT NULL DEFAULT 1 COMMENT '1-草稿 2-已发布 3-已抢 4-执行中 5-待质检 6-返工 7-已关闭 8-已取消 9-待审核',
    priority        TINYINT DEFAULT 2 COMMENT '1-低 2-中 3-高 4-紧急',
    tenant_id       BIGINT NOT NULL,
    dept_id         BIGINT COMMENT '负责部门',
    material_id     BIGINT COMMENT '关联物料',
    material_name   VARCHAR(200) COMMENT '物料名称(冗余)',
    quantity        DECIMAL(12,2) DEFAULT 0 COMMENT '计划数量',
    unit            VARCHAR(10) COMMENT '单位',
    product_id      BIGINT COMMENT '关联产品',
    product_name    VARCHAR(200) COMMENT '产品名称(冗余)',
    assignee_id     BIGINT COMMENT '指派人',
    assignee_name   VARCHAR(100) COMMENT '指派人姓名(冗余)',
    reviewer_id     BIGINT COMMENT '审核人',
    reviewer_name   VARCHAR(100) COMMENT '审核人姓名(冗余)',
    plan_start      DATETIME COMMENT '计划开始时间',
    plan_end        DATETIME COMMENT '计划结束时间',
    actual_start    DATETIME COMMENT '实际开始时间',
    actual_end      DATETIME COMMENT '实际结束时间',
    rework_count    TINYINT DEFAULT 0 COMMENT '返工次数',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_order_no (order_no, deleted_at),
    INDEX idx_tenant_status (tenant_id, status),
    INDEX idx_tenant_dept (tenant_id, dept_id),
    INDEX idx_assignee (tenant_id, assignee_id),
    INDEX idx_date_range (tenant_id, plan_start, plan_end),
    INDEX idx_pool (tenant_id, status, created_at) COMMENT '抢单池查询'
) COMMENT '工单表';

-- 7. 工单抢单记录表
CREATE TABLE IF NOT EXISTS work_order_grab (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    work_order_id   BIGINT NOT NULL,
    user_id         BIGINT NOT NULL COMMENT '抢单人',
    grabbed_at      DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '抢单时间',
    deadline_at     DATETIME COMMENT '开工截止时间(抢单+60min)',
    status          TINYINT DEFAULT 1 COMMENT '1-有效 2-超时释放 3-主动释放',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_grab (tenant_id, work_order_id, deleted_at),
    INDEX idx_user (tenant_id, user_id),
    INDEX idx_deadline (tenant_id, status, deadline_at)
) COMMENT '工单抢单记录表';

-- 8. 质检记录表
CREATE TABLE IF NOT EXISTS quality_inspection (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    work_order_id   BIGINT NOT NULL,
    inspection_type TINYINT DEFAULT 1 COMMENT '1-首检 2-巡检 3-完工检',
    status          TINYINT DEFAULT 0 COMMENT '0-待检 1-已检 2-管理员已介入',
    result          TINYINT COMMENT '1-合格 2-不合格(返工) 3-让步接收 4-报废(admin_review)',
    inspector_id    BIGINT NOT NULL COMMENT '质检员ID',
    inspector_name  VARCHAR(100) COMMENT '质检员姓名(冗余)',
    remark          VARCHAR(500) COMMENT '质检备注',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    INDEX idx_order (tenant_id, work_order_id),
    INDEX idx_inspector (tenant_id, inspector_id)
) COMMENT '质检记录表';

-- 9. 工时流水表(只追加不更新)
CREATE TABLE IF NOT EXISTS hours_transaction (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    work_order_id   BIGINT NOT NULL,
    employee_id     BIGINT NOT NULL,
    employee_name   VARCHAR(100) COMMENT '员工姓名(冗余)',
    hours           DECIMAL(6,2) NOT NULL COMMENT '工时数',
    work_date       DATE NOT NULL COMMENT '工作日期',
    remark          VARCHAR(200),
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    INDEX idx_order (tenant_id, work_order_id),
    INDEX idx_employee (tenant_id, employee_id, work_date),
    INDEX idx_date (tenant_id, work_date)
) COMMENT '工时流水表(只追加不更新)';

-- 10. 库存流水表(只追加不更新)
CREATE TABLE IF NOT EXISTS inventory_transaction (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    work_order_id   BIGINT COMMENT '关联工单',
    material_id     BIGINT NOT NULL,
    warehouse_id    BIGINT COMMENT '仓库ID',
    batch_no        VARCHAR(64) COMMENT '批次号',
    quantity        DECIMAL(12,2) NOT NULL COMMENT '变动数量(正入负出)',
    transaction_type TINYINT NOT NULL COMMENT '1-入库 2-出库 3-盘点 4-报废',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_order (tenant_id, work_order_id),
    INDEX idx_material (tenant_id, material_id),
    INDEX idx_batch (tenant_id, batch_no, material_id)
) COMMENT '库存流水表(只追加不更新)';

-- 11. 物料表
CREATE TABLE IF NOT EXISTS material (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    material_code   VARCHAR(64) NOT NULL,
    material_name   VARCHAR(200) NOT NULL,
    category        VARCHAR(64) COMMENT '物料分类',
    unit            VARCHAR(10) COMMENT '单位',
    specification   VARCHAR(200) COMMENT '规格型号',
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_code (tenant_id, material_code, deleted_at)
) COMMENT '物料表';

-- 12. 技能表
CREATE TABLE IF NOT EXISTS skill (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    skill_code      VARCHAR(32) NOT NULL,
    skill_name      VARCHAR(100) NOT NULL,
    category        VARCHAR(64) COMMENT '技能分类',
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_skill (tenant_id, skill_code, deleted_at)
) COMMENT '技能表';

-- 13. 员工技能关联表
CREATE TABLE IF NOT EXISTS employee_skill (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    employee_id     BIGINT NOT NULL,
    skill_code      VARCHAR(32) NOT NULL,
    skill_level     VARCHAR(16) COMMENT '等级:初级/中级/高级',
    certified_at    DATE COMMENT '发证日期',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_emp_skill (tenant_id, employee_id, skill_code, deleted_at),
    INDEX idx_skill (tenant_id, skill_code)
) COMMENT '员工技能关联表';

-- 14. 消息通知模板表
CREATE TABLE IF NOT EXISTS notification_template (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    template_code   VARCHAR(64) NOT NULL,
    template_name   VARCHAR(200) NOT NULL,
    event_type      VARCHAR(32) NOT NULL COMMENT '事件类型(EVT-01~EVT-30)',
    title_tpl       VARCHAR(500) NOT NULL COMMENT '标题模板',
    content_tpl     TEXT NOT NULL COMMENT '内容模板',
    channels        JSON COMMENT '推送通道[wecom,dingtalk,feishu,internal]',
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_template (tenant_id, template_code, deleted_at),
    INDEX idx_event (tenant_id, event_type)
) COMMENT '消息通知模板表';

-- 15. 站内消息表
CREATE TABLE IF NOT EXISTS notification_message (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    user_id         BIGINT NOT NULL,
    title           VARCHAR(500) NOT NULL,
    content         TEXT,
    event_type      VARCHAR(32),
    is_read         TINYINT DEFAULT 0,
    read_at         DATETIME,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    INDEX idx_user (tenant_id, user_id, is_read, created_at DESC),
    INDEX idx_unread (tenant_id, user_id, is_read)
) COMMENT '站内消息表';

-- 16. 推送通道配置表
CREATE TABLE IF NOT EXISTS push_channel_config (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    channel_code    VARCHAR(32) NOT NULL COMMENT 'wecom/dingtalk/feishu',
    channel_name    VARCHAR(100) NOT NULL,
    config          JSON COMMENT '通道配置(webhook_url,secret等)',
    enabled         TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_channel (tenant_id, channel_code, deleted_at)
) COMMENT '推送通道配置表';

-- 17. 用户消息偏好表
CREATE TABLE IF NOT EXISTS user_notification_preference (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    user_id         BIGINT NOT NULL,
    event_type      VARCHAR(32) NOT NULL,
    channels        JSON COMMENT '该事件类型的推送通道',
    enabled         TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_pref (tenant_id, user_id, event_type, deleted_at)
) COMMENT '用户消息偏好表';

-- 18. 工单状态变更日志表(只追加不更新)
CREATE TABLE IF NOT EXISTS work_order_status_log (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    work_order_id   BIGINT NOT NULL,
    from_status     TINYINT COMMENT '变更前状态',
    to_status       TINYINT NOT NULL COMMENT '变更后状态',
    operator_id     BIGINT NOT NULL,
    operator_name   VARCHAR(100) COMMENT '操作人姓名(冗余)',
    source          VARCHAR(32) COMMENT '触发来源: manual/timer/system',
    remark          VARCHAR(500) COMMENT '变更原因',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_order (tenant_id, work_order_id, created_at DESC),
    INDEX idx_time (tenant_id, created_at)
) COMMENT '工单状态变更日志表(只追加不更新)';

-- 19. 事务发件箱:保证事件不丢失,由OutboxWorker扫描发送
CREATE TABLE IF NOT EXISTS message_outbox (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    aggregate_id    BIGINT NOT NULL COMMENT '聚合ID(工单ID)',
    aggregate_type  VARCHAR(64) NOT NULL DEFAULT 'work_order',
    event_type      VARCHAR(64) NOT NULL COMMENT '事件类型',
    stream_name     VARCHAR(64) NOT NULL COMMENT '目标队列',
    payload         JSON NOT NULL COMMENT '事件负载',
    status          TINYINT DEFAULT 0 COMMENT '0-pending 1-published 2-failed',
    retry_count     TINYINT DEFAULT 0,
    error_message   VARCHAR(1000),
    published_at    DATETIME,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    version         INT DEFAULT 0,
    deleted_at      DATETIME DEFAULT NULL,
    INDEX idx_pending (tenant_id, status, created_at),
    INDEX idx_aggregate (tenant_id, aggregate_id, aggregate_type)
) COMMENT '事务发件箱:保证事件不丢失,由OutboxWorker扫描发送';

-- 20. 审计日志表(只追加不更新)
CREATE TABLE IF NOT EXISTS audit_log (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    user_id         BIGINT,
    username        VARCHAR(64),
    action          VARCHAR(64) NOT NULL COMMENT '操作标识',
    resource_type   VARCHAR(64) COMMENT '资源类型',
    resource_id     VARCHAR(64) COMMENT '资源ID',
    detail          JSON COMMENT '操作详情',
    ip_address      VARCHAR(45),
    user_agent      VARCHAR(500),
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_tenant_time (tenant_id, created_at DESC),
    INDEX idx_user (tenant_id, user_id),
    INDEX idx_action (tenant_id, action)
) COMMENT '审计日志表(只追加不更新)';

-- 21. 撤销日志表(Seata AT模式)
CREATE TABLE IF NOT EXISTS undo_log (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    branch_id       BIGINT NOT NULL,
    xid             VARCHAR(128) NOT NULL,
    context         VARCHAR(128),
    rollback_info   LONGBLOB NOT NULL,
    status          TINYINT DEFAULT 0 COMMENT '0-待回滚 1-已回滚 2-已过期',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_union (xid, branch_id)
) COMMENT '撤销日志表(Seata AT模式)';

-- 22. 产品表
CREATE TABLE IF NOT EXISTS product (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    product_code    VARCHAR(64) NOT NULL,
    product_name    VARCHAR(200) NOT NULL,
    category        VARCHAR(64),
    specification   VARCHAR(200),
    unit            VARCHAR(10),
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_product (tenant_id, product_code, deleted_at)
) COMMENT '产品表';

-- 23. 客户表
CREATE TABLE IF NOT EXISTS customer (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL,
    customer_code   VARCHAR(64) NOT NULL,
    customer_name   VARCHAR(200) NOT NULL,
    contact         VARCHAR(50),
    phone           VARCHAR(20),
    address         VARCHAR(500),
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_customer (tenant_id, customer_code, deleted_at)
) COMMENT '客户表';
