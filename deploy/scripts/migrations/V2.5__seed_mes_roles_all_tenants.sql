-- V2.5 MES preset roles for every active tenant (INSERT IGNORE keeps existing rows).
-- Aligns frontend DEFAULT_MES_ROLE_PRESET permission keys with PC Checkbox model.
-- dept_role FK is not populated here — only seeds `role`.

INSERT IGNORE INTO `role` (`tenant_id`, `role_code`, `role_name`, `description`, `permissions`, `status`)
SELECT nt.`id`, r.`role_code`, r.`role_name`, r.`description`, r.`perms`, 1
FROM `tenant` AS nt
CROSS JOIN (
    SELECT 'ROLE_ADMIN' AS role_code,
           '系统管理员' AS role_name,
           '全功能租户超管' AS description,
           JSON_ARRAY('*') AS perms
    UNION ALL SELECT 'ROLE_PLANNER', '计划员', '编制与发布工单、查看报表',
        JSON_ARRAY('work_order:view','work_order:create','work_order:edit','work_order:delete','work_order:publish','report:view','material:view')
    UNION ALL SELECT 'ROLE_WORKER', '工人', '抢单与报工',
        JSON_ARRAY('work_order:view','work_order:grab','work_order:report')
    UNION ALL SELECT 'ROLE_QC', '质检员', '执行检验',
        JSON_ARRAY('work_order:view','quality:view','quality:inspect')
    UNION ALL SELECT 'ROLE_QC_SUPER', '质检主管', '检验与审核',
        JSON_ARRAY('work_order:view','quality:view','quality:inspect','quality:review')
    UNION ALL SELECT 'ROLE_MANAGER', '生产经理', '产线综合管理',
        JSON_ARRAY('work_order:view','work_order:create','work_order:edit','work_order:publish','work_order:assign','report:view','quality:view','material:view','user:view','dept:view','notification:view')
    UNION ALL SELECT 'ROLE_FACTORY_MGR', '厂长', '工厂级管理',
        JSON_ARRAY('work_order:view','work_order:create','work_order:edit','work_order:delete','work_order:publish','work_order:assign','report:view','material:view','material:edit','quality:view','quality:review','user:view','user:edit','dept:view','dept:create','dept:edit','role:view','notification:view','settings:view')
    UNION ALL SELECT 'ROLE_WORKSHOP_SUPER', '车间主任', '车间调度与工单推进',
        JSON_ARRAY('work_order:view','work_order:create','work_order:edit','work_order:publish','work_order:assign','work_order:delete','quality:view','quality:inspect','report:view','user:view','material:view')
    UNION ALL SELECT 'ROLE_EQUIP_ENG', '设备工程师', '设备与工单视图',
        JSON_ARRAY('work_order:view','work_order:grab','material:view','report:view')
    UNION ALL SELECT 'ROLE_PROCESS_ENG', '工艺工程师', '工艺与质量数据查看',
        JSON_ARRAY('work_order:view','quality:view','quality:inspect','material:view')
    UNION ALL SELECT 'ROLE_MAINT_TECH', '维修技师', '维修工单参与',
        JSON_ARRAY('work_order:view','work_order:grab','material:view')
    UNION ALL SELECT 'ROLE_WAREHOUSE', '仓管员', '物料维护与协同',
        JSON_ARRAY('material:view','material:create','material:edit','report:view','work_order:view')
    UNION ALL SELECT 'ROLE_SC_PLANNER', '供应链计划员', '计划物料与工单视图',
        JSON_ARRAY('material:view','work_order:view','report:view')
    UNION ALL SELECT 'ROLE_SALES_MGR', '销售经理', '订单创建与报表',
        JSON_ARRAY('work_order:view','work_order:create','report:view')
    UNION ALL SELECT 'ROLE_AFTERSALES_ENG', '售后工程师', '售后工单',
        JSON_ARRAY('work_order:view','work_order:create','work_order:edit','work_order:grab','material:view')
    UNION ALL SELECT 'ROLE_TEAM_LEADER', '班组长', '班组协调与分配',
        JSON_ARRAY('work_order:view','work_order:grab','work_order:report','work_order:assign','material:view')
    UNION ALL SELECT 'ROLE_EHS', '安全员(EHS)', '安全巡检与通知',
        JSON_ARRAY('work_order:view','quality:view','notification:view','report:view')
) AS r
WHERE nt.`deleted_at` IS NULL
  AND nt.`status` = 1;
