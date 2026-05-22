-- Align process templates with EQUIPMENT_TYPE dictionary (item_code) for filter/display.
ALTER TABLE `product_route`
  ADD COLUMN `equipment_type_code` VARCHAR(64) NOT NULL DEFAULT ''
    COMMENT 'dictionary_item.item_code under dict_code EQUIPMENT_TYPE'
    AFTER `material_id`,
  ADD KEY `idx_tenant_equipment_type` (`tenant_id`, `equipment_type_code`);
