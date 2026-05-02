-- V1.7__extend_material.sql
-- Extend material table with lithium battery equipment manufacturing fields.

ALTER TABLE `material`
    ADD COLUMN `material_type` TINYINT DEFAULT NULL COMMENT '物料类型：1-原材料 2-半成品 3-成品 4-辅料/耗材 5-备品备件' AFTER `category`,
    ADD COLUMN `category_path` VARCHAR(200) DEFAULT NULL COMMENT '分类路径（如 电子元器件/传感器/温度传感器）' AFTER `material_type`,
    ADD COLUMN `spec_json` JSON DEFAULT NULL COMMENT '规格参数（按分类动态结构）' AFTER `specification`,
    ADD COLUMN `supplier_id` BIGINT DEFAULT NULL COMMENT '首选供应商ID' AFTER `spec_json`,
    ADD COLUMN `lead_time_days` INT DEFAULT NULL COMMENT '采购提前期（天）' AFTER `supplier_id`,
    ADD COLUMN `min_stock_qty` DECIMAL(14,4) DEFAULT NULL COMMENT '最低库存量' AFTER `lead_time_days`,
    ADD COLUMN `max_stock_qty` DECIMAL(14,4) DEFAULT NULL COMMENT '最高库存量' AFTER `min_stock_qty`,
    ADD COLUMN `safety_stock_qty` DECIMAL(14,4) DEFAULT NULL COMMENT '安全库存量' AFTER `max_stock_qty`,
    ADD COLUMN `unit_weight` DECIMAL(12,4) DEFAULT NULL COMMENT '单重（毛重）' AFTER `unit`,
    ADD COLUMN `weight_unit` VARCHAR(10) DEFAULT NULL COMMENT '重量单位' AFTER `unit_weight`,
    ADD COLUMN `is_batch_managed` TINYINT(1) DEFAULT 0 COMMENT '是否启用批号管理' AFTER `weight_unit`,
    ADD COLUMN `image_url` VARCHAR(500) DEFAULT NULL COMMENT '物料图片URL' AFTER `is_batch_managed`,
    ADD INDEX `idx_material_type` (`material_type`),
    ADD INDEX `idx_supplier` (`supplier_id`),
    ADD INDEX `idx_category_path` (`category_path`(64));
