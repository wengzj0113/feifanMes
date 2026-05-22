export type DisplayMode = 'simple' | 'detail';

export interface User {
  id: number;
  username: string;
  nickname?: string;
  displayName?: string;
  avatar?: string;
  tenantId?: number;
  tenantCode: string;
  role?: string;
  roles?: string[];
  phone?: string;
  dept?: string;
}

export interface WorkOrder {
  id: number;
  orderNo: string;
  title: string;
  description?: string;
  orderType: 'normal' | 'urgent' | 'rework';
  status: WorkOrderStatus;
  priority: 'low' | 'medium' | 'high' | 'critical';
  quantity: number;
  completedQty: number;
  scrapQty: number;
  materialName?: string;
  materialCode?: string;
  department?: string;
  assigneeName?: string;
  assigneeAvatar?: string;
  planStartDate?: string;
  planEndDate?: string;
  actualStartDate?: string;
  actualEndDate?: string;
  createdAt: string;
  updatedAt: string;
  canGrab?: boolean;
  canReport?: boolean;
  canStart?: boolean;
  /** 后端 priority 数值 1–10，用于工单池展示 */
  priorityNum?: number;
}

export type WorkOrderStatus =
  | 'pending'       // 待领取
  | 'claimed'       // 已领取
  | 'in_progress'   // 执行中
  | 'pending_qc'    // 待质检
  | 'qc_failed'     // 质检不合格
  | 'rework'        // 返工中
  | 'completed'     // 已完成
  | 'cancelled';    // 已取消

export interface Notification {
  id: number;
  title: string;
  content: string;
  type: 'order' | 'system' | 'qc' | 'report';
  isRead: boolean;
  orderId?: number;
  createdAt: string;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
  totalPages: number;
}

export interface LoginRequest {
  tenantCode: string;
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface ReportRequest {
  orderId: number;
  completedQty: number;
  scrapQty?: number;
  remark?: string;
}

export interface ScanResult {
  orderNo: string;
  orderId: number;
  title: string;
  status: WorkOrderStatus;
  valid: boolean;
  message?: string;
}

export interface HourRecord {
  date: string;
  hours: number;
  orderCount: number;
  orders: string[];
}

export interface MonthlyHours {
  yearMonth: string;
  totalHours: number;
  dailyRecords: HourRecord[];
}

export const WORK_ORDER_STATUS_MAP: Record<WorkOrderStatus, { label: string; color: string }> = {
  pending: { label: '待领取', color: '#999999' },
  claimed: { label: '已领取', color: '#1677ff' },
  in_progress: { label: '执行中', color: '#00b578' },
  pending_qc: { label: '待质检', color: '#ff8f1f' },
  qc_failed: { label: '不合格', color: '#ff3141' },
  rework: { label: '返工中', color: '#ff8f1f' },
  completed: { label: '已完成', color: '#00b578' },
  cancelled: { label: '已取消', color: '#cccccc' },
};

export const PRIORITY_MAP: Record<WorkOrder['priority'], { label: string; color: string }> = {
  low: { label: '普通', color: '#999999' },
  medium: { label: '一般', color: '#1677ff' },
  high: { label: '紧急', color: '#ff8f1f' },
  critical: { label: '特急', color: '#ff3141' },
};
