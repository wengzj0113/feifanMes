-- ============================================================================
-- V1.2__seed_data.sql
-- feifanMES 初始种子数据
-- ============================================================================

-- 初始租户
INSERT INTO tenant (tenant_code, tenant_name, contact, phone) VALUES
('default', '默认租户', '系统管理员', '13800000000');

-- 初始角色
INSERT INTO role (tenant_id, role_code, role_name, permissions) VALUES
(1, 'ROLE_ADMIN', '系统管理员', '["*"]'),
(1, 'ROLE_PLANNER', '计划员', '["work_order:create","work_order:edit","work_order:delete","work_order:publish","work_order:view","report:view"]'),
(1, 'ROLE_WORKER', '工人', '["work_order:grab","work_order:start","work_order:report","work_order:view","hours:record"]'),
(1, 'ROLE_QC', '质检员', '["inspection:create","inspection:qc_pass","inspection:qc_fail","work_order:view"]'),
(1, 'ROLE_QC_SUPER', '质检主管', '["inspection:create","inspection:qc_pass","inspection:qc_fail","inspection:admin_review","work_order:view"]'),
(1, 'ROLE_MANAGER', '生产经理', '["work_order:view","report:view","report:export","dashboard:view","performance:view"]');

-- 初始管理员用户 (密码: admin123, bcrypt hash)
INSERT INTO user (tenant_id, username, password, nickname, status, dept_id) VALUES
(1, 'admin', '$2a$10$VySJI4o98wFkrfbGVMyegON3lvnuLgt5VsrUYLRPLjTXTT/tem1Uy', '系统管理员', 1, NULL);

INSERT INTO user_role (tenant_id, user_id, role_code) VALUES (1, 1, 'ROLE_ADMIN');

-- 初始通知模板
INSERT INTO notification_template (tenant_id, template_code, template_name, event_type, title_tpl, content_tpl, channels) VALUES
(1, 'TPL_ORDER_PUBLISHED', '工单发布通知', 'EVT-01', '新工单: {{.Title}}', '工单 {{.OrderNo}} 已发布，请前往抢单池查看。', '["internal"]'),
(1, 'TPL_ORDER_GRABBED', '工单被抢通知', 'EVT-02', '工单已被抢: {{.Title}}', '工单 {{.OrderNo}} 已被 {{.Operator}} 抢单。', '["internal"]'),
(1, 'TPL_ORDER_COMPLETED', '工单完工通知', 'EVT-03', '工单已报工: {{.Title}}', '工单 {{.OrderNo}} 已完成报工，请安排质检。', '["internal"]'),
(1, 'TPL_QC_PASS', '质检合格通知', 'EVT-04', '质检合格: {{.Title}}', '工单 {{.OrderNo}} 质检合格，已关闭。', '["internal"]'),
(1, 'TPL_QC_FAIL', '质检不合格通知', 'EVT-05', '质检不合格: {{.Title}}', '工单 {{.OrderNo}} 质检不合格，需返工。', '["internal"]'),
(1, 'TPL_ORDER_REWORK', '返工通知', 'EVT-06', '工单需返工: {{.Title}}', '工单 {{.OrderNo}} 需返工处理，请尽快安排。', '["internal"]'),
(1, 'TPL_ORDER_TIMEOUT', '工单超时提醒', 'EVT-07', '工单即将超时: {{.Title}}', '工单 {{.OrderNo}} 距截止时间不足24小时，请及时处理。', '["internal","wecom"]'),
(1, 'TPL_ADMIN_REVIEW', '管理员审核通知', 'EVT-08', '工单待审核: {{.Title}}', '工单 {{.OrderNo}} 需管理员审核处理。', '["internal"]');

-- 初始默认技能
INSERT INTO skill (tenant_id, skill_code, skill_name, category) VALUES
(1, 'SKILL_CNC', 'CNC操作', '加工'),
(1, 'SKILL_WELD', '焊接', '加工'),
(1, 'SKILL_ASSEMBLE', '装配', '装配'),
(1, 'SKILL_ELECTRIC', '电气维修', '维修'),
(1, 'SKILL_INSPECT', '质检', '质检');
