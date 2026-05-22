-- V2.10__align_work_order_grab_columns.sql
-- Align work_order_grab column names with services/order-center/internal/data/state_machine_repo.go (grabRecordModel).
-- Upgrades V1.0 names (user_id / grabbed_at / deadline_at).
-- If columns are already employee_id / grab_time / grab_deadline, skip this file or adjust manually.

UPDATE work_order_grab SET deadline_at = COALESCE(deadline_at, DATE_ADD(grabbed_at, INTERVAL 60 MINUTE))
WHERE deadline_at IS NULL AND grabbed_at IS NOT NULL;

UPDATE work_order_grab SET deadline_at = NOW() WHERE deadline_at IS NULL;

ALTER TABLE work_order_grab
    CHANGE COLUMN user_id employee_id BIGINT NOT NULL COMMENT '抢单人',
    CHANGE COLUMN grabbed_at grab_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '抢单时间',
    CHANGE COLUMN deadline_at grab_deadline DATETIME NOT NULL COMMENT '开工截止时间';

ALTER TABLE work_order_grab
    MODIFY COLUMN status TINYINT DEFAULT 1 COMMENT '1-正常 2-超时回收 3-强制回收 4-员工放弃';
