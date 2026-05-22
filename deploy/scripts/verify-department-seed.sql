-- verify-department-seed.sql
-- Run against feifan_mes after migrations (V1.6 + V2.1) to confirm lithium OEM dept seed for tenant_id = 1.
-- Usage: mysql -h HOST -u USER -p feifan_mes < deploy/scripts/verify-department-seed.sql

SELECT 'tenant_id=1 department row count (expect >= 30 after V1.6)' AS check_name, COUNT(*) AS cnt
FROM department WHERE tenant_id = 1 AND deleted_at IS NULL;

SELECT 'root FEIFAN exists' AS check_name, dept_name, dept_code, id FROM department
WHERE tenant_id = 1 AND dept_code = 'FEIFAN' AND deleted_at IS NULL;

SELECT 'workshops WS_* exist' AS check_name, dept_code, dept_name, parent_id FROM department
WHERE tenant_id = 1 AND dept_code IN ('WS_FORMATION','WS_GRADING','WS_ASSEMBLY') AND deleted_at IS NULL
ORDER BY dept_code;

-- TEAM_FORMATION parent should be WS_FORMATION id (V2.1 fix)
SELECT 'TEAM_FORMATION parent vs WS_FORMATION id' AS check_name,
       child.dept_code AS team_code,
       child.parent_id AS team_parent_id,
       ws.id AS ws_formation_id,
       CASE WHEN child.parent_id = ws.id THEN 'OK' ELSE 'MISMATCH' END AS status
FROM department child
LEFT JOIN department ws ON ws.tenant_id = 1 AND ws.dept_code = 'WS_FORMATION' AND ws.deleted_at IS NULL
WHERE child.tenant_id = 1 AND child.dept_code = 'TEAM_FORMATION' AND child.deleted_at IS NULL;
