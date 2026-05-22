-- Manufacturing route templates per material + batch metadata on work_order.

CREATE TABLE IF NOT EXISTS `product_route` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `tenant_id` BIGINT NOT NULL,
  `material_id` BIGINT NOT NULL COMMENT 'finished good material id',
  `name` VARCHAR(128) NOT NULL,
  `version` INT NOT NULL DEFAULT 1,
  `is_active` TINYINT(1) NOT NULL DEFAULT 1,
  `remark` VARCHAR(500) NOT NULL DEFAULT '',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_material_version` (`tenant_id`, `material_id`, `version`),
  KEY `idx_tenant_material` (`tenant_id`, `material_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Product manufacturing route template';

CREATE TABLE IF NOT EXISTS `product_route_step` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `route_id` BIGINT NOT NULL,
  `seq_order` INT NOT NULL,
  `step_name` VARCHAR(200) NOT NULL,
  `dept_id` BIGINT NOT NULL,
  `order_type` TINYINT NOT NULL,
  `plan_qty` INT NOT NULL DEFAULT 1,
  `per_unit` TINYINT(1) NOT NULL DEFAULT 1 COMMENT '1=repeat for each manufactured unit',
  `require_inspection` TINYINT(1) NOT NULL DEFAULT 1,
  `approved_hours` DECIMAL(6,1) NOT NULL DEFAULT 0,
  `remark` VARCHAR(500) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_route_seq` (`route_id`, `seq_order`),
  KEY `fk_pr_step_route` (`route_id`),
  CONSTRAINT `fk_pr_step_route` FOREIGN KEY (`route_id`) REFERENCES `product_route` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Steps for product_route';

ALTER TABLE `work_order`
  ADD COLUMN `route_batch_id` VARCHAR(64) DEFAULT NULL COMMENT 'Batch UUID / idempotency key from wizard',
  ADD COLUMN `route_id` BIGINT DEFAULT NULL,
  ADD COLUMN `route_step_seq` INT DEFAULT NULL,
  ADD COLUMN `machine_unit_index` INT DEFAULT NULL COMMENT 'unit index within contract (NULL=batch-only)',
  ADD KEY `idx_route_batch` (`tenant_id`, `route_batch_id`);
