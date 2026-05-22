/**
 * MES 默认角色预设：与 migrations V1.2 + V1.5 语义对齐，permission 关键字与 PC 端
 * pages/user/role.tsx 勾选框保持一致（否则会显示“权限数为 0”）
 */
export interface RolePresetDefinition {
  code: string;
  name: string;
  description: string;
  /** 后端 JSON 数组；ROLE_ADMIN 使用 ['*'] 表示超管 */
  permissions: string[];
}

export const DEFAULT_MES_ROLE_PRESET: RolePresetDefinition[] = [
  {
    code: 'ROLE_ADMIN',
    name: '系统管理员',
    description: '全功能租户超管（后端约定 *）',
    permissions: ['*'],
  },
  {
    code: 'ROLE_PLANNER',
    name: '计划员',
    description: '编制与发布工单、查看报表',
    permissions: [
      'work_order:view',
      'work_order:create',
      'work_order:edit',
      'work_order:delete',
      'work_order:publish',
      'report:view',
      'material:view',
    ],
  },
  {
    code: 'ROLE_WORKER',
    name: '工人',
    description: '抢单、报工',
    permissions: ['work_order:view', 'work_order:grab', 'work_order:report'],
  },
  {
    code: 'ROLE_QC',
    name: '质检员',
    description: '执行检验',
    permissions: ['work_order:view', 'quality:view', 'quality:inspect'],
  },
  {
    code: 'ROLE_QC_SUPER',
    name: '质检主管',
    description: '检验与审核放行',
    permissions: ['work_order:view', 'quality:view', 'quality:inspect', 'quality:review'],
  },
  {
    code: 'ROLE_MANAGER',
    name: '生产经理',
    description: '产线综合管理、调度与报表',
    permissions: [
      'work_order:view',
      'work_order:create',
      'work_order:edit',
      'work_order:publish',
      'work_order:assign',
      'report:view',
      'quality:view',
      'material:view',
      'user:view',
      'dept:view',
      'notification:view',
    ],
  },
  // —— V1.5 锂电产线常用角色 —— //
  {
    code: 'ROLE_FACTORY_MGR',
    name: '厂长',
    description: '工厂级管理，全局报表与各模块只读及以上',
    permissions: [
      'work_order:view',
      'work_order:create',
      'work_order:edit',
      'work_order:delete',
      'work_order:publish',
      'work_order:assign',
      'report:view',
      'material:view',
      'material:edit',
      'quality:view',
      'quality:review',
      'user:view',
      'user:edit',
      'dept:view',
      'dept:create',
      'dept:edit',
      'role:view',
      'notification:view',
      'settings:view',
    ],
  },
  {
    code: 'ROLE_WORKSHOP_SUPER',
    name: '车间主任',
    description: '车间调度、工时与工单推进',
    permissions: [
      'work_order:view',
      'work_order:create',
      'work_order:edit',
      'work_order:publish',
      'work_order:assign',
      'work_order:delete',
      'quality:view',
      'quality:inspect',
      'report:view',
      'user:view',
      'material:view',
    ],
  },
  {
    code: 'ROLE_EQUIP_ENG',
    name: '设备工程师',
    description: '设备台账、维保相关（MES 中与工单视图联动）',
    permissions: ['work_order:view', 'work_order:grab', 'material:view', 'report:view'],
  },
  {
    code: 'ROLE_PROCESS_ENG',
    name: '工艺工程师',
    description: '工艺与质量数据查看',
    permissions: ['work_order:view', 'quality:view', 'quality:inspect', 'material:view'],
  },
  {
    code: 'ROLE_MAINT_TECH',
    name: '维修技师',
    description: '设备维修工单参与',
    permissions: ['work_order:view', 'work_order:grab', 'material:view'],
  },
  {
    code: 'ROLE_WAREHOUSE',
    name: '仓管员',
    description: '物料主数据维护建议权限（入库场景与物料联动）',
    permissions: ['material:view', 'material:create', 'material:edit', 'report:view', 'work_order:view'],
  },
  {
    code: 'ROLE_SC_PLANNER',
    name: '供应链计划员',
    description: '计划与报表、物料可读',
    permissions: ['material:view', 'work_order:view', 'report:view'],
  },
  {
    code: 'ROLE_SALES_MGR',
    name: '销售经理',
    description: '订单类工单创建与交付跟踪视图',
    permissions: ['work_order:view', 'work_order:create', 'report:view'],
  },
  {
    code: 'ROLE_AFTERSALES_ENG',
    name: '售后工程师',
    description: '现场与售后工单处理',
    permissions: ['work_order:view', 'work_order:create', 'work_order:edit', 'work_order:grab', 'material:view'],
  },
  // —— 增补 —— //
  {
    code: 'ROLE_TEAM_LEADER',
    name: '班组长',
    description: '本班组抢单报工与小范围协调',
    permissions: [
      'work_order:view',
      'work_order:grab',
      'work_order:report',
      'work_order:assign',
      'material:view',
    ],
  },
  {
    code: 'ROLE_EHS',
    name: '安全员(EHS)',
    description: '安全巡检与异常通知查阅',
    permissions: ['work_order:view', 'quality:view', 'notification:view', 'report:view'],
  },
];
