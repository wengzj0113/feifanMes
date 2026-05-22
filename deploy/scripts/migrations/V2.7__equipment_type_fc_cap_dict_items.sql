-- V2.7__equipment_type_fc_cap_dict_items.sql
-- 设备类型 EQUIPMENT_TYPE：补充化成·分容·OCV·分选产线类目（租户 1）。
-- Idempotent INSERT IGNORE — 不与 V1.4 原有条目冲突；旧编码可在线下视情况清理。
INSERT IGNORE INTO `dictionary_item` (`tenant_id`, `dict_code`, `item_code`, `item_name`, `item_value`, `sort_order`, `status`) VALUES
(1, 'EQUIPMENT_TYPE', 'SOFT_POUCH_FC_CAP', '软包化成分容设备', 'SP_FC_CAP', 11, 1),
(1, 'EQUIPMENT_TYPE', 'CYLINDER_FC_CAP', '圆柱化成分容设备', 'CYL_FC_CAP', 12, 1),
(1, 'EQUIPMENT_TYPE', 'PRISMATIC_FC_CAP', '方壳化成分容', 'PRIS_FC_CAP', 13, 1),
(1, 'EQUIPMENT_TYPE', 'OCV_EQUIPMENT', 'OCV设备', 'OCV', 14, 1),
(1, 'EQUIPMENT_TYPE', 'SORTING_EQUIPMENT', '分选设备', 'SORT', 15, 1);
