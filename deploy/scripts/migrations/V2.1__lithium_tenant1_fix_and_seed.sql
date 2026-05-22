-- V2.1__lithium_tenant1_fix_and_seed.sql
-- Lithium formation & grading equipment OEM demo data for tenant_id = 1.
-- Idempotent: safe to re-run (UPDATE by dept_code; INSERT IGNORE materials / dept_role).
--
-- Fixes V1.6 seed: team rows used parent_id 15/16/17 assuming wrong auto-increment offsets.
-- Re-parents teams to workshops WS_FORMATION / WS_GRADING / WS_ASSEMBLY by dept_code.

-- ==================== Tenant display name (keep tenant_code = default) ====================

UPDATE `tenant`
SET `tenant_name` = '锂电化成分容设备有限公司'
WHERE `id` = 1 AND `tenant_code` = 'default';

-- ==================== Correct department parent_id for L4 teams ====================

UPDATE `department` AS child
INNER JOIN `department` AS p
    ON p.`tenant_id` = 1
    AND p.`deleted_at` IS NULL
    AND (
        (child.`dept_code` IN ('TEAM_LOADING', 'TEAM_FORMATION', 'TEAM_UNLOADING') AND p.`dept_code` = 'WS_FORMATION')
        OR (child.`dept_code` = 'TEAM_GRADING' AND p.`dept_code` = 'WS_GRADING')
        OR (child.`dept_code` IN ('TEAM_ASSY1', 'TEAM_ASSY2') AND p.`dept_code` = 'WS_ASSEMBLY')
    )
SET child.`parent_id` = p.`id`,
    child.`dept_level` = 4
WHERE child.`tenant_id` = 1
  AND child.`dept_code` IN (
      'TEAM_LOADING', 'TEAM_FORMATION', 'TEAM_UNLOADING',
      'TEAM_GRADING', 'TEAM_ASSY1', 'TEAM_ASSY2'
  )
  AND child.`deleted_at` IS NULL;

-- ==================== dept_role: default bindings (ignore duplicates / FK-safe per tenant 1) ====================

INSERT IGNORE INTO `dept_role` (`tenant_id`, `dept_id`, `role_code`)
SELECT 1, d.`id`, 'ROLE_WORKSHOP_SUPER'
FROM `department` d
WHERE d.`tenant_id` = 1 AND d.`dept_code` IN ('WS_FORMATION', 'WS_GRADING', 'WS_ASSEMBLY')
  AND d.`deleted_at` IS NULL;

INSERT IGNORE INTO `dept_role` (`tenant_id`, `dept_id`, `role_code`)
SELECT 1, d.`id`, 'ROLE_EQUIP_ENG'
FROM `department` d
WHERE d.`tenant_id` = 1 AND d.`dept_code` = 'MAINT'
  AND d.`deleted_at` IS NULL;

INSERT IGNORE INTO `dept_role` (`tenant_id`, `dept_id`, `role_code`)
SELECT 1, d.`id`, 'ROLE_FACTORY_MGR'
FROM `department` d
WHERE d.`tenant_id` = 1 AND d.`dept_code` = 'FEIFAN'
  AND d.`deleted_at` IS NULL;

-- ==================== Material master (category codes align with MATERIAL_CATEGORY dict) ====================

INSERT IGNORE INTO `material` (
    `tenant_id`, `material_code`, `material_name`, `category`, `material_type`, `category_path`,
    `unit`, `specification`, `status`
) VALUES
-- 成品 (3)
(1, 'MAT-FG-FCAB-001', '化成电源柜模组', 'ELEC_POWER', 3, '成品/化成电源', '套', '512ch 5V12A 负压针床', 1),
(1, 'MAT-FG-GCAB-001', '分容检测柜模组', 'TEST_ELECTRICAL', 3, '成品/分容检测', '套', '256ch 高精度电压采样', 1),
(1, 'MAT-FG-NDL-001', '负压化成针床单元', 'MECH_FRAME', 3, '成品/针床', '单元', '负压-85kPa 密封组件', 1),
(1, 'MAT-FG-JIG-001', '温控夹具套件', 'MECH_COOLING', 3, '成品/温控', '套', '-40~85℃ 闭环', 1),
-- 半成品 / 关键部件 (2)
(1, 'MAT-SM-PWR-001', 'IGBT/SiC 功率模组', 'ELEC_POWER', 2, '电子元器件/功率器件', '件', '1200V 600A 模块', 1),
(1, 'MAT-SM-BUSBAR-001', 'DC 铜排母线组件', 'ELEC_CONNECTOR', 2, '电子元器件/母排', '套', '镀镍 低感设计', 1),
(1, 'MAT-SM-SNS-001', '高精度电流电压传感器', 'ELEC_SENSOR', 2, '电子元器件/传感器', '件', '0.05% FS', 1),
(1, 'MAT-SM-PLC-001', 'PLC/运动控制套件', 'ELEC_PLC', 2, '电子元器件/控制', '套', 'EtherCAT 主站', 1),
(1, 'MAT-SM-FRM-001', '化成柜钣金框架', 'MECH_FRAME', 2, '机械部件/机架', '套', '标准 42U 型材', 1),
(1, 'MAT-SM-COOL-001', '冷水机换热单元', 'MECH_COOLING', 2, '机械部件/冷却', '套', '30kW 板式换热器', 1),
(1, 'MAT-SM-PNEU-001', '气缸与真空回路套件', 'MECH_PNEUMATIC', 2, '机械部件/气动', '套', '负压/定位联动', 1),
-- 原材料 (1)
(1, 'MAT-RM-CABL-001', '耐高温硅胶线缆', 'ELEC_CONNECTOR', 1, '原材料/线缆', '米', 'AWG10 105℃', 1),
(1, 'MAT-RM-SCR-001', '不锈钢紧固件包', 'MECH_FRAME', 1, '原材料/标准件', '包', 'M6/M8 组合', 1),
-- 辅料 / 耗材 (4)
(1, 'MAT-CO-PRB-001', '化成探针耗材', 'CONS_FILTER', 4, '耗材/探针', '盒', '弹簧探针 φ2.0', 1),
(1, 'MAT-CO-LUB-001', '导轨润滑脂', 'CONS_LUBRICANT', 4, '耗材/润滑', '支', '低温锂基脂', 1),
(1, 'MAT-CO-PKG-001', '设备出口包装套件', 'CONS_PACKAGING', 4, '耗材/包装', '套', '熏蒸木箱+防潮', 1),
-- 备品备件 (5)
(1, 'MAT-SP-FAN-001', '散热风扇模组', 'MECH_COOLING', 5, '备件/风机', '件', '220V 8038', 1),
(1, 'MAT-SP-FUSE-001', '直流快熔套件', 'ELEC_POWER', 5, '备件/保护', '套', '700A gR', 1);
