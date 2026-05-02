export const ORDER_STATUS: Record<number, { text: string; color: string }> = {
  1: { text: '草稿', color: 'default' },
  2: { text: '已发布', color: 'blue' },
  3: { text: '已抢单', color: 'cyan' },
  4: { text: '执行中', color: 'processing' },
  5: { text: '待质检', color: 'orange' },
  6: { text: '返工', color: 'red' },
  7: { text: '已关闭', color: 'success' },
  8: { text: '已取消', color: 'default' },
  9: { text: '待审核', color: 'warning' },
};

export const ORDER_TYPES: Record<number, string> = {
  1: '工序工单(PS)',
  2: '部件加工(BJ)',
  3: '技术开发(JS)',
  4: '售后工单(SH)',
  5: '部门岗位(BM)',
};

export const ORDER_TYPE_OPTIONS = Object.entries(ORDER_TYPES).map(([value, label]) => ({
  value: Number(value),
  label,
}));

export const PRIORITY_MAP: Record<number, { text: string; color: string }> = {
  1: { text: '最低', color: 'default' },
  2: { text: '较低', color: 'default' },
  3: { text: '普通', color: 'green' },
  4: { text: '中低', color: 'blue' },
  5: { text: '中等', color: 'blue' },
  6: { text: '中高', color: 'blue' },
  7: { text: '较高', color: 'orange' },
  8: { text: '紧急', color: 'orange' },
  9: { text: '特急', color: 'red' },
  10: { text: '最高', color: 'red' },
};

export const INSPECTION_TYPE_MAP: Record<number, string> = {
  1: '来料检验',
  2: '过程检验',
  3: '完工检验',
};

export const INSPECTION_RESULT_MAP: Record<number, { text: string; color: string }> = {
  1: { text: '合格', color: 'success' },
  2: { text: '不合格', color: 'error' },
  3: { text: '让步接收', color: 'warning' },
};

export const TRANSITION_ACTIONS: Record<string, { text: string; fromStatus: number; toStatus: number; roles?: string[] }> = {
  publish: { text: '发布', fromStatus: 1, toStatus: 2 },
  grab: { text: '抢单', fromStatus: 2, toStatus: 3 },
  start: { text: '开始执行', fromStatus: 3, toStatus: 4 },
  report: { text: '报工', fromStatus: 4, toStatus: 5 },
  qcPass: { text: '质检通过', fromStatus: 5, toStatus: 7 },
  qcFail: { text: '质检不通过', fromStatus: 5, toStatus: 6 },
  reworkReport: { text: '返工报工', fromStatus: 6, toStatus: 5 },
  reviewPass: { text: '审核通过', fromStatus: 9, toStatus: 7, roles: ['QC_SUPER'] },
  reviewScrap: { text: '报废', fromStatus: 9, toStatus: 7, roles: ['QC_SUPER'] },
  reviewConcession: { text: '让步接收', fromStatus: 9, toStatus: 7, roles: ['QC_SUPER'] },
  cancel: { text: '取消', fromStatus: 1, toStatus: 8 },
};

export const NOTIFICATION_EVENT_TYPES: Record<string, string> = {
  ORDER_PUBLISHED: '工单发布',
  ORDER_ASSIGNED: '工单分配',
  ORDER_QC_PASS: '质检通过',
  ORDER_QC_FAIL: '质检不通过',
  ORDER_REWORK: '工单返工',
  ORDER_COMPLETED: '工单完成',
};
