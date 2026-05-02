export interface User {
  id: number;
  username: string;
  nickname: string;
  avatar?: string;
  tenantId: number;
  tenantCode?: string;
  roles: string[];
  permissions: string[];
}

export interface WorkOrder {
  id: number;
  orderNo: string;
  orderType: number;
  title: string;
  description?: string;
  status: number;
  priority: number;
  tenantId: number;
  deptId?: number;
  deptName?: string;
  materialId?: number;
  materialName?: string;
  quantity: number;
  unit: string;
  assigneeId?: number;
  assigneeName?: string;
  planStart?: string;
  planEnd?: string;
  actualStart?: string;
  actualEnd?: string;
  reworkCount: number;
  version: number;
  createdAt: string;
  updatedAt: string;
}

export interface StatusLog {
  id: number;
  orderId: number;
  fromStatus: number;
  toStatus: number;
  operatorName: string;
  source: string;
  remark?: string;
  createdAt: string;
}

export interface Inspection {
  id: number;
  orderId: number;
  orderNo?: string;
  orderTitle?: string;
  inspectionType: number;
  status: number;
  result?: number;
  inspectorName: string;
  remark?: string;
  createdAt: string;
}

export interface Notification {
  id: number;
  title: string;
  content: string;
  eventType: string;
  isRead: number;
  createdAt: string;
}

export interface NotificationTemplate {
  id: number;
  name: string;
  code: string;
  eventType: string;
  channels: string[];
  titleTemplate: string;
  contentTemplate: string;
  status: number;
  createdAt: string;
  updatedAt: string;
}

export interface Department {
  id: number;
  name: string;
  code: string;
  parentId?: number;
  sortOrder: number;
  status: number;
  children?: Department[];
}

export interface Material {
  id: number;
  code: string;
  name: string;
  spec: string;
  unit: string;
  category: string;
  status: number;
  createdAt: string;
}

export interface WorkHour {
  id: number;
  userId: number;
  userName: string;
  orderId: number;
  orderNo: string;
  date: string;
  hours: number;
  remark?: string;
  createdAt: string;
}

export interface Role {
  id: number;
  code: string;
  name: string;
  description?: string;
  permissions: string[];
  status: number;
  createdAt: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
}

export interface LoginRequest {
  username: string;
  password: string;
  tenantCode: string;
}

export interface LoginResponse {
  accessToken: string;
  refreshToken: string;
  expiresIn: number;
}

export interface ApiResponse<T = unknown> {
  code: number;
  message: string;
  data: T;
}

// Dictionary types
export interface Dictionary {
  id: number;
  tenant_id: number;
  dict_code: string;
  dict_name: string;
  description: string;
  status: number;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface DictionaryItem {
  id: number;
  tenant_id: number;
  dict_code: string;
  item_code: string;
  item_name: string;
  item_value: string;
  sort_order: number;
  parent_code: string;
  status: number;
  ext: Record<string, unknown> | null;
  version: number;
  created_at: string;
  updated_at: string;
}
