-- V2.11 Seed universal process templates (simplified / standard / enhanced).
-- These routes have equipment_type_code = '' meaning they are compatible with
-- ALL equipment types.  Steps are NOT seeded here; users add them via the
-- "工序编排" UI after the migration completes.
--
-- Idempotent: skips tenants without matching materials, skips duplicate names.

SET @SYS_UID := 0; -- placeholder created_by, actual user will manage via UI

-- Pick the first active finished-good material per tenant as the binding material.
INSERT IGNORE INTO `product_route` (`tenant_id`, `material_id`, `equipment_type_code`, `name`, `version`, `is_active`, `remark`)
SELECT
  m.`tenant_id`,
  m.`id` AS `material_id`,
  ''    AS `equipment_type_code`,   -- universal, no equipment type restriction
  v.`name`,
  v.`version`,
  1     AS `is_active`,
  v.`remark`
FROM (
  SELECT `tenant_id`, MIN(`id`) AS `first_mat_id`
  FROM `material`
  WHERE `status` = 1 AND `category` IN ('成品','finished')
  GROUP BY `tenant_id`
) AS picked
JOIN `material` AS m ON m.`id` = picked.`first_mat_id`
CROSS JOIN (
  SELECT '化成分容工序-简化版' AS `name`, 1 AS `version`, '适配全设备类型的简化工序模板，适用于常规生产' AS `remark`
  UNION ALL
  SELECT '化成分容工序-标准版', 2, '适配全设备类型的标准工序模板，含常规质检与过程控制'
  UNION ALL
  SELECT '化成分容工序-加强版', 3, '适配全设备类型的加强工序模板，含全面质检与多重校验'
) AS v
WHERE NOT EXISTS (
  SELECT 1 FROM `product_route` AS pr
  WHERE pr.`tenant_id` = m.`tenant_id`
    AND pr.`name` = v.`name`
);
