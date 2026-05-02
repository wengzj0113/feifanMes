-- V1.9__align_work_order_fields.sql
-- Align work_order table DDL with the GORM model (workOrderModel).
-- Adds columns required by the biz layer that are missing from the initial schema.
-- Does NOT drop existing DDL-only columns — they remain as unused fields.

ALTER TABLE work_order
    -- Add GORM-model fields that are missing from the current DDL
    ADD COLUMN plan_qty           INT          DEFAULT 1 COMMENT '计划数量' AFTER plan_end,
    ADD COLUMN component_id       BIGINT       DEFAULT NULL COMMENT '关联部件' AFTER product_id,
    ADD COLUMN customer_id        BIGINT       DEFAULT NULL COMMENT '关联客户' AFTER component_id,
    ADD COLUMN require_inspection TINYINT(1)   DEFAULT 1 COMMENT '是否需要质检' AFTER customer_id,
    ADD COLUMN approved_hours     DECIMAL(6,1) DEFAULT NULL COMMENT '审批工时' AFTER priority,
    ADD COLUMN actual_hours       DECIMAL(6,1) DEFAULT 0 COMMENT '实际工时' AFTER approved_hours,
    ADD COLUMN credited_hours     DECIMAL(6,1) DEFAULT 0 COMMENT '折算工时' AFTER actual_hours,
    ADD COLUMN cycle_start        DATE         DEFAULT NULL COMMENT '计划开始日期' AFTER plan_end,
    ADD COLUMN cycle_end          DATE         DEFAULT NULL COMMENT '计划结束日期' AFTER cycle_start,
    ADD COLUMN completed_qty      INT          DEFAULT 0 COMMENT '完工数量' AFTER plan_qty,
    ADD COLUMN scrapped_qty       INT          DEFAULT 0 COMMENT '报废数量' AFTER completed_qty,
    ADD COLUMN grab_employee_id   BIGINT       DEFAULT NULL COMMENT '抢单员工' AFTER assignee_id,
    ADD COLUMN grab_deadline      DATETIME     DEFAULT NULL COMMENT '抢单开工截止时间' AFTER grab_employee_id,
    ADD COLUMN grab_count         TINYINT      DEFAULT 0 COMMENT '抢单次数' AFTER grab_deadline,
    ADD COLUMN force_recycle_at   DATETIME     DEFAULT NULL COMMENT '强制回收时间' AFTER grab_count,
    ADD COLUMN created_by         BIGINT       DEFAULT NULL COMMENT '创建人' AFTER force_recycle_at;

-- Add indexes for the new columns
ALTER TABLE work_order
    ADD INDEX idx_grab_employee (tenant_id, grab_employee_id),
    ADD INDEX idx_grab_deadline (tenant_id, grab_deadline),
    ADD INDEX idx_force_recycle (tenant_id, force_recycle_at),
    ADD INDEX idx_cycle (tenant_id, cycle_start, cycle_end),
    ADD INDEX idx_created_by (tenant_id, created_by);
