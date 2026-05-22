import axios from 'axios';
import { useAuthStore } from '@/stores/authStore';
import type {
  LoginRequest,
  WorkOrder,
  WorkOrderStatus,
  Notification,
  PaginatedResponse,
  ReportRequest,
  ScanResult,
  MonthlyHours,
} from '@/types';

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' },
});

api.interceptors.request.use((config) => {
  const token = useAuthStore.getState().token;
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().logout();
      window.location.hash = '#/login';
    }
    return Promise.reject(error);
  }
);

// Backend returns number status, H5 uses string status.
const STATUS_NUMBER_TO_STRING: Record<number, WorkOrderStatus> = {
  1: 'pending',
  2: 'pending',
  3: 'claimed',
  4: 'in_progress',
  5: 'pending_qc',
  6: 'rework',
  7: 'completed',
  8: 'cancelled',
  9: 'rework',
};

const STATUS_STRING_TO_NUMBER: Record<string, number | undefined> = {
  pending: undefined,
  claimed: 3,
  in_progress: 4,
  pending_qc: 5,
  rework: 6,
  completed: 7,
  cancelled: 8,
};

function mapOrder(raw: Record<string, unknown>): WorkOrder {
  const statusNum = Number(raw.status) || 1;
  const priorityNum = Number(raw.priority ?? raw.priority_num ?? 5);
  const priorityBand: WorkOrder['priority'] =
    priorityNum >= 9 ? 'critical' : priorityNum >= 7 ? 'high' : priorityNum >= 4 ? 'medium' : 'low';
  const orderType: WorkOrder['orderType'] =
    priorityNum >= 9 ? 'urgent' : statusNum === 6 ? 'rework' : 'normal';
  return {
    id: Number(raw.id),
    orderNo: String(raw.order_no || ''),
    title: String(raw.title || ''),
    description: String(raw.description || ''),
    orderType,
    status: STATUS_NUMBER_TO_STRING[statusNum] || 'pending',
    priority: priorityBand,
    quantity: Number(raw.plan_qty || raw.quantity || 0),
    completedQty: Number(raw.completed_qty || raw.completedQty || 0),
    scrapQty: Number(raw.scrapped_qty || raw.scrapQty || 0),
    materialName: String(raw.material_name || raw.materialName || ''),
    materialCode: String(raw.material_code || raw.materialCode || ''),
    department: String(raw.dept_name || raw.department || ''),
    assigneeName: String(raw.assignee_name || raw.assigneeName || ''),
    planStartDate: String(raw.plan_start || raw.planStart || ''),
    planEndDate: String(raw.plan_end || raw.planEnd || ''),
    actualStartDate: String(raw.actual_start || raw.actualStart || ''),
    actualEndDate: String(raw.actual_end || raw.actualEnd || ''),
    createdAt: String(raw.created_at || raw.createdAt || ''),
    updatedAt: String(raw.updated_at || raw.updatedAt || ''),
    canGrab: statusNum === 2,
    canStart: statusNum === 3,
    canReport: statusNum === 4 || statusNum === 6,
    priorityNum,
  };
}

// Helper to unwrap flat backend response {code, message, ...fields}
function unwrap<T extends Record<string, unknown>>(res: { data: Record<string, unknown> }): T {
  const body = res.data as T & { code: number; message: string };
  if (body.code !== 0) throw new Error(body.message || '请求失败');
  return body;
}

// Auth
export const authApi = {
  login: async (data: LoginRequest) => {
    const body = await unwrap<{ token: string; refresh_token: string; expires_in: number }>(await api.post('/auth/login', {
      username: data.username,
      password: data.password,
      tenant_code: data.tenantCode,
    }));
    return { token: body.token, refreshToken: body.refresh_token, expiresIn: body.expires_in };
  },
  logout: () => api.post('/auth/logout').then((r) => r.data),
  getProfile: () => api.get('/auth/me').then((r) => {
    const body = r.data as { code: number; message: string; user_id: number; username: string; nickname: string; tenant_id: number; roles: string[] };
    if (body.code !== 0) throw new Error(body.message || '获取用户信息失败');
    return { id: body.user_id, username: body.username, nickname: body.nickname, tenantId: body.tenant_id, roles: body.roles };
  }),
};

// Pool (抢单池)
export const poolApi = {
  list: async (params?: { page?: number; limit?: number }) => {
    const res = await api.get('/orders/pool', { params: { page: params?.page, page_size: params?.limit } });
    const body = res.data as { data: Record<string, unknown>[]; total: number };
    const page = params?.page || 1;
    const limit = params?.limit || 20;
    return {
      items: (body.data || []).map(mapOrder),
      total: body.total || 0,
      page,
      limit,
      totalPages: Math.ceil((body.total || 0) / limit),
    } as PaginatedResponse<WorkOrder>;
  },
  grab: (orderId: number) => api.post(`/orders/${orderId}/grab`).then((r) => r.data),
};

// Tasks
export const taskApi = {
  list: async (params?: { status?: string; page?: number; limit?: number }) => {
    const p: Record<string, unknown> = { page: params?.page, page_size: params?.limit, assignee_id: useAuthStore.getState().user?.id };
    if (params?.status) {
      const numStatus = STATUS_STRING_TO_NUMBER[params.status];
      if (numStatus) p.status = numStatus;
    }
    const res = await api.get('/orders/my', { params: p });
    const body = res.data as { data: Record<string, unknown>[]; total: number };
    const page = params?.page || 1;
    const limit = params?.limit || 20;
    return {
      items: (body.data || []).map(mapOrder),
      total: body.total || 0,
      page,
      limit,
      totalPages: Math.ceil((body.total || 0) / limit),
    } as PaginatedResponse<WorkOrder>;
  },
  detail: async (id: number) => {
    const res = await api.get(`/orders/${id}`);
    const body = res.data as { data: Record<string, unknown> };
    return mapOrder(body.data || {});
  },
  start: (id: number) => {
    const state = useAuthStore.getState();
    return api.post(`/orders/${id}/start`, { operator_id: state.user?.id, tenant_id: state.user?.tenantId });
  },
  report: (data: ReportRequest) => {
    const state = useAuthStore.getState();
    return api.post('/orders/report', {
      order_id: data.orderId,
      completed_qty: data.completedQty,
      scrap_qty: data.scrapQty,
      remark: data.remark,
      operator_id: state.user?.id,
      tenant_id: state.user?.tenantId,
    });
  },
  rework: (id: number) => {
    const state = useAuthStore.getState();
    return api.post(`/orders/${id}/rework`, { operator_id: state.user?.id, tenant_id: state.user?.tenantId });
  },
};

// Scan
export const scanApi = {
  validate: async (code: string) => {
    const res = await api.get(`/scan/${encodeURIComponent(code)}`);
    const body = res.data as { data: Record<string, unknown> };
    const raw = body.data || {};
    return {
      orderNo: String(raw.orderNo || raw.order_no || ''),
      orderId: Number(raw.orderId || raw.order_id || 0),
      title: String(raw.title || ''),
      status: STATUS_NUMBER_TO_STRING[Number(raw.status)] || 'pending',
      valid: Boolean(raw.valid),
      message: String(raw.message || ''),
    } as ScanResult;
  },
  startByScan: async (code: string) => {
    const state = useAuthStore.getState();
    const res = await api.post(`/scan/${encodeURIComponent(code)}/start`, {
      employee_id: state.user?.id,
      tenant_id: state.user?.tenantId,
    });
    const body = res.data as { data?: { orderId?: number } };
    return { orderId: Number(body.data?.orderId || 0) };
  },
};

// Notifications
export const notificationApi = {
  list: (params?: { page?: number; limit?: number }) =>
    api.get<PaginatedResponse<Notification>>('/notifications', { params: { page: params?.page, page_size: params?.limit } }).then((r) => r.data),
  read: (id: number) => api.post(`/notifications/${id}/read`).then((r) => r.data),
  readAll: () => api.post('/notifications/read-all').then((r) => r.data),
  unreadCount: () => api.get<{ count: number }>('/notifications/unread-count').then((r) => r.data),
};

// Hours
export const hoursApi = {
  getMonthly: async (yearMonth: string) => {
    const state = useAuthStore.getState();
    const res = await api.get('/hours/monthly', {
      params: { month: yearMonth, employee_id: state.user?.id },
    });
    const body = res.data as { data: MonthlyHours };
    return body.data;
  },
};

export default api;
