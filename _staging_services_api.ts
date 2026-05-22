import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios';
import type {
  ApiResponse,
  Department,
  Dictionary,
  DictionaryItem,
  Inspection,
  LoginRequest,
  Material,
  Notification,
  NotificationTemplate,
  PaginatedResponse,
  Role,
  StatusLog,
  User,
  WorkHour,
  WorkOrder,
} from '@/types';

/** Map user-center role JSON (snake_case) to UI `Role`. */
function mapRoleFromApi(raw: Record<string, unknown>): Role {
  const created = raw.created_at ?? raw.createdAt;
  const createdAt = typeof created === 'string' ? created : '';
  return {
    id: Number(raw.id),
    code: String(raw.role_code ?? raw.code ?? ''),
    name: String(raw.role_name ?? raw.name ?? ''),
    description: raw.description != null ? String(raw.description) : undefined,
    permissions: Array.isArray(raw.permissions) ? (raw.permissions as string[]) : [],
    status: Number(raw.status ?? 0),
    createdAt,
  };
}

/** Map user-center department tree JSON (snake_case) to UI `Department`. */
function mapDeptTreeNode(raw: Record<string, unknown>): Department {
  const children = raw.children;
  return {
    id: Number(raw.id),
    name: String(raw.dept_name ?? raw.name ?? ''),
    code: String(raw.dept_code ?? raw.code ?? ''),
    parentId:
      raw.parent_id !== undefined && raw.parent_id !== null
        ? Number(raw.parent_id)
        : undefined,
    sortOrder: Number(raw.sort_order ?? 0),
    status: Number(raw.status ?? 0),
    children: Array.isArray(children)
      ? (children as Record<string, unknown>[]).map(mapDeptTreeNode)
      : undefined,
  };
}

function camelToSnake(obj: unknown): unknown {
  if (obj === null || obj === undefined || typeof obj !== 'object') return obj;
  if (Array.isArray(obj)) return obj.map(camelToSnake);
  if (obj instanceof FormData) return obj;
  const result: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(obj as Record<string, unknown>)) {
    const snakeKey = key.replace(/([A-Z])/g, '_$1').toLowerCase();
    result[snakeKey] = camelToSnake(value);
  }
  return result;
}

const http = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' },
});

http.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const stored = localStorage.getItem('auth-storage');
    if (stored) {
      try {
        const { state } = JSON.parse(stored);
        if (state?.token) {
          config.headers.Authorization = `Bearer ${state.token}`;
        }
      } catch {
        console.warn('[api] failed to parse auth-storage');
      }
    }
    // Convert camelCase request body to snake_case for backend compatibility
    if (config.data && config.method !== 'get' && !config.url?.startsWith('/auth/')) {
      config.data = camelToSnake(config.data);
    }
    return config;
  },
  (error) => Promise.reject(error),
);

http.interceptors.response.use(
  (response) => response,
  (error: AxiosError<ApiResponse>) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('auth-storage');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  },
);

function getData<T>(response: { data: T }): T {
  return response.data;
}

// Auth
export const authApi = {
  login: async (data: LoginRequest) => {
    const res = await http.post('/auth/login', {
      username: data.username,
      password: data.password,
      tenant_code: data.tenantCode,
    });
    const body = res.data as { code: number; message: string; token: string; refresh_token: string; expires_in: number };
    if (body.code !== 0) throw new Error(body.message || '登录失败');
    return { accessToken: body.token, refreshToken: body.refresh_token, expiresIn: body.expires_in };
  },
  refresh: async (refreshToken: string) => {
    const res = await http.post('/auth/refresh', { refreshToken });
    const body = res.data as { code: number; message: string; token: string; refresh_token: string; expires_in: number };
    if (body.code !== 0) throw new Error(body.message || '刷新失败');
    return { accessToken: body.token, refreshToken: body.refresh_token, expiresIn: body.expires_in };
  },
  me: async () => {
    const res = await http.get('/auth/me');
    const body = res.data as { code: number; message: string; user_id: number; username: string; nickname: string; tenant_id: number; roles: string[]; permissions: string[] };
    if (body.code !== 0) throw new Error(body.message || '获取用户信息失败');
    return { id: body.user_id, username: body.username, nickname: body.nickname, tenantId: body.tenant_id, roles: body.roles, permissions: body.permissions };
  },
};

// Work Orders
export const workOrderApi = {
  list: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<PaginatedResponse<WorkOrder>>>('/work-orders', { params }).then(getData),
  detail: (id: number) =>
    http.get<ApiResponse<WorkOrder>>(`/work-orders/${id}`).then(getData),
  create: (data: Partial<WorkOrder>) =>
    http.post<ApiResponse<WorkOrder>>('/work-orders', data).then(getData),
  update: (id: number, data: Partial<WorkOrder>) =>
    http.put<ApiResponse<WorkOrder>>(`/work-orders/${id}`, data).then(getData),
  delete: (id: number) =>
    http.delete<ApiResponse<void>>(`/work-orders/${id}`).then(getData),
  transition: (id: number, action: string, remark?: string) =>
    http.post<ApiResponse<WorkOrder>>(`/work-orders/${id}/transition`, { action, remark }).then(getData),
  pool: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<PaginatedResponse<WorkOrder>>>('/work-orders/pool', { params }).then(getData),
  grab: (id: number) =>
    http.post<ApiResponse<WorkOrder>>(`/work-orders/${id}/grab`).then(getData),
  statusLogs: (id: number) =>
    http.get<ApiResponse<StatusLog[]>>(`/work-orders/${id}/status-logs`).then(getData),
};

// Inspections
export const inspectionApi = {
  list: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<PaginatedResponse<Inspection>>>('/inspections', { params }).then(getData),
  inspect: (id: number, data: { result: number; remark?: string }) =>
    http.post<ApiResponse<Inspection>>(`/inspections/${id}/inspect`, data).then(getData),
  review: (id: number, data: { action: string; remark?: string }) =>
    http.post<ApiResponse<Inspection>>(`/inspections/${id}/review`, data).then(getData),
  orderInspections: (orderId: number) =>
    http.get<ApiResponse<Inspection[]>>(`/inspections/order/${orderId}`).then(getData),
};

// Report
export const reportApi = {
  myOrders: () => {
    let assigneeId: number | undefined;
    const stored = localStorage.getItem('auth-storage');
    if (stored) {
      try {
        const { state } = JSON.parse(stored);
        assigneeId = state.user?.id;
      } catch { /* ignore */ }
    }
    return http.get<ApiResponse<WorkOrder[]>>('/report/my-orders', {
      params: assigneeId ? { assignee_id: assigneeId } : undefined,
    }).then(getData);
  },
  report: (data: { orderId: number; completedQuantity: number; scrapQuantity: number; remark?: string }) =>
    http.post<ApiResponse<void>>('/report', {
      order_id: data.orderId,
      completed_qty: data.completedQuantity,
      scrap_qty: data.scrapQuantity,
      remark: data.remark,
    }).then(getData),
  batchReport: (data: { orderId: number; items: { date: string; hours: number; remark?: string }[] }) =>
    http.post<ApiResponse<void>>('/report/batch', {
      order_id: data.orderId,
      items: data.items,
    }).then(getData),
};

// Work Hours
export const workHourApi = {
  list: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<PaginatedResponse<WorkHour>>>('/work-hours', { params }).then(getData),
  create: (data: Partial<WorkHour>) =>
    http.post<ApiResponse<WorkHour>>('/work-hours', data).then(getData),
  summary: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<unknown>>('/work-hours/summary', { params }).then(getData),
};

// Users
export const userApi = {
  list: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<PaginatedResponse<User>>>('/users', { params }).then(getData),
  create: (data: Partial<User> & { password: string }) =>
    http.post<ApiResponse<User>>('/users', data).then(getData),
  update: (id: number, data: Partial<User>) =>
    http.put<ApiResponse<User>>(`/users/${id}`, data).then(getData),
  delete: (id: number) =>
    http.delete<ApiResponse<void>>(`/users/${id}`).then(getData),
  resetPassword: (id: number, password: string) =>
    http.post<ApiResponse<void>>(`/users/${id}/reset-password`, { password }).then(getData),
};

// Roles — user-center returns `{ total, page, limit, roles }`; normalize to `PaginatedResponse<Role>`.
export const roleApi = {
  list: async (params?: Record<string, unknown>): Promise<PaginatedResponse<Role>> => {
    const merged = { pageSize: 100, ...params };
    const body = (await http.get('/roles', { params: merged }).then(getData)) as Record<string, unknown>;
    const rawList = Array.isArray(body.roles)
      ? body.roles
      : Array.isArray(body.data)
        ? body.data
        : [];
    const data = (rawList as Record<string, unknown>[]).map(mapRoleFromApi);
    const total = Number(body.total ?? data.length);
    return { data, total };
  },
  create: (data: Partial<Role>) =>
    http.post<ApiResponse<Role>>('/roles', data).then(getData),
  update: (id: number, data: Partial<Role>) =>
    http.put<ApiResponse<Role>>(`/roles/${id}`, data).then(getData),
  delete: (id: number) =>
    http.delete<ApiResponse<void>>(`/roles/${id}`).then(getData),
};

// Departments
export const departmentApi = {
  tree: (): Promise<Department[]> =>
    http.get<{ tree?: Record<string, unknown>[] }>('/departments/tree').then((res) => {
      const roots = res.data.tree ?? [];
      return roots.map(mapDeptTreeNode);
    }),
  list: () =>
    http.get<ApiResponse<Department[]>>('/departments').then(getData),
  create: (data: Partial<Department>) =>
    http.post<ApiResponse<Department>>('/departments', data).then(getData),
  update: (id: number, data: Partial<Department>) =>
    http.put<ApiResponse<Department>>(`/departments/${id}`, data).then(getData),
  delete: (id: number) =>
    http.delete<ApiResponse<void>>(`/departments/${id}`).then(getData),
};

// Materials — data-center returns a flat `{ data, total, page, page_size }` body via gateway (not ApiResponse-wrapped).
export const materialApi = {
  list: (params?: Record<string, unknown>) =>
    http
      .get<{ data: Material[]; total: number; page?: number; page_size?: number }>('/materials', { params })
      .then(getData),
  create: (data: Partial<Material>) =>
    http.post<ApiResponse<Material>>('/materials', data).then(getData),
  update: (id: number, data: Partial<Material>) =>
    http.put<ApiResponse<Material>>(`/materials/${id}`, data).then(getData),
  delete: (id: number) =>
    http.delete<ApiResponse<void>>(`/materials/${id}`).then(getData),
};

// Dictionaries
export const dictApi = {
  listDicts: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<{ data: Dictionary[]; total: number }>>('/dicts', { params }).then(getData),
  createDict: (data: Partial<Dictionary>) =>
    http.post<ApiResponse<Dictionary>>('/dicts', data).then(getData),
  updateDict: (id: number, data: Partial<Dictionary>) =>
    http.put<ApiResponse<Dictionary>>(`/dicts/${id}`, data).then(getData),
  deleteDict: (tenantId: number, dictCode: string) =>
    http.delete<ApiResponse<void>>(`/dicts/${tenantId}/${dictCode}`).then(getData),
  listItems: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<{ data: DictionaryItem[]; total: number; dictCode: string }>>('/dicts/items', { params }).then(getData),
  createItem: (data: Partial<DictionaryItem>) =>
    http.post<ApiResponse<DictionaryItem>>('/dicts/items', data).then(getData),
  updateItem: (id: number, data: Partial<DictionaryItem>) =>
    http.put<ApiResponse<DictionaryItem>>(`/dicts/items/${id}`, data).then(getData),
  deleteItem: (id: number) =>
    http.delete<ApiResponse<void>>(`/dicts/items/${id}`).then(getData),
  batchGetItems: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<Record<string, DictionaryItem[]>>>('/dicts/items/batch', { params }).then(getData),
};

// Notifications
export const notificationApi = {
  list: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<PaginatedResponse<Notification>>>('/notifications/list', { params }).then(getData),
  read: (id: number) =>
    http.post<ApiResponse<void>>(`/notifications/${id}/read`).then(getData),
  readAll: () =>
    http.post<ApiResponse<void>>('/notifications/read-all').then(getData),
  unreadCount: async () => {
    const res = await http.get('/notifications/unread-count');
    return (res.data as { unread_count: number }).unread_count;
  },
  templates: (params?: Record<string, unknown>) =>
    http.get<ApiResponse<NotificationTemplate[]>>('/notifications/templates', { params }).then(getData),
  createTemplate: (data: Partial<NotificationTemplate>) =>
    http.post<ApiResponse<NotificationTemplate>>('/notifications/templates', data).then(getData),
  updateTemplate: (id: number, data: Partial<NotificationTemplate>) =>
    http.put<ApiResponse<NotificationTemplate>>(`/notifications/templates/${id}`, data).then(getData),
  deleteTemplate: (id: number) =>
    http.delete<ApiResponse<void>>(`/notifications/templates/${id}`).then(getData),
};

// Dashboard
export const dashboardApi = {
  stats: () =>
    http.get<ApiResponse<Record<string, number>>>('/dashboard/summary').then(getData),
  recentOrders: async () => {
    try {
      const res = await http.get('/dashboard/recent-orders');
      const body = res.data as ApiResponse<WorkOrder[]>;
      return body.code === 0 ? (body.data ?? []) : [];
    } catch {
      return [];
    }
  },
};

// Settings
export const settingsApi = {
  tenant: () =>
    http.get<ApiResponse<Record<string, unknown>>>('/settings/tenant').then(getData),
  updateTenant: (data: Record<string, unknown>) =>
    http.put<ApiResponse<void>>('/settings/tenant', data).then(getData),
  updateProfile: (data: Partial<User>) =>
    http.put<ApiResponse<void>>('/settings/profile', data).then(getData),
  changePassword: (data: { oldPassword: string; newPassword: string }) =>
    http.post<ApiResponse<void>>('/settings/change-password', data).then(getData),
};

export default http;
