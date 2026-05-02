with open(r'D:\claudecode\feifanMES\doc\design\技术方案设计-V1.0.md', 'r', encoding='utf-8') as f:
    content = f.read()

# ===== B1: Fix 5 tables missing deleted_at column (referenced in UNIQUE KEY) =====
# Also add version column to tables missing it (C3)

# 1. tenant - add version, deleted_at
old_tenant = """    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_code (tenant_code, deleted_at)
);"""

new_tenant = """    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_code (tenant_code, deleted_at),
    UNIQUE KEY uk_tenant_code (tenant_code)
);"""
content = content.replace(old_tenant, new_tenant, 1)

# 2. user_role - add version, deleted_at
old_user_role = """    role_code       VARCHAR(32) NOT NULL COMMENT 'ROLE_ADMIN/PLANNER/WORKER/QC/QC_SUPER/MANAGER',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_user_role (tenant_id, user_id, role_code, deleted_at),
    INDEX idx_role (tenant_id, role_code)
);"""

new_user_role = """    role_code       VARCHAR(32) NOT NULL COMMENT 'ROLE_ADMIN/PLANNER/WORKER/QC/QC_SUPER/MANAGER',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_user_role (tenant_id, user_id, role_code, deleted_at),
    INDEX idx_role (tenant_id, role_code)
);"""
content = content.replace(old_user_role, new_user_role, 1)

# 3. dept - add version, deleted_at, dept_name unique constraint
old_dept = """    sort_order      INT DEFAULT 0,
    status          TINYINT DEFAULT 1,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_parent (tenant_id, parent_id),
    INDEX idx_level (tenant_id, dept_level)
);"""

new_dept = """    sort_order      INT DEFAULT 0,
    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_dept_name (tenant_id, dept_name, deleted_at),
    INDEX idx_parent (tenant_id, parent_id),
    INDEX idx_level (tenant_id, dept_level)
);"""
content = content.replace(old_dept, new_dept, 1)

# 4. material - add version, deleted_at
old_material = """    status          TINYINT DEFAULT 1,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_code (tenant_id, material_code, deleted_at)
);"""

new_material = """    status          TINYINT DEFAULT 1,
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_code (tenant_id, material_code, deleted_at)
);"""
content = content.replace(old_material, new_material, 1)

# 5. inventory - add version, deleted_at
old_inventory = """    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_batch (tenant_id, material_id, warehouse_id, batch_no, deleted_at),
    INDEX idx_expire (tenant_id, expire_date)
);"""

new_inventory = """    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_batch (tenant_id, material_id, warehouse_id, batch_no, deleted_at),
    INDEX idx_expire (tenant_id, expire_date)
);"""
content = content.replace(old_inventory, new_inventory, 1)

# 6. employee_skill - add version, deleted_at
old_emp_skill = """    certified_at    DATE COMMENT '发证日期',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_emp_skill (tenant_id, employee_id, skill_code, deleted_at),
    INDEX idx_skill (tenant_id, skill_code)
);"""

new_emp_skill = """    certified_at    DATE COMMENT '发证日期',
    version         INT DEFAULT 0,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at      DATETIME DEFAULT NULL,
    UNIQUE KEY uk_emp_skill (tenant_id, employee_id, skill_code, deleted_at),
    INDEX idx_skill (tenant_id, skill_code)
);"""
content = content.replace(old_emp_skill, new_emp_skill, 1)

print("B1 + C3: 6 tables fixed (tenant, user_role, dept, material, inventory, employee_skill)")

# ===== C4: quality_inspection add status field =====
old_qc = """    inspection_type     TINYINT DEFAULT 1 COMMENT '1-首检 2-巡检 3-完工检',
    result              TINYINT COMMENT '1-合格 2-不合格(返工) 3-让步接收 4-报废(admin_review)',"""
new_qc = """    inspection_type     TINYINT DEFAULT 1 COMMENT '1-首检 2-巡检 3-完工检',
    status              TINYINT DEFAULT 0 COMMENT '0-待检 1-已检 2-管理员已介入',
    result              TINYINT COMMENT '1-合格 2-不合格(返工) 3-让步接收 4-报废(admin_review)',"""
content = content.replace(old_qc, new_qc, 1)
print("C4: quality_inspection status field added")

# ===== inventory_transaction - add batch_no index =====
old_inv_idx = """    INDEX idx_order (tenant_id, work_order_id),
    INDEX idx_material (tenant_id, material_id)"""
new_inv_idx = """    INDEX idx_order (tenant_id, work_order_id),
    INDEX idx_material (tenant_id, material_id),
    INDEX idx_batch (tenant_id, batch_no, material_id)"""
content = content.replace(old_inv_idx, new_inv_idx, 1)
print("inventory_transaction: idx_batch added")

# ===== B2: Add message_outbox DDL =====
msg_outbox_ddl = """

#### 事务发件箱表 (message_outbox) — P0-07

```sql
CREATE TABLE message_outbox (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL COMMENT '租户ID',
    aggregate_id    BIGINT NOT NULL COMMENT '聚合ID(工单ID)',
    aggregate_type  VARCHAR(64) NOT NULL DEFAULT 'work_order' COMMENT '聚合类型',
    event_type      VARCHAR(64) NOT NULL COMMENT '事件类型(EVT-01~EVT-30)',
    stream_name     VARCHAR(64) NOT NULL COMMENT '目标队列',
    payload         JSON NOT NULL COMMENT '事件负载',
    status          TINYINT DEFAULT 0 COMMENT '0-pending 1-published 2-failed',
    retry_count     TINYINT DEFAULT 0,
    error_message   VARCHAR(1000) COMMENT '最后一次失败原因',
    published_at    DATETIME COMMENT '发送时间',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    version         INT DEFAULT 0,
    deleted_at      DATETIME DEFAULT NULL,
    INDEX idx_pending (tenant_id, status, created_at) COMMENT 'OutboxWorker扫描用',
    INDEX idx_aggregate (tenant_id, aggregate_id, aggregate_type) COMMENT '按聚合查询'
) COMMENT '事务发件箱:保证事件不丢失,由OutboxWorker扫描发送';
```"""

# Insert after message_record closing
old_mr_end = ");\n```\n\n\n| 表名"
new_mr_end = ");\n```" + msg_outbox_ddl + "\n\n| 表名"
content = content.replace(old_mr_end, new_mr_end, 1)
print("B2: message_outbox DDL added")

# ===== B2: Add work_order_status_log DDL =====
status_log_ddl = """
#### 工单状态变更日志表 (work_order_status_log)

```sql
CREATE TABLE work_order_status_log (
    id              BIGINT PRIMARY KEY AUTO_INCREMENT,
    tenant_id       BIGINT NOT NULL COMMENT '租户ID',
    work_order_id   BIGINT NOT NULL COMMENT '工单ID',
    from_status     TINYINT COMMENT '变更前状态',
    to_status       TINYINT NOT NULL COMMENT '变更后状态',
    operator_id     BIGINT NOT NULL COMMENT '操作人ID',
    operator_name   VARCHAR(100) COMMENT '操作人姓名(冗余,便于追溯)',
    source          VARCHAR(32) COMMENT '触发来源: manual/timer/system/undo',
    remark          VARCHAR(500) COMMENT '变更原因',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_order (tenant_id, work_order_id, created_at DESC) COMMENT '工单时间线',
    INDEX idx_time (tenant_id, created_at) COMMENT '全局时间线查询'
) COMMENT '工单状态变更日志:每次状态转换记录一条';
```"""

old_undo_end = ");\n```\n\n#### 审计日志表 (audit_log)"
new_undo_end = ");\n```" + status_log_ddl + "\n#### 审计日志表 (audit_log)"
content = content.replace(old_undo_end, new_undo_end, 1)
print("B2: work_order_status_log DDL added")

# Update universal fields note to exclude the tables we already fixed
old_note = """> **全表通用字段**：以下所有表（含PRD已定义的表）统一追加两个字段：
> - `version INT DEFAULT 0` — 乐观锁，每次UPDATE SET version=version+1 WHERE version=old_version（对应FIX-20）
> - `deleted_at DATETIME DEFAULT NULL` — 软删除标记，查询默认追加WHERE deleted_at IS NULL（对应FIX-17）
>
> **例外(P0-05)**: 以下追加写表不适用version+deleted_at，使用自身状态管理:
> - `inventory_transaction` — 库存流水,只追加不更新
> - `audit_log` — 审计日志,只追加不删除
> - `undo_log` — 撤销日志,使用status=2标记已过期
>
> 迁移脚本中统一通过 `V1.1__add_universal_fields.sql` 追加(以上三表显式排除)。"""

new_note = """> **全表通用字段**：以下所有表（含PRD已定义的表）统一追加两个字段：
> - `version INT DEFAULT 0` — 乐观锁，每次UPDATE SET version=version+1 WHERE version=old_version（对应FIX-20）
> - `deleted_at DATETIME DEFAULT NULL` — 软删除标记，查询默认追加WHERE deleted_at IS NULL（对应FIX-17）
>
> **已直接包含的表**: work_order/grab/quality_inspection/hours_transaction/skill/product/message_record/message_outbox/undo_log + tenant/user_role/dept/material/inventory/employee_skill
>
> **例外(P0-05)**: 以下追加写表不适用version+deleted_at，使用自身状态管理:
> - `inventory_transaction` — 库存流水,只追加不更新
> - `audit_log` — 审计日志,只追加不删除
> - `work_order_status_log` — 状态变更日志,只追加不更新
> - `undo_log` — 撤销日志,使用status=2标记已过期
>
> 迁移脚本中统一通过 `V1.1__add_universal_fields.sql` 追加未直接包含的表。"""

content = content.replace(old_note, new_note, 1)
print("Universal fields note updated")

with open(r'D:\claudecode\feifanMES\doc\design\技术方案设计-V1.0.md', 'w', encoding='utf-8') as f:
    f.write(content)

print(f"\nAll DDL fixes applied. File size: {len(content)} chars")
