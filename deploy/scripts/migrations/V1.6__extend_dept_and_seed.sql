-- V1.6__extend_dept_and_seed.sql
-- Extend department table with metadata fields and seed factory org structure.

-- ==================== Add Department Metadata Columns ====================

ALTER TABLE `department`
    ADD COLUMN `dept_code` VARCHAR(32) DEFAULT NULL COMMENT '部门编码（如 RD, PROD, QC）' AFTER `dept_name`,
    ADD COLUMN `dept_type` TINYINT DEFAULT NULL COMMENT '部门类型：1-职能部门 2-生产部门 3-技术部门 4-业务部门' AFTER `dept_level`,
    ADD COLUMN `head_user_id` BIGINT DEFAULT NULL COMMENT '部门负责人ID' AFTER `status`,
    ADD COLUMN `contact_phone` VARCHAR(20) DEFAULT NULL COMMENT '联系电话' AFTER `head_user_id`,
    ADD COLUMN `location` VARCHAR(200) DEFAULT NULL COMMENT '位置（楼栋/楼层）' AFTER `contact_phone`,
    ADD INDEX `idx_dept_code` (`dept_code`),
    ADD INDEX `idx_head_user` (`head_user_id`),
    ADD INDEX `idx_dept_type` (`dept_type`);

-- ==================== Seed Factory Organization Structure ====================
-- Root company node
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '非凡科技', 'FEIFAN', 0, 1, NULL, 1, 1);

-- Level 2: Divisions
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '研发中心', 'RD', 1, 2, 3, 1, 1),
(1, '工艺工程部', 'PE', 1, 2, 3, 2, 1),
(1, '生产部', 'PROD', 1, 2, 2, 3, 1),
(1, '品质部', 'QC', 1, 2, 1, 4, 1),
(1, '销售中心', 'SALES', 1, 2, 4, 5, 1),
(1, '售后服务部', 'AFTERSALES', 1, 2, 4, 6, 1),
(1, '供应链管理部', 'SCM', 1, 2, 1, 7, 1),
(1, '仓储物流部', 'LOGISTICS', 1, 2, 1, 8, 1),
(1, '设备维护部', 'MAINT', 1, 2, 3, 9, 1),
(1, '人力资源部', 'HR', 1, 2, 1, 10, 1),
(1, 'IT信息部', 'IT', 1, 2, 1, 11, 1);

-- Level 3: Departments and Sections
-- R&D Center
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '电气研发部', 'RD_ELEC', 2, 3, 3, 1, 1),
(1, '机械研发部', 'RD_MECH', 2, 3, 3, 2, 1),
(1, '软件研发部', 'RD_SW', 2, 3, 3, 3, 1);

-- Process Engineering
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '化成工艺科', 'PE_FORMATION', 3, 3, 3, 1, 1),
(1, '分容工艺科', 'PE_GRADING', 3, 3, 3, 2, 1),
(1, '装配工艺科', 'PE_ASSEMBLY', 3, 3, 3, 3, 1);

-- Production Department
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '化成车间', 'WS_FORMATION', 4, 3, 2, 1, 1),
(1, '分容车间', 'WS_GRADING', 4, 3, 2, 2, 1),
(1, '组装车间', 'WS_ASSEMBLY', 4, 3, 2, 3, 1);

-- Quality Department
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '来料检验科', 'QC_IQC', 5, 3, 1, 1, 1),
(1, '过程检验科', 'QC_IPQC', 5, 3, 1, 2, 1),
(1, '出厂检验科', 'QC_OQC', 5, 3, 1, 3, 1);

-- Sales Center
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '国内销售部', 'SALES_DOMESTIC', 6, 3, 4, 1, 1),
(1, '海外销售部', 'SALES_OVERSEAS', 6, 3, 4, 2, 1);

-- Level 4: Teams under Workshops
INSERT IGNORE INTO `department` (`tenant_id`, `dept_name`, `dept_code`, `parent_id`, `dept_level`, `dept_type`, `sort_order`, `status`) VALUES
(1, '上料班组', 'TEAM_LOADING', 15, 4, 2, 1, 1),
(1, '化成班组', 'TEAM_FORMATION', 15, 4, 2, 2, 1),
(1, '下料班组', 'TEAM_UNLOADING', 15, 4, 2, 3, 1),
(1, '分容班组', 'TEAM_GRADING', 16, 4, 2, 1, 1),
(1, '组装一班', 'TEAM_ASSY1', 17, 4, 2, 1, 1),
(1, '组装二班', 'TEAM_ASSY2', 17, 4, 2, 2, 1);
