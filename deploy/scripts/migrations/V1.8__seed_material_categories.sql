-- V1.8__seed_material_categories.sql
-- Seed material categories specific to lithium battery formation & grading equipment manufacturing.
-- Tenant ID is 1 (默认租户).

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
-- 电子元器件
(1, 'MATERIAL_CATEGORY', 'ELEC_PCBA', 'PCBA板', 1, 1),
(1, 'MATERIAL_CATEGORY', 'ELEC_POWER', '功率器件', 2, 1),
(1, 'MATERIAL_CATEGORY', 'ELEC_SENSOR', '传感器', 3, 1),
(1, 'MATERIAL_CATEGORY', 'ELEC_CONNECTOR', '连接器', 4, 1),
(1, 'MATERIAL_CATEGORY', 'ELEC_PLC', 'PLC/控制器', 5, 1),
-- 机械部件
(1, 'MATERIAL_CATEGORY', 'MECH_FRAME', '机架钣金', 6, 1),
(1, 'MATERIAL_CATEGORY', 'MECH_TRANSMISSION', '传动部件', 7, 1),
(1, 'MATERIAL_CATEGORY', 'MECH_PNEUMATIC', '气动元件', 8, 1),
(1, 'MATERIAL_CATEGORY', 'MECH_COOLING', '冷却系统', 9, 1),
-- 电池部件
(1, 'MATERIAL_CATEGORY', 'BATT_ELECTRODE', '电极组件', 10, 1),
(1, 'MATERIAL_CATEGORY', 'BATT_ELECTROLYTE', '电解液', 11, 1),
(1, 'MATERIAL_CATEGORY', 'BATT_SEPARATOR', '隔膜', 12, 1),
(1, 'MATERIAL_CATEGORY', 'BATT_CASING', '外壳', 13, 1),
-- 耗材
(1, 'MATERIAL_CATEGORY', 'CONS_FILTER', '过滤耗材', 14, 1),
(1, 'MATERIAL_CATEGORY', 'CONS_LUBRICANT', '润滑油脂', 15, 1),
(1, 'MATERIAL_CATEGORY', 'CONS_PACKAGING', '包装材料', 16, 1),
-- 测试仪器
(1, 'MATERIAL_CATEGORY', 'TEST_ELECTRICAL', '电测仪器', 17, 1),
(1, 'MATERIAL_CATEGORY', 'TEST_GAUGE', '量具', 18, 1);
