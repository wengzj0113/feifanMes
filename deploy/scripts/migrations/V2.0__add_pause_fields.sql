-- V2.0__add_pause_fields.sql
-- Aligns work_order table with the GORM model's pause fields used by the FSM
-- (StatusPaused / onPause / onResume in services/order-center/internal/biz/state_machine.go).
-- Without these columns, UpdateOrderFields(... paused=true ...) fails with
-- "Unknown column 'paused'" in production MySQL.

ALTER TABLE work_order
    ADD COLUMN paused              TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否暂停' AFTER force_recycle_at,
    ADD COLUMN pause_reason        VARCHAR(200) DEFAULT NULL COMMENT '暂停原因' AFTER paused,
    ADD COLUMN paused_at           DATETIME     DEFAULT NULL COMMENT '本次暂停起始时间' AFTER pause_reason,
    ADD COLUMN total_pause_seconds INT          NOT NULL DEFAULT 0 COMMENT '累计暂停秒数' AFTER paused_at;

-- Index to support "find paused orders" queries from the pool / dashboard.
ALTER TABLE work_order
    ADD INDEX idx_paused (tenant_id, paused);
