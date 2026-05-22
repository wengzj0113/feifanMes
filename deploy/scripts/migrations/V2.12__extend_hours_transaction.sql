-- V2.12: Extend hours_transaction to match GORM model and PRD v5.0 requirements
-- PRD §10: txn_type, penalty_hours, year_month, credited_hours etc.

ALTER TABLE hours_transaction
    ADD COLUMN order_no VARCHAR(64) DEFAULT NULL COMMENT '工单编号' AFTER work_order_id,
    ADD COLUMN year_month VARCHAR(7) NOT NULL DEFAULT '2026-01' COMMENT '归属月份 YYYY-MM' AFTER work_date,
    ADD COLUMN trans_type TINYINT NOT NULL DEFAULT 1 COMMENT '1-质检计入 2-超时扣减 3-未开工扣减 4-强制回收' AFTER year_month,
    ADD COLUMN approved_hours DECIMAL(6,1) DEFAULT NULL COMMENT '核定工时' AFTER hours,
    ADD COLUMN actual_hours DECIMAL(6,1) DEFAULT NULL COMMENT '实际工时' AFTER approved_hours,
    ADD COLUMN credited_hours DECIMAL(6,1) DEFAULT NULL COMMENT '计入工时' AFTER actual_hours,
    ADD COLUMN penalty_hours DECIMAL(6,1) NOT NULL DEFAULT 0 COMMENT '处罚工时' AFTER credited_hours,
    ADD COLUMN source VARCHAR(32) NOT NULL DEFAULT 'report' COMMENT '来源: report/qc_pass/grab_timeout/force_recycle' AFTER penalty_hours;

-- Index for monthly employee queries (PRD: idx_employee)
CREATE INDEX idx_ht_employee_month ON hours_transaction(tenant_id, employee_id, year_month);
-- Index for order lookups
CREATE INDEX idx_ht_order ON hours_transaction(tenant_id, work_order_id);

-- Backfill year_month from work_date for existing rows
UPDATE hours_transaction SET year_month = DATE_FORMAT(work_date, '%Y-%m') WHERE year_month = '2026-01';
