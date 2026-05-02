-- V1.4__seed_dict_data.sql
-- Seed dictionary definitions and items for lithium battery formation & grading equipment manufacturing.
-- Tenant ID is 1 (默认租户 from V1.2__seed_data.sql).
-- This script is idempotent: uses INSERT IGNORE.

-- ==================== Dictionary Definitions ====================

INSERT IGNORE INTO `dictionary` (`tenant_id`, `dict_code`, `dict_name`, `description`, `status`) VALUES
(1, 'ORDER_TYPE', '工单类型', '生产工单的分类', 1),
(1, 'ORDER_STATUS', '工单状态', '生产工单的生命周期状态', 1),
(1, 'DEFECT_CATEGORY', '缺陷分类(4M1E)', '基于4M1E的缺陷分类体系', 1),
(1, 'INSPECTION_TYPE', '质检类型', '质量检验的类型', 1),
(1, 'INSPECTION_RESULT', '质检结果', '质量检验的结论', 1),
(1, 'SKILL_CATEGORY', '技能分类', '员工技能的分类', 1),
(1, 'EQUIPMENT_TYPE', '设备类型', '锂电池化成分容设备类型', 1),
(1, 'EQUIPMENT_STATUS', '设备状态', '设备运行状态', 1),
(1, 'MATERIAL_CATEGORY', '物料大类', '物料分类体系（一级）', 1),
(1, 'MATERIAL_UNIT', '计量单位', '物料的计量单位', 1),
(1, 'PRIORITY_LEVEL', '优先级', '工单/任务的优先级', 1),
(1, 'TRANS_TYPE', '工时类型', '工时记录的类型', 1),
(1, 'INVENTORY_TRANS_TYPE', '库存变动类型', '库存变动的业务类型', 1);

-- ==================== ORDER_TYPE ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `item_value`, `sort_order`, `status`) VALUES
(1, 'ORDER_TYPE', 'PROCESS', '工序工单', 'PS', 1, 1),
(1, 'ORDER_TYPE', 'PART', '部件加工', 'BJ', 2, 1),
(1, 'ORDER_TYPE', 'RND', '技术开发', 'JS', 3, 1),
(1, 'ORDER_TYPE', 'AFTERSALE', '售后工单', 'SH', 4, 1),
(1, 'ORDER_TYPE', 'DEPT', '部门岗位', 'BM', 5, 1);

-- ==================== ORDER_STATUS ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'ORDER_STATUS', 'DRAFT', '草稿', 1, 1),
(1, 'ORDER_STATUS', 'PUBLISHED', '已发布', 2, 1),
(1, 'ORDER_STATUS', 'CLAIMED', '已接单', 3, 1),
(1, 'ORDER_STATUS', 'IN_PROGRESS', '进行中', 4, 1),
(1, 'ORDER_STATUS', 'COMPLETED', '已完成', 5, 1),
(1, 'ORDER_STATUS', 'REWORK', '返工', 6, 1),
(1, 'ORDER_STATUS', 'CLOSED', '已关闭', 7, 1),
(1, 'ORDER_STATUS', 'CANCELLED', '已取消', 8, 1),
(1, 'ORDER_STATUS', 'ADMIN_REVIEW', '管理员审核', 9, 1);

-- ==================== DEFECT_CATEGORY (4M1E) ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'DEFECT_CATEGORY', 'M1', '人（Man）', 1, 1),
(1, 'DEFECT_CATEGORY', 'M2', '机（Machine）', 2, 1),
(1, 'DEFECT_CATEGORY', 'M3', '料（Material）', 3, 1),
(1, 'DEFECT_CATEGORY', 'M4', '法（Method）', 4, 1),
(1, 'DEFECT_CATEGORY', 'M5', '环（Environment）', 5, 1);

-- ==================== INSPECTION_TYPE ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'INSPECTION_TYPE', 'FIRST', '首检', 1, 1),
(1, 'INSPECTION_TYPE', 'PATROL', '巡检', 2, 1),
(1, 'INSPECTION_TYPE', 'FINAL', '完工检', 3, 1);

-- ==================== INSPECTION_RESULT ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'INSPECTION_RESULT', 'PASS', '合格', 1, 1),
(1, 'INSPECTION_RESULT', 'FAIL_REWORK', '不合格（返工）', 2, 1),
(1, 'INSPECTION_RESULT', 'CONCESSION', '让步接收', 3, 1),
(1, 'INSPECTION_RESULT', 'SCRAP', '报废', 4, 1);

-- ==================== SKILL_CATEGORY ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'SKILL_CATEGORY', 'MACHINING', '机加工', 1, 1),
(1, 'SKILL_CATEGORY', 'WELDING', '焊接', 2, 1),
(1, 'SKILL_CATEGORY', 'ASSEMBLY', '装配', 3, 1),
(1, 'SKILL_CATEGORY', 'TESTING', '测试', 4, 1),
(1, 'SKILL_CATEGORY', 'ELECTRICAL', '电气', 5, 1);

-- ==================== EQUIPMENT_TYPE ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'EQUIPMENT_TYPE', 'FORMATION', '化成分容柜', 1, 1),
(1, 'EQUIPMENT_TYPE', 'INJECTOR', '注液机', 2, 1),
(1, 'EQUIPMENT_TYPE', 'SEALER', '封口机', 3, 1),
(1, 'EQUIPMENT_TYPE', 'AGING', '老化柜', 4, 1),
(1, 'EQUIPMENT_TYPE', 'TESTER', '测试仪', 5, 1),
(1, 'EQUIPMENT_TYPE', 'AUTO_LINE', '自动化产线', 6, 1);

-- ==================== EQUIPMENT_STATUS ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'EQUIPMENT_STATUS', 'RUNNING', '运行中', 1, 1),
(1, 'EQUIPMENT_STATUS', 'STOPPED', '停机', 2, 1),
(1, 'EQUIPMENT_STATUS', 'MAINTENANCE', '维修', 3, 1),
(1, 'EQUIPMENT_STATUS', 'SERVICING', '保养', 4, 1),
(1, 'EQUIPMENT_STATUS', 'IDLE', '闲置', 5, 1),
(1, 'EQUIPMENT_STATUS', 'SCRAPPED', '报废', 6, 1);

-- ==================== MATERIAL_CATEGORY ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'MATERIAL_CATEGORY', 'ELECTRONIC', '电子元器件', 1, 1),
(1, 'MATERIAL_CATEGORY', 'MECHANICAL', '机械部件', 2, 1),
(1, 'MATERIAL_CATEGORY', 'BATTERY', '电池部件', 3, 1),
(1, 'MATERIAL_CATEGORY', 'CONSUMABLE', '耗材', 4, 1),
(1, 'MATERIAL_CATEGORY', 'TEST_INSTRUMENT', '测试仪器', 5, 1);

-- ==================== MATERIAL_UNIT ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'MATERIAL_UNIT', 'PCS', '个/只', 1, 1),
(1, 'MATERIAL_UNIT', 'M', '米', 2, 1),
(1, 'MATERIAL_UNIT', 'KG', '千克', 3, 1),
(1, 'MATERIAL_UNIT', 'L', '升', 4, 1),
(1, 'MATERIAL_UNIT', 'SET', '套', 5, 1),
(1, 'MATERIAL_UNIT', 'ROLL', '卷', 6, 1),
(1, 'MATERIAL_UNIT', 'PAIR', '对', 7, 1),
(1, 'MATERIAL_UNIT', 'BOX', '箱', 8, 1);

-- ==================== PRIORITY_LEVEL ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `item_value`, `sort_order`, `status`) VALUES
(1, 'PRIORITY_LEVEL', 'LOW', '低', '1', 1, 1),
(1, 'PRIORITY_LEVEL', 'MEDIUM', '中', '2', 2, 1),
(1, 'PRIORITY_LEVEL', 'HIGH', '高', '3', 3, 1),
(1, 'PRIORITY_LEVEL', 'URGENT', '紧急', '4', 4, 1);

-- ==================== TRANS_TYPE (Hours) ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'TRANS_TYPE', 'NORMAL', '正常工时', 1, 1),
(1, 'TRANS_TYPE', 'OVERTIME', '加班工时', 2, 1),
(1, 'TRANS_TYPE', 'IDLE_DEDUCTION', '待料扣减', 3, 1),
(1, 'TRANS_TYPE', 'BONUS', '奖励工时', 4, 1),
(1, 'TRANS_TYPE', 'PENALTY', '惩罚扣减', 5, 1);

-- ==================== INVENTORY_TRANS_TYPE ====================

INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `sort_order`, `status`) VALUES
(1, 'INVENTORY_TRANS_TYPE', 'INBOUND', '入库', 1, 1),
(1, 'INVENTORY_TRANS_TYPE', 'OUTBOUND', '出库', 2, 1),
(1, 'INVENTORY_TRANS_TYPE', 'COUNT', '盘点', 3, 1),
(1, 'INVENTORY_TRANS_TYPE', 'SCRAP', '报废', 4, 1),
(1, 'INVENTORY_TRANS_TYPE', 'LOCK', '锁定', 5, 1),
(1, 'INVENTORY_TRANS_TYPE', 'UNLOCK', '解锁', 6, 1),
(1, 'INVENTORY_TRANS_TYPE', 'RETURN', '退库', 7, 1);
