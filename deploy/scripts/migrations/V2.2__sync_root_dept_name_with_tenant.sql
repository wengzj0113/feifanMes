-- V2.2__sync_root_dept_name_with_tenant.sql
-- Root org node (dept_code FEIFAN) display name follows tenant.tenant_name for tenant_id = 1.
-- Run after V2.1 so root matches «锂电化成分容设备有限公司» when tenant row was updated.

UPDATE `department` AS d
INNER JOIN `tenant` AS t ON t.`id` = d.`tenant_id`
SET d.`dept_name` = t.`tenant_name`
WHERE d.`tenant_id` = 1
  AND d.`dept_code` = 'FEIFAN'
  AND (d.`deleted_at` IS NULL)
  AND t.`tenant_code` = 'default';
