/**
 * Default dictionaries + items aligned with deploy/scripts/migrations/V1.4__seed_dict_data.sql
 * plus锂电化成分容(MAT 扩展类目、充电工步、探针类型、告警等级等).
 */

export interface DictItemPreset {
  item_code: string;
  item_name: string;
  /** Back-end optional */
  item_value?: string;
  sort_order: number;
  parent_code?: string;
}

export interface DictPresetDefinition {
  dict_code: string;
  dict_name: string;
  description: string;
  items: DictItemPreset[];
}

export const DEFAULT_DICTIONARY_PRESET: DictPresetDefinition[] = [
  {
    dict_code: 'ORDER_TYPE',
    dict_name: '工单类型',
    description: '生产工单的分类',
    items: [
      { item_code: 'PROCESS', item_name: '工序工单', item_value: 'PS', sort_order: 1 },
      { item_code: 'PART', item_name: '部件加工', item_value: 'BJ', sort_order: 2 },
      { item_code: 'RND', item_name: '技术开发', item_value: 'JS', sort_order: 3 },
      { item_code: 'AFTERSALE', item_name: '售后工单', item_value: 'SH', sort_order: 4 },
      { item_code: 'DEPT', item_name: '部门岗位', item_value: 'BM', sort_order: 5 },
    ],
  },
  {
    dict_code: 'ORDER_STATUS',
    dict_name: '工单状态',
    description: '生产工单的生命周期状态',
    items: [
      { item_code: 'DRAFT', item_name: '草稿', sort_order: 1 },
      { item_code: 'PUBLISHED', item_name: '已发布', sort_order: 2 },
      { item_code: 'CLAIMED', item_name: '已接单', sort_order: 3 },
      { item_code: 'IN_PROGRESS', item_name: '进行中', sort_order: 4 },
      { item_code: 'COMPLETED', item_name: '已完成', sort_order: 5 },
      { item_code: 'REWORK', item_name: '返工', sort_order: 6 },
      { item_code: 'CLOSED', item_name: '已关闭', sort_order: 7 },
      { item_code: 'CANCELLED', item_name: '已取消', sort_order: 8 },
      { item_code: 'ADMIN_REVIEW', item_name: '管理员审核', sort_order: 9 },
    ],
  },
  {
    dict_code: 'DEFECT_CATEGORY',
    dict_name: '缺陷分类(4M1E)',
    description: '基于4M1E的缺陷分类体系',
    items: [
      { item_code: 'M1', item_name: '人（Man）', sort_order: 1 },
      { item_code: 'M2', item_name: '机（Machine）', sort_order: 2 },
      { item_code: 'M3', item_name: '料（Material）', sort_order: 3 },
      { item_code: 'M4', item_name: '法（Method）', sort_order: 4 },
      { item_code: 'M5', item_name: '环（Environment）', sort_order: 5 },
    ],
  },
  {
    dict_code: 'INSPECTION_TYPE',
    dict_name: '质检类型',
    description: '质量检验的类型',
    items: [
      { item_code: 'FIRST', item_name: '首检', sort_order: 1 },
      { item_code: 'PATROL', item_name: '巡检', sort_order: 2 },
      { item_code: 'FINAL', item_name: '完工检', sort_order: 3 },
    ],
  },
  {
    dict_code: 'INSPECTION_RESULT',
    dict_name: '质检结果',
    description: '质量检验的结论',
    items: [
      { item_code: 'PASS', item_name: '合格', sort_order: 1 },
      { item_code: 'FAIL_REWORK', item_name: '不合格（返工）', sort_order: 2 },
      { item_code: 'CONCESSION', item_name: '让步接收', sort_order: 3 },
      { item_code: 'SCRAP', item_name: '报废', sort_order: 4 },
    ],
  },
  {
    dict_code: 'SKILL_CATEGORY',
    dict_name: '技能分类',
    description: '员工技能的分类',
    items: [
      { item_code: 'MACHINING', item_name: '机加工', sort_order: 1 },
      { item_code: 'WELDING', item_name: '焊接', sort_order: 2 },
      { item_code: 'ASSEMBLY', item_name: '装配', sort_order: 3 },
      { item_code: 'TESTING', item_name: '测试', sort_order: 4 },
      { item_code: 'ELECTRICAL', item_name: '电气', sort_order: 5 },
    ],
  },
  {
    dict_code: 'EQUIPMENT_TYPE',
    dict_name: '设备类型',
    description: '锂电池化成·分容·OCV·分选等设备类型（包型线体）',
    items: [
      { item_code: 'SOFT_POUCH_FC_CAP', item_name: '软包化成分容设备', item_value: 'SP_FC_CAP', sort_order: 1 },
      { item_code: 'CYLINDER_FC_CAP', item_name: '圆柱化成分容设备', item_value: 'CYL_FC_CAP', sort_order: 2 },
      { item_code: 'PRISMATIC_FC_CAP', item_name: '方壳化成分容', item_value: 'PRIS_FC_CAP', sort_order: 3 },
      { item_code: 'OCV_EQUIPMENT', item_name: 'OCV设备', item_value: 'OCV', sort_order: 4 },
      { item_code: 'SORTING_EQUIPMENT', item_name: '分选设备', item_value: 'SORT', sort_order: 5 },
    ],
  },
  {
    dict_code: 'EQUIPMENT_STATUS',
    dict_name: '设备状态',
    description: '设备运行状态',
    items: [
      { item_code: 'RUNNING', item_name: '运行中', sort_order: 1 },
      { item_code: 'STOPPED', item_name: '停机', sort_order: 2 },
      { item_code: 'MAINTENANCE', item_name: '维修', sort_order: 3 },
      { item_code: 'SERVICING', item_name: '保养', sort_order: 4 },
      { item_code: 'IDLE', item_name: '闲置', sort_order: 5 },
      { item_code: 'SCRAPPED', item_name: '报废', sort_order: 6 },
    ],
  },
  {
    dict_code: 'MATERIAL_CATEGORY',
    dict_name: '物料大类',
    description: '物料分类体系（含化成/分容设备常用编码前缀）',
    items: [
      { item_code: 'ELECTRONIC', item_name: '电子元器件', sort_order: 1 },
      { item_code: 'MECHANICAL', item_name: '机械部件', sort_order: 2 },
      { item_code: 'BATTERY', item_name: '电池部件', sort_order: 3 },
      { item_code: 'CONSUMABLE', item_name: '耗材', sort_order: 4 },
      { item_code: 'TEST_INSTRUMENT', item_name: '测试仪器', sort_order: 5 },
      { item_code: 'ELEC_POWER', item_name: '电源/功率电子', sort_order: 11 },
      { item_code: 'TEST_ELECTRICAL', item_name: '电气测试工装', sort_order: 12 },
      { item_code: 'MECH_FRAME', item_name: '机柜/钣金机架', sort_order: 13 },
      { item_code: 'MECH_COOLING', item_name: '冷却温控', sort_order: 14 },
      { item_code: 'MECH_PNEUMATIC', item_name: '气动负压', sort_order: 15 },
      { item_code: 'ELEC_CONNECTOR', item_name: '连接/线缆/母排', sort_order: 16 },
      { item_code: 'ELEC_SENSOR', item_name: '传感器/采样', sort_order: 17 },
      { item_code: 'ELEC_PLC', item_name: 'PLC/控制器', sort_order: 18 },
      { item_code: 'CONS_FILTER', item_name: '过滤/防尘耗材', sort_order: 41 },
      { item_code: 'CONS_LUBRICANT', item_name: '润滑耗材', sort_order: 42 },
      { item_code: 'CONS_PACKAGING', item_name: '包装耗材', sort_order: 43 },
    ],
  },
  {
    dict_code: 'MATERIAL_UNIT',
    dict_name: '计量单位',
    description: '物料的计量单位',
    items: [
      { item_code: 'PCS', item_name: '个/只', sort_order: 1 },
      { item_code: 'M', item_name: '米', sort_order: 2 },
      { item_code: 'KG', item_name: '千克', sort_order: 3 },
      { item_code: 'L', item_name: '升', sort_order: 4 },
      { item_code: 'SET', item_name: '套', sort_order: 5 },
      { item_code: 'ROLL', item_name: '卷', sort_order: 6 },
      { item_code: 'PAIR', item_name: '对', sort_order: 7 },
      { item_code: 'BOX', item_name: '箱', sort_order: 8 },
      { item_code: 'BLK', item_name: '块', sort_order: 9 },
      { item_code: 'EA', item_name: '台', sort_order: 10 },
    ],
  },
  {
    dict_code: 'PRIORITY_LEVEL',
    dict_name: '优先级',
    description: '工单/任务的优先级',
    items: [
      { item_code: 'LOW', item_name: '低', item_value: '1', sort_order: 1 },
      { item_code: 'MEDIUM', item_name: '中', item_value: '2', sort_order: 2 },
      { item_code: 'HIGH', item_name: '高', item_value: '3', sort_order: 3 },
      { item_code: 'URGENT', item_name: '紧急', item_value: '4', sort_order: 4 },
    ],
  },
  {
    dict_code: 'TRANS_TYPE',
    dict_name: '工时类型',
    description: '工时记录的类型',
    items: [
      { item_code: 'NORMAL', item_name: '正常工时', sort_order: 1 },
      { item_code: 'OVERTIME', item_name: '加班工时', sort_order: 2 },
      { item_code: 'IDLE_DEDUCTION', item_name: '待料扣减', sort_order: 3 },
      { item_code: 'BONUS', item_name: '奖励工时', sort_order: 4 },
      { item_code: 'PENALTY', item_name: '惩罚扣减', sort_order: 5 },
    ],
  },
  {
    dict_code: 'INVENTORY_TRANS_TYPE',
    dict_name: '库存变动类型',
    description: '库存变动的业务类型',
    items: [
      { item_code: 'INBOUND', item_name: '入库', sort_order: 1 },
      { item_code: 'OUTBOUND', item_name: '出库', sort_order: 2 },
      { item_code: 'COUNT', item_name: '盘点', sort_order: 3 },
      { item_code: 'SCRAP', item_name: '报废', sort_order: 4 },
      { item_code: 'LOCK', item_name: '锁定', sort_order: 5 },
      { item_code: 'UNLOCK', item_name: '解锁', sort_order: 6 },
      { item_code: 'RETURN', item_name: '退库', sort_order: 7 },
    ],
  },
  {
    dict_code: 'FC_CHARGE_STAGE',
    dict_name: '化成/分容工步',
    description: '化成分容设备上位机/EAP 常用的阶段划分',
    items: [
      { item_code: 'PRECHG', item_name: '预充', sort_order: 1 },
      { item_code: 'CC_CHARGE', item_name: '恒流充电', sort_order: 2 },
      { item_code: 'CV_HOLD', item_name: '恒压恒流截止', sort_order: 3 },
      { item_code: 'REST', item_name: '静置', sort_order: 4 },
      { item_code: 'CAP_CC', item_name: '容量测试恒流', sort_order: 5 },
      { item_code: 'CAP_CV', item_name: '容量测试恒压', sort_order: 6 },
      { item_code: 'OCV', item_name: '开路电压检测', sort_order: 7 },
    ],
  },
  {
    dict_code: 'FC_PROBE_TYPE',
    dict_name: '接触/探针类型',
    description: '化成负压针床/分容探针的常见结构',
    items: [
      { item_code: 'SPRING_POGO', item_name: '弹簧 POGO Pin', sort_order: 1 },
      { item_code: 'THREAD_M5', item_name: '螺纹拧紧探针组件', sort_order: 2 },
      { item_code: 'CLIP_BUS', item_name: '工装夹板式母线接触', sort_order: 3 },
      { item_code: 'WIRE_HARNESS', item_name: '飞线测温/电压采样套件', sort_order: 4 },
    ],
  },
  {
    dict_code: 'ALARM_LEVEL',
    dict_name: '告警级别',
    description: '设备与产线MES告警分级',
    items: [
      { item_code: 'L1_INFO', item_name: '信息', item_value: '1', sort_order: 1 },
      { item_code: 'L2_WARNING', item_name: '告警', item_value: '2', sort_order: 2 },
      { item_code: 'L3_FAULT', item_name: '故障停机', item_value: '3', sort_order: 3 },
      { item_code: 'L4_EMERGENCY', item_name: '紧急(安全回路)', item_value: '4', sort_order: 4 },
    ],
  },
  {
    dict_code: 'MES_DATA_SOURCE',
    dict_name: '采集来源类型',
    description: 'EAP/PLC 数据来源方式',
    items: [
      { item_code: 'OPCUA', item_name: 'OPC UA', sort_order: 1 },
      { item_code: 'MQTT', item_name: 'MQTT Broker', sort_order: 2 },
      { item_code: 'MODBUS_TCP', item_name: 'Modbus TCP', sort_order: 3 },
      { item_code: 'MANUAL', item_name: '人工录入', sort_order: 4 },
    ],
  },
];
