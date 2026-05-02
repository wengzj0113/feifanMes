-- V1.5__extend_roles_and_dept_role.sql
-- Add domain-specific roles for lithium battery equipment manufacturing
-- Add department-role binding table

-- ==================== Additional Role Seeds ====================
-- Existing roles from V1.2: ROLE_ADMIN, ROLE_PLANNER, ROLE_WORKER,
--   ROLE_QC, ROLE_QC_SUPER, ROLE_MANAGER
-- Add 10 new roles for lithium battery formation & grading equipment manufacturing.

INSERT IGNORE INTO `role` (`tenant_id`, `role_code`, `role_name`, `description`, `permissions`, `status`) VALUES
(1, 'ROLE_FACTORY_MGR', '厂长', '工厂级管理权限，可查看所有报表', '["dashboard:view","report:view","report:export","order:view","order:approve","quality:view","quality:approve","hours:view","material:view","equipment:view","user:view","dept:view"]', 1),
(1, 'ROLE_WORKSHOP_SUPER', '车间主任', '车间级管理，工单调度与人员安排', '["dashboard:view","order:create","order:edit","order:approve","order:dispatch","quality:view","quality:audit","hours:view","hours:approve","equipment:view","user:view"]', 1),
(1, 'ROLE_EQUIP_ENG', '设备工程师', '设备维护、校准、故障处理', '["equipment:view","equipment:edit","equipment:maintain","equipment:calibrate","order:view","order:claim"]', 1),
(1, 'ROLE_PROCESS_ENG', '工艺工程师', '工艺参数设置、SOP编制、工艺优化', '["order:view","quality:view","quality:audit","material:view"]', 1),
(1, 'ROLE_MAINT_TECH', '维修技师', '设备维修、预防性保养', '["equipment:view","equipment:maintain","order:view","order:claim"]', 1),
(1, 'ROLE_WAREHOUSE', '仓管员', '物料出入库、盘点、库存管理', '["material:view","material:edit","inventory:inbound","inventory:outbound","inventory:count","inventory:scrap"]', 1),
(1, 'ROLE_SC_PLANNER', '供应链计划员', '采购计划、供应商管理', '["material:view","order:view","report:view"]', 1),
(1, 'ROLE_SALES_MGR', '销售经理', '客户订单、交付跟踪', '["order:view","order:create","report:view","report:export"]', 1),
(1, 'ROLE_AFTERSALES_ENG', '售后工程师', '现场服务、客户支持', '["order:view","order:claim","equipment:view"]', 1);

-- ==================== Department-Role Binding Table ====================

CREATE TABLE IF NOT EXISTS `dept_role` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `tenant_id` BIGINT NOT NULL COMMENT '租户ID',
    `dept_id` BIGINT NOT NULL COMMENT '部门ID',
    `role_code` VARCHAR(50) NOT NULL COMMENT '角色编码',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_dept_role` (`tenant_id`, `dept_id`, `role_code`),
    KEY `idx_dept_id` (`dept_id`),
    KEY `idx_role_code` (`role_code`),
    CONSTRAINT `fk_dept_role_dept` FOREIGN KEY (`dept_id`) REFERENCES `department` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_dept_role_role` FOREIGN KEY (`role_code`) REFERENCES `role` (`role_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='部门-角色关联表';
